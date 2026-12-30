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

// Package tuner tunes superconducting qubits through qrace-control, on instruments or on the
// chip that qrace-control's twin package simulates. It wraps qrace-tuner through its C ABI.
package tuner

import "fmt"

// ErrorKind is the broad cause of an Error, for callers that react differently to each.
type ErrorKind int32

const (
	// Connection: an instrument could not be reached, or the connection broke.
	Connection ErrorKind = iota + 1
	// Timeout: an instrument did not answer in time.
	Timeout
	// Protocol: an instrument answered with something its protocol does not allow.
	Protocol
	// Instrument: an instrument reported an error of its own.
	Instrument
	// Unsupported: an instrument, or something asked of it, is not supported.
	Unsupported
	// InvalidInput: the caller passed a value that cannot be used.
	InvalidInput
	// Internal: a fault in qrace-tuner itself.
	Internal
	// Stopped: the caller stopped what was being done before it was done.
	Stopped
	// IO: a file could not be read or written.
	IO
	// AnalysisFailed: an analysis could not find what it looks for.
	AnalysisFailed
)

// String names the kind, as in "invalid input".
func (k ErrorKind) String() string {
	switch k {
	case Connection:
		return "connection"
	case Timeout:
		return "timeout"
	case Protocol:
		return "protocol"
	case Instrument:
		return "instrument"
	case Unsupported:
		return "unsupported"
	case InvalidInput:
		return "invalid input"
	case Internal:
		return "internal"
	case Stopped:
		return "stopped"
	case IO:
		return "io"
	case AnalysisFailed:
		return "analysis failed"
	default:
		return "unknown"
	}
}

// Error is what every failing call returns, and why an element is not calibrated.
type Error struct {
	Kind    ErrorKind
	Message string
}

// Error is the message, which starts with the kind.
func (e *Error) Error() string {
	return e.Message
}

// Is reports whether target is an *Error of the same kind, so that
// errors.Is(err, &tuner.Error{Kind: tuner.Stopped}) works.
func (e *Error) Is(target error) bool {
	other, ok := target.(*Error)
	return ok && other.Kind == e.Kind
}

// invalid is an InvalidInput error with a message of the format and arguments.
func invalid(format string, arguments ...any) error {
	return &Error{Kind: InvalidInput, Message: "invalid input: " + fmt.Sprintf(format, arguments...)}
}
