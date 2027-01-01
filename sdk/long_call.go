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
//

package qrace

import (
	"context"
	"runtime"

	layer "github.com/qrace-org/qrace-go/sdk/internal/generated/qrace"
)

// turns has a place for each call that may take long and runs now. Every one has a thread of the system to itself, and
// Go ends a program that has too many.
var turns = make(chan struct{}, runtime.GOMAXPROCS(0))

// runLong gives a copy of a circuit to a call that may take long, and runs it as runInTurn does.
func runLong[Value any](
	ctx context.Context,
	circuit *QuantumCircuit,
	call func(circuit *layer.QuantumCircuit) (Value, error),
) (Value, error) {
	var none Value
	if circuit.err != nil {
		return none, circuit.err
	}
	copied := circuit.Copy().handle
	return runInTurn(ctx, copied.Close, func() (Value, error) { return call(copied) })
}

// runInTurn runs a call that may take long, once it is its turn, and then free, whether the call ran or not.
//
// The library cannot stop: if ctx is done before the call is, runInTurn returns, and the call goes on for nobody. So
// the call must use nothing that a user can change meanwhile. Nor may it panic, which nobody could recover from: what
// it takes out of an argument that may be nil is taken before.
func runInTurn[Value any](ctx context.Context, free func(), call func() (Value, error)) (Value, error) {
	var none Value
	// Go chooses at random between a turn that is free and a ctx that is done.
	if ctx.Err() != nil {
		free()
		return none, ctx.Err()
	}
	select {
	case turns <- struct{}{}:
	case <-ctx.Done():
		free()
		return none, ctx.Err()
	}

	type outcome struct {
		value Value
		err   error
	}
	done := make(chan outcome)
	go func() {
		defer func() { <-turns }()
		defer free()
		value, err := call()
		select {
		case done <- outcome{value, err}:
		case <-ctx.Done():
			// Nobody is left to close it, and the garbage collector does not see how much memory it takes.
			if made, isClosable := any(value).(interface{ Close() }); isClosable && err == nil {
				made.Close()
			}
		}
	}()
	select {
	case ended := <-done:
		return ended.value, ended.err
	case <-ctx.Done():
		return none, ctx.Err()
	}
}
