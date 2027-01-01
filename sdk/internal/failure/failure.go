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

// Package failure makes the error that a call of the library failed with. It is a package of its own, as the
// generated layer needs it, which the package for users needs.
package failure

import "fmt"

// Kind is the broad cause of an Error, for callers that react differently to each.
type Kind int32

const (
	// ConnectionError: a server could not be reached, or the connection broke.
	ConnectionError Kind = 1
	// Timeout: a server did not answer in time.
	Timeout Kind = 2
	// BackendError: a server or a quantum computer reported a failure of its own, such as a job that failed.
	BackendError Kind = 4
	// Unsupported: what is asked is not supported.
	Unsupported Kind = 5
	// InvalidInput: a value cannot be used, or a program has a mistake in it.
	InvalidInput Kind = 6
	// Internal: a fault of qrace's own.
	Internal Kind = 7
)

// String names the kind, as in "invalid input".
func (k Kind) String() string {
	switch k {
	case ConnectionError:
		return "connection error"
	case Timeout:
		return "timeout"
	case BackendError:
		return "backend error"
	case Unsupported:
		return "unsupported"
	case InvalidInput:
		return "invalid input"
	default:
		return "internal"
	}
}

// Error is what the library refused, or failed at.
type Error struct {
	Kind Kind
	// Message is what went wrong, in words.
	Message string
	// Line and Column are where in a program the mistake is, from 1, or 0 if it is in none.
	Line, Column int
}

// Error is the message.
func (e *Error) Error() string {
	return e.Message
}

// Make makes the error of a status of the C ABI, which gives no detail.
func Make(status int32, message string, line, column uint32, _ *string) error {
	return &Error{Kind: Kind(status), Message: message, Line: int(line), Column: int(column)}
}

// MakeInvalidArgument makes the error of a value that the library was not given.
func MakeInvalidArgument(message string) error {
	return New(InvalidInput, message)
}

// New makes an error with a message that starts with the kind, as those of the library do.
func New(kind Kind, message string) error {
	return &Error{Kind: kind, Message: fmt.Sprintf("%s: %s", kind, message)}
}
