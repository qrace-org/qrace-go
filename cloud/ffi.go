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

package cloud

/*
#cgo CFLAGS: -I${SRCDIR}/internal/native
#include <stdlib.h>
#include "qrace_cloud.h"
*/
import "C"

import (
	"runtime"
	"strings"
	"unsafe"

	_ "github.com/qrace-org/qrace-go/cloud/internal/native"
)

// call runs a function of the C ABI and turns its failure into an *Error.
func call(action func() C.QraceCloudStatus) error {
	// The message of a failure is kept per thread, and a goroutine may change threads between
	// two calls into C.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	status := action()
	if status == C.QRACE_CLOUD_OK {
		return nil
	}
	kind := ErrorKind(status)
	if kind < InvalidInput || kind > Internal {
		kind = Internal
	}
	return &Error{Kind: kind, Message: C.GoString(C.qrace_cloud_last_error_message())}
}

// takeString copies a string the library gave the caller, and frees it.
func takeString(text *C.char) string {
	defer C.qrace_cloud_free_string(text)
	return C.GoString(text)
}

// cTexts are the C strings that a call is given, freed once it returns.
type cTexts struct {
	pointers []*C.char
}

// copy is text as a C string; name says what it is in the error for a zero byte, which would end
// it early.
func (t *cTexts) copy(text, name string) (*C.char, error) {
	if strings.ContainsRune(text, 0) {
		return nil, invalid("%s holds a zero byte", name)
	}
	converted := C.CString(text)
	t.pointers = append(t.pointers, converted)
	return converted, nil
}

// copyOptional is text as a C string, or null if it is empty.
func (t *cTexts) copyOptional(text, name string) (*C.char, error) {
	if text == "" {
		return nil, nil
	}
	return t.copy(text, name)
}

// free releases the C strings, which must not be used after.
func (t *cTexts) free() {
	for _, pointer := range t.pointers {
		C.free(unsafe.Pointer(pointer))
	}
}
