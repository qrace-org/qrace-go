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

package tuner

/*
#include <pthread.h>
#include <stdlib.h>
#include "qrace_tuner.h"
*/
import "C"

import (
	"context"
	"errors"
	"runtime"
	"sync"
	"time"
	"unsafe"
)

// closedMessage is what a call on a closed session, or a nil one, is refused with.
const closedMessage = "the session is closed"

// How often a run that is to stop is told so: one that has yet to start misses the first time.
const stopInterval = 10 * time.Millisecond

// Run is a node's run: what it measured, each calibrated element's fits, and why each other one
// is not.
type Run struct {
	Node     string
	Dataset  *Dataset
	Fits     map[string]Fits
	Failures map[string]*Error
}

// Session is a calibration session: the device state, and the clusters it opened. One call runs
// at a time; a call from another goroutine waits for the one in hand.
//
// Once the context of RunNode, Tune or RunNodes is done, a tune stops before its next node, and a
// coupler's node before its next current, and the call returns the error of the context. A qubit's
// node that has begun runs to its end.
type Session struct {
	// serial holds the call in hand, across its calls into the library, so that no other call
	// comes between them. Unlike a sync.Mutex, one can stop waiting for it.
	serial chan struct{}
	// mutex guards the fields below. It is not held while the library runs.
	mutex  sync.Mutex
	handle *C.QraceTunerSession
	// holder is the thread of the call in hand, if isHeld: a call from it is its progress
	// callback's, which cannot wait for the call that called it back.
	holder C.pthread_t
	isHeld bool
	// shouldClose is set by Close from a progress callback: the call in hand closes the session.
	shouldClose bool
}

// Open checks the configuration, connects to each cluster, and opens a session. If ctx is done
// first, it returns the error of ctx once the connection in hand is made or given up.
func Open(ctx context.Context, config Config) (*Session, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	cConfig, err := newConfig(config)
	if err != nil {
		return nil, err
	}
	defer C.qrace_tuner_session_config_free(cConfig)
	var handle *C.QraceTunerSession
	if err := call(func() C.QraceTunerStatus { return C.qrace_tuner_open(cConfig, &handle) }); err != nil {
		return nil, err
	}
	session := &Session{serial: make(chan struct{}, 1), handle: handle}
	if ctx.Err() != nil {
		session.Close()
		return nil, ctx.Err()
	}
	runtime.SetFinalizer(session, (*Session).Close)
	return session, nil
}

// RunNode runs one node for every qubit, or every coupler, calibrated or not.
func (s *Session) RunNode(ctx context.Context, node string) (*Run, error) {
	if err := s.begin(ctx); err != nil {
		return nil, err
	}
	defer s.end()
	name, err := toCString(node, "the node")
	if err != nil {
		return nil, err
	}
	defer C.free(unsafe.Pointer(name))
	var run *C.QraceTunerRun
	err = s.stopWhenDone(ctx, func() error {
		return call(func() C.QraceTunerStatus { return C.qrace_tuner_run_node(s.handle, name, &run) })
	})
	if err != nil {
		return nil, err
	}
	defer C.qrace_tuner_run_free(run)
	return toRun(node, run)
}

// Tune runs target and the nodes it depends on, for each element not yet calibrated for them,
// and returns each node's run in the order they ran: on failure, those that ended before it.
// onProgress, if not nil, is called as each node starts and ends, on the calling goroutine; a
// panic in it stops the tune.
func (s *Session) Tune(ctx context.Context, target string, onProgress func(Progress)) ([]*Run, error) {
	name, err := toCString(target, "the target")
	if err != nil {
		return nil, err
	}
	defer C.free(unsafe.Pointer(name))
	return s.runTune(ctx, onProgress, func(tune **C.QraceTunerTune) C.QraceTunerStatus {
		return C.qrace_tuner_start_tune(s.handle, name, tune)
	})
}

// RunNodes runs nodes in the order given, each for every qubit or coupler, calibrated or not,
// whatever they depend on; a qubit or coupler that fails one is not run for the nodes after it, nor
// a coupler whose qubit fails one. It returns each node's run as Tune does, and onProgress is as
// Tune's.
func (s *Session) RunNodes(ctx context.Context, nodes []string, onProgress func(Progress)) ([]*Run, error) {
	memory := &cMemory{}
	defer memory.free()
	names, count, err := memory.copyTexts(nodes, "a node")
	if err != nil {
		return nil, err
	}
	return s.runTune(ctx, onProgress, func(tune **C.QraceTunerTune) C.QraceTunerStatus {
		return C.qrace_tuner_start_nodes(s.handle, names, count, tune)
	})
}

// DeviceState returns the device state, which a later session's Config.Start takes.
func (s *Session) DeviceState() (DeviceState, error) {
	if err := s.begin(context.Background()); err != nil {
		return DeviceState{}, err
	}
	defer s.end()
	var state *C.QraceTunerDeviceState
	if err := call(func() C.QraceTunerStatus { return C.qrace_tuner_get_device_state(s.handle, &state) }); err != nil {
		return DeviceState{}, err
	}
	return newState(hold(deviceStateKind, unsafe.Pointer(state)), nil)
}

// DeviceFile returns the device file of the device as calibrated: OpenPulse that a program
// includes as device.inc to run the calibrated gates through qrace-control.
func (s *Session) DeviceFile() (string, error) {
	if err := s.begin(context.Background()); err != nil {
		return "", err
	}
	defer s.end()
	var text *C.char
	if err := call(func() C.QraceTunerStatus { return C.qrace_tuner_get_device_file(s.handle, &text) }); err != nil {
		return "", err
	}
	return takeString(text), nil
}

// Close closes the session and its connections, once a call in hand returns: its context ends
// it sooner. From a progress callback, it returns at once, and the tune closes the session as it
// returns. Closing twice, or a nil session, does nothing. A session that is not closed is closed
// once nothing refers to it.
func (s *Session) Close() {
	if s == nil {
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if s.deferClose() {
		return
	}
	s.serial <- struct{}{}
	defer func() { <-s.serial }()
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.free()
}

// runTune starts a tune and goes through it to its end. If onProgress panics, the tune is stopped first,
// and the node in hand has run.
func (s *Session) runTune(
	ctx context.Context,
	onProgress func(Progress),
	start func(**C.QraceTunerTune) C.QraceTunerStatus,
) ([]*Run, error) {
	if err := s.begin(ctx); err != nil {
		return nil, err
	}
	defer s.end()
	var tune *C.QraceTunerTune
	if err := call(func() C.QraceTunerStatus { return start(&tune) }); err != nil {
		return nil, err
	}
	defer C.qrace_tuner_tune_free(tune)
	defer C.qrace_tuner_tune_end(tune)
	var runs []*Run
	err := s.stopWhenDone(ctx, func() error {
		var err error
		runs, err = runTune(ctx, tune, onProgress)
		return err
	})
	return runs, err
}

// stopWhenDone makes a run, and stops it once ctx is done. It then returns the error of ctx.
func (s *Session) stopWhenDone(ctx context.Context, run func() error) error {
	ended := make(chan struct{})
	var watcher sync.WaitGroup
	watcher.Add(1)
	go func() {
		defer watcher.Done()
		s.stopUntilEnded(ctx, ended)
	}()
	// Also when onProgress panics, and before the next call, which is not to be stopped.
	defer func() {
		close(ended)
		watcher.Wait()
	}()
	err := run()
	if ctx.Err() != nil && errors.Is(err, &Error{Kind: Stopped}) {
		return ctx.Err()
	}
	return err
}

// stopUntilEnded stops the run in hand once ctx is done, and again until the run has ended.
func (s *Session) stopUntilEnded(ctx context.Context, ended <-chan struct{}) {
	select {
	case <-ended:
		return
	case <-ctx.Done():
	}
	for {
		s.stop()
		select {
		case <-ended:
			return
		case <-time.After(stopInterval):
		}
	}
}

// stop ends a tune before its next node, and a coupler's node before its next current. While none
// runs, it does nothing.
func (s *Session) stop() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.handle != nil {
		C.qrace_tuner_stop(s.handle)
	}
}

// begin starts a call: it waits for the call in hand, until ctx is done, and refuses one from that call's progress
// callback, and one on a closed session. The caller defers end.
func (s *Session) begin(ctx context.Context) error {
	if s == nil {
		return invalid(closedMessage)
	}
	// The thread is the call's: onProgress runs on it, so that a call from there is told from one that
	// is to wait, and so does each call into the library, whose last error is kept per thread.
	runtime.LockOSThread()
	if s.isNestedCall() {
		runtime.UnlockOSThread()
		return &Error{
			Kind: InvalidInput,
			Message: "invalid input: the session is in a call on this thread, such as a tune whose " +
				"progress called back: call it after the call returns",
		}
	}
	if err := s.wait(ctx); err != nil {
		runtime.UnlockOSThread()
		return err
	}
	if !s.markHeld() {
		<-s.serial
		runtime.UnlockOSThread()
		return invalid(closedMessage)
	}
	return nil
}

// wait waits for the call in hand, until ctx is done.
func (s *Session) wait(ctx context.Context) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	select {
	case s.serial <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// end ends the call that begin started, and closes the session if Close was asked for during it.
func (s *Session) end() {
	s.mutex.Lock()
	s.isHeld = false
	if s.shouldClose {
		s.free()
	}
	s.mutex.Unlock()
	<-s.serial
	runtime.UnlockOSThread()
}

// isNestedCall reports whether the calling thread is already in a call on the session.
func (s *Session) isNestedCall() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.isHolder()
}

// markHeld records the calling thread as that of the call in hand, and reports whether the
// session is open.
func (s *Session) markHeld() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.handle == nil {
		return false
	}
	s.holder, s.isHeld = C.pthread_self(), true
	return true
}

// deferClose leaves the closing to the call in hand if the calling thread is in it, as from a
// progress callback, and reports whether it did.
func (s *Session) deferClose() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if !s.isHolder() {
		return false
	}
	s.shouldClose = true
	return true
}

// isHolder reports whether the calling thread is in a call on the session. s.mutex is held.
func (s *Session) isHolder() bool {
	return s.isHeld && C.pthread_equal(s.holder, C.pthread_self()) != 0
}

// free closes the handle. s.mutex is held.
func (s *Session) free() {
	if s.handle != nil {
		C.qrace_tuner_close(s.handle)
		s.handle = nil
	}
}
