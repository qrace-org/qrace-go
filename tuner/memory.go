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
#include <stdlib.h>
#include "qrace_tuner.h"
*/
import "C"

import (
	"strings"
	"unsafe"
)

// cMemory is what C memory a call is given, freed once the call returns: a C struct may not
// point to Go memory.
type cMemory struct {
	pointers []unsafe.Pointer
}

// alloc gives zeroed C memory, which free frees.
func (m *cMemory) alloc(size uintptr) unsafe.Pointer {
	if size == 0 {
		size = 1
	}
	pointer := C.calloc(1, C.size_t(size))
	m.pointers = append(m.pointers, pointer)
	return pointer
}

// copyText is text as a C string; name says what it is in the error for a zero byte.
func (m *cMemory) copyText(text, name string) (*C.char, error) {
	converted, err := toCString(text, name)
	if err != nil {
		return nil, err
	}
	m.pointers = append(m.pointers, unsafe.Pointer(converted))
	return converted, nil
}

// copyOptionalText is text as a C string, or null if it is empty.
func (m *cMemory) copyOptionalText(text, name string) (*C.char, error) {
	if text == "" {
		return nil, nil
	}
	return m.copyText(text, name)
}

// copyTexts is an array of C strings and its length, or null if there are none.
func (m *cMemory) copyTexts(texts []string, name string) (**C.char, C.size_t, error) {
	if len(texts) == 0 {
		return nil, 0, nil
	}
	size := uintptr(len(texts)) * unsafe.Sizeof((*C.char)(nil))
	array := unsafe.Slice((**C.char)(m.alloc(size)), len(texts))
	for i, text := range texts {
		converted, err := m.copyText(text, name)
		if err != nil {
			return nil, 0, err
		}
		array[i] = converted
	}
	return &array[0], C.size_t(len(texts)), nil
}

// free releases the C memory that m has handed out, which must not be used after.
func (m *cMemory) free() {
	for _, pointer := range m.pointers {
		C.free(pointer)
	}
}

// toCString is text as a C string, which the caller frees. A zero byte would end it early, so
// it is refused.
func toCString(text, name string) (*C.char, error) {
	if strings.ContainsRune(text, 0) {
		return nil, invalid("%s holds a zero byte", name)
	}
	return C.CString(text), nil
}
