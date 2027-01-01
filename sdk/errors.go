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

// Package qrace builds, draws and simulates quantum circuits, and fits them to a device, with the names of Qiskit.
package qrace

import (
	"fmt"

	"github.com/qrace-org/qrace-go/sdk/internal/failure"
	layer "github.com/qrace-org/qrace-go/sdk/internal/generated/qrace"
	_ "github.com/qrace-org/qrace-go/sdk/internal/native"
)

// Version is the version of qrace that this package is of.
const Version = layer.Version

// ErrorKind is the broad cause of an Error, for callers that react differently to each. Its String names it, as in
// "invalid input".
type ErrorKind = failure.Kind

const (
	// ConnectionError: a server could not be reached, or the connection broke.
	ConnectionError = failure.ConnectionError
	// Timeout: a server did not answer in time.
	Timeout = failure.Timeout
	// BackendError: a server or a quantum computer reported a failure of its own, such as a job that failed.
	BackendError = failure.BackendError
	// Unsupported: what is asked is not supported.
	Unsupported = failure.Unsupported
	// InvalidInput: a value cannot be used, or a program has a mistake in it.
	InvalidInput = failure.InvalidInput
	// Internal: a fault of qrace's own.
	Internal = failure.Internal
)

// Error is what the library refused: errors.As finds it in the error of a call. It has a Kind, a Message that says
// what went wrong, and the Line and the Column of a program the mistake is at, from 1, or 0 if it is in none.
type Error = failure.Error

func newError(kind ErrorKind, format string, values ...any) error {
	return failure.New(kind, fmt.Sprintf(format, values...))
}

// must gives a value that the library can always give, of what is already made. A failure is a fault of its own.
func must[Value any](value Value, err error) Value {
	if err != nil {
		panic(err)
	}
	return value
}

// integer is any type that the library, or a user, has a whole number as.
type integer interface {
	~int | ~int32 | ~uint8 | ~uint32 | ~uint64
}

// convert gives a number as the type that the library takes, if it has room for it.
func convert[To, From integer](name string, value From) (To, error) {
	converted := To(value)
	if From(converted) != value || (converted < 0) != (value < 0) {
		return 0, newError(InvalidInput, "'%s' is %d, which is out of its range", name, value)
	}
	return converted, nil
}
