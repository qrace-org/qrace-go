// This code is part of qrace.
//
// (C) Copyright Chalmers Next Labs AB 2026
//
// This code is licensed under the Apache License, Version 2.0. You may
// obtain a copy of this license in the LICENSE file in the root directory
// of this source tree or at http://www.apache.org/licenses/LICENSE-2.0.
//
// Any modifications or derivative works of this code must retain this
// copyright notice, and modified files need to carry a notice indicating
// that they have been altered from the originals.

// Package turn has what the connections to instruments share: calls that are made one at a time, and that end
// early once a context is done.
package turn

import (
	"context"
	"errors"
	"math"
	"sync"
	"time"

	"github.com/qrace-org/qrace-go/control"
)

// How often a call that is to stop is told so: a ramp that has yet to start misses the first time.
const stopInterval = 10 * time.Millisecond

// Turn lets one goroutine at a time use an instrument. Unlike a sync.Mutex, one can stop waiting for it.
type Turn chan struct{}

// New makes a turn that nothing has.
func New() Turn {
	return make(Turn, 1)
}

// Take waits for the turn, which Give then gives back. It fails with the error of ctx if that is done first.
func (t Turn) Take(ctx context.Context) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	select {
	case t <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Give lets the next goroutine have the turn.
func (t Turn) Give() {
	<-t
}

// Connect gives what connect does, or the error of ctx if that is done first. The connection is then closed as
// soon as it is there.
func Connect[T interface{ Close() }](ctx context.Context, connect func() (T, error)) (T, error) {
	type outcome struct {
		connection T
		err        error
	}
	var none T
	if ctx.Err() != nil {
		return none, ctx.Err()
	}
	connected := make(chan outcome, 1)
	go func() {
		connection, err := connect()
		connected <- outcome{connection, err}
	}()
	select {
	case result := <-connected:
		return result.connection, result.err
	case <-ctx.Done():
		go func() {
			if result := <-connected; result.err == nil {
				result.connection.Close()
			}
		}()
		return none, ctx.Err()
	}
}

// StopWhenDone makes a call that may take long, and ends it by stop once ctx is done. It then returns the error of
// ctx.
func StopWhenDone(ctx context.Context, stop func() error, call func() error) error {
	ended := make(chan struct{})
	var watcher sync.WaitGroup
	watcher.Add(1)
	go func() {
		defer watcher.Done()
		stopUntilEnded(ctx, stop, ended)
	}()
	err := call()
	close(ended)
	watcher.Wait()
	if ctx.Err() != nil && errors.Is(err, &control.Error{Kind: control.Stopped}) {
		return ctx.Err()
	}
	return err
}

// ToMilliseconds clamps a duration to what the C ABI's 32-bit milliseconds can hold.
func ToMilliseconds(duration time.Duration) uint32 {
	milliseconds := max(duration.Milliseconds(), 0)
	return uint32(min(milliseconds, math.MaxUint32))
}

// stopUntilEnded calls stop once ctx is done, and again until the call has ended.
func stopUntilEnded(ctx context.Context, stop func() error, ended <-chan struct{}) {
	select {
	case <-ended:
		return
	case <-ctx.Done():
	}
	for {
		// It fails only without a handle.
		_ = stop()
		select {
		case <-ended:
			return
		case <-time.After(stopInterval):
		}
	}
}
