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
#cgo CFLAGS: -I${SRCDIR}/internal/native
#include "qrace_tuner.h"
*/
import "C"

import (
	"runtime"

	_ "github.com/qrace-org/qrace-go/tuner/internal/native"
)

// call runs a function of the C ABI and turns its failure into an *Error.
func call(action func() C.QraceTunerStatus) error {
	// The message of a failure is kept per thread, and a goroutine may change threads between
	// two calls into C. A progress callback runs on the thread of its tune.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	status := action()
	if status == C.QRACE_TUNER_OK {
		return nil
	}
	return toError(status, C.GoString(C.qrace_tuner_last_error_message()))
}

// toError is the error of a status the library gave, and its message.
func toError(status C.QraceTunerStatus, message string) *Error {
	kind := ErrorKind(status)
	if kind < Connection || kind > AnalysisFailed {
		kind = Internal
	}
	return &Error{Kind: kind, Message: message}
}

// takeString copies a string the library gave the caller, and frees it.
func takeString(text *C.char) string {
	defer C.qrace_tuner_free_string(text)
	return C.GoString(text)
}
