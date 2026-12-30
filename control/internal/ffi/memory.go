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
	"slices"
	"strings"
	"unsafe"

	"github.com/qrace-org/qrace-go/control/internal/input"
)

// arena is C memory for what a call takes that holds pointers of its own, which C cannot be
// given in Go memory. Free it once the call is done.
type arena []unsafe.Pointer

func (a *arena) free() {
	for _, pointer := range *a {
		C.free(pointer)
	}
	*a = nil
}

// text copies text for C, as newText does.
func (a *arena) text(name, text string) (*C.char, error) {
	copied, err := newText(name, text)
	if err != nil {
		return nil, err
	}
	*a = append(*a, unsafe.Pointer(copied))
	return copied, nil
}

// newArray is zeroed C memory of length values of T, as a slice over it; nil for none.
func newArray[T any](a *arena, length int) []T {
	if length == 0 {
		return nil
	}
	var value T
	pointer := C.calloc(C.size_t(length), C.size_t(unsafe.Sizeof(value)))
	*a = append(*a, pointer)
	return unsafe.Slice((*T)(pointer), length)
}

// newCopy copies values to C memory, and returns where they start; nil for none.
func newCopy[C_ any, T any](a *arena, values []T) *C_ {
	copied := newArray[T](a, len(values))
	copy(copied, values)
	return (*C_)(unsafe.Pointer(unsafe.SliceData(copied)))
}

// newText copies text for C, refusing a zero byte, where C would end it early.
func newText(name, text string) (*C.char, error) {
	if strings.ContainsRune(text, 0) {
		return nil, input.Invalid("'%s' holds a zero byte", name)
	}
	return C.CString(text), nil
}

// getSlice is the library's array in place, never nil: copy what is kept.
func getSlice[T any, P any](start *P, length int) []T {
	if length == 0 {
		return []T{}
	}
	return unsafe.Slice((*T)(unsafe.Pointer(start)), length)
}

// getCopy copies the library's array, never nil.
func getCopy[T any, P any](start *P, length C.size_t) []T {
	return slices.Clone(getSlice[T](start, int(length)))
}

// getString is the library's string, or empty for none.
func getString(text *C.char) string {
	if text == nil {
		return ""
	}
	return C.GoString(text)
}

// getStrings copies the library's strings, never nil.
func getStrings(start **C.char, length C.size_t) []string {
	texts := getSlice[*C.char](start, int(length))
	copied := make([]string, len(texts))
	for index, text := range texts {
		copied[index] = C.GoString(text)
	}
	return copied
}
