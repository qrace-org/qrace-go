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

// Package cloud asks a cloud for all that its API does: its devices, bookings, projects and jobs.
// Circuits are run with qrace's own module. A Server is a cloud of one's own, for as long as a
// program runs. It wraps qrace-cloud through its C ABI.
package cloud

import "fmt"

// ErrorKind is why a cloud did not do what it was asked, for callers that react differently to
// each.
type ErrorKind int32

const (
	// InvalidInput: what was asked makes no sense.
	InvalidInput ErrorKind = iota + 1
	// Unauthenticated: the token is none that the cloud knows, or it has ended.
	Unauthenticated
	// Forbidden: the user may not do that.
	Forbidden
	// NotFound: there is no such thing, or none that the user may see.
	NotFound
	// Conflict: it cannot be done as things are now.
	Conflict
	// TooManyRequests: too much was asked in a short time.
	TooManyRequests
	// Unavailable: the cloud, a device or a database cannot be used now. It may work later.
	Unavailable
	// IO: a file could not be read or written.
	IO
	// Internal: a fault in qrace-cloud itself.
	Internal
)

// String names the kind, as in "invalid input".
func (k ErrorKind) String() string {
	switch k {
	case InvalidInput:
		return "invalid input"
	case Unauthenticated:
		return "unauthenticated"
	case Forbidden:
		return "forbidden"
	case NotFound:
		return "not found"
	case Conflict:
		return "conflict"
	case TooManyRequests:
		return "too many requests"
	case Unavailable:
		return "unavailable"
	case IO:
		return "io"
	case Internal:
		return "internal"
	default:
		return "unknown"
	}
}

// Error is what every failing call returns.
type Error struct {
	Kind ErrorKind
	// Message is in the words of the cloud, if it answered.
	Message string
}

// Error is the message.
func (e *Error) Error() string {
	return e.Message
}

// Is reports whether target is an *Error of the same kind, so that
// errors.Is(err, &cloud.Error{Kind: cloud.NotFound}) works.
func (e *Error) Is(target error) bool {
	other, ok := target.(*Error)
	return ok && other.Kind == e.Kind
}

// invalid is an InvalidInput error with a message of the format and arguments.
func invalid(format string, arguments ...any) error {
	return &Error{Kind: InvalidInput, Message: fmt.Sprintf(format, arguments...)}
}
