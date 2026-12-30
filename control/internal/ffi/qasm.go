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

package ffi

/*
#include <stdlib.h>
#include "qrace_control.h"
*/
import "C"

import (
	"runtime"
	"unsafe"
)

func QasmParse(program string) (string, error) {
	cProgram, textErr := newText("program", program)
	if textErr != nil {
		return "", textErr
	}
	defer C.free(unsafe.Pointer(cProgram))
	return callForJSON(func(json **C.char) C.QraceControlStatus {
		return C.qrace_control_qasm_parse(cProgram, json)
	})
}

// QasmInspect reads what a program declares. The options, which give the files it includes,
// may be nil.
func QasmInspect(program string, options *ConversionOptions) (string, error) {
	cProgram, textErr := newText("program", program)
	if textErr != nil {
		return "", textErr
	}
	defer C.free(unsafe.Pointer(cProgram))
	defer runtime.KeepAlive(options)
	var pointer *C.QraceControlConversionOptions
	if options != nil {
		pointer = options.pointer
	}
	return callForJSON(func(json **C.char) C.QraceControlStatus {
		return C.qrace_control_qasm_inspect(cProgram, pointer, json)
	})
}
