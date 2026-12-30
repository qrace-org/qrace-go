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

// ConversionOptions is what a program is given when it is converted, held by the library. A nil
// one gives it nothing. Its cleanup frees the library's handle.
type ConversionOptions struct {
	pointer *C.QraceControlConversionOptions
}

// NewConversionOptions makes options with nothing in them.
func NewConversionOptions() (*ConversionOptions, error) {
	options := &ConversionOptions{}
	if err := call(func() C.QraceControlStatus { return C.qrace_control_conversion_options_new(&options.pointer) }); err != nil {
		return nil, err
	}
	runtime.AddCleanup(options, func(pointer *C.QraceControlConversionOptions) {
		C.qrace_control_conversion_options_free(pointer)
	}, options.pointer)
	return options, nil
}

// get is the library's pointer, or nil for none. The caller keeps the options alive until the
// library is done with it.
func (o *ConversionOptions) get() *C.QraceControlConversionOptions {
	if o == nil {
		return nil
	}
	return o.pointer
}

// AddBools gives an input that is a bool, with no dimensions, or an array of them.
func (o *ConversionOptions) AddBools(name string, values []bool, dimensions []int) error {
	return o.add(name, dimensions, func(cName *C.char, shape *C.size_t, count C.size_t) C.QraceControlStatus {
		return C.qrace_control_conversion_options_add_bools(o.pointer, cName,
			(*C.bool)(unsafe.SliceData(values)), C.size_t(len(values)), shape, count)
	})
}

// AddIntegers gives an input that is a whole number, or an array of them.
func (o *ConversionOptions) AddIntegers(name string, values []int64, dimensions []int) error {
	return o.add(name, dimensions, func(cName *C.char, shape *C.size_t, count C.size_t) C.QraceControlStatus {
		return C.qrace_control_conversion_options_add_integers(o.pointer, cName,
			(*C.int64_t)(unsafe.SliceData(values)), C.size_t(len(values)), shape, count)
	})
}

// AddFloats gives an input that is a number, or an array of them.
func (o *ConversionOptions) AddFloats(name string, values []float64, dimensions []int) error {
	return o.add(name, dimensions, func(cName *C.char, shape *C.size_t, count C.size_t) C.QraceControlStatus {
		return C.qrace_control_conversion_options_add_floats(o.pointer, cName,
			(*C.double)(unsafe.SliceData(values)), C.size_t(len(values)), shape, count)
	})
}

func (o *ConversionOptions) add(
	name string, dimensions []int, action func(name *C.char, shape *C.size_t, count C.size_t) C.QraceControlStatus,
) error {
	cName, err := newText("name", name)
	if err != nil {
		return err
	}
	defer C.free(unsafe.Pointer(cName))
	defer runtime.KeepAlive(o)
	shape := make([]C.size_t, len(dimensions))
	for index, length := range dimensions {
		shape[index] = C.size_t(length)
	}
	return call(func() C.QraceControlStatus { return action(cName, unsafe.SliceData(shape), C.size_t(len(shape))) })
}

// AddInclude gives the text of a file the program includes.
func (o *ConversionOptions) AddInclude(name, text string) error {
	var memory arena
	defer memory.free()
	cName, err := memory.text("name", name)
	if err != nil {
		return err
	}
	cText, err := memory.text("text", text)
	if err != nil {
		return err
	}
	defer runtime.KeepAlive(o)
	return call(func() C.QraceControlStatus {
		return C.qrace_control_conversion_options_add_include(o.pointer, cName, cText)
	})
}

// SetLoopStrategy says how a `for` that the instrument can run is converted.
func (o *ConversionOptions) SetLoopStrategy(strategy uint32) error {
	defer runtime.KeepAlive(o)
	return call(func() C.QraceControlStatus {
		return C.qrace_control_conversion_options_set_loop_strategy(o.pointer, C.uint32_t(strategy))
	})
}

// SetTimeStep says how long 1dt is, in seconds.
func (o *ConversionOptions) SetTimeStep(seconds float64) error {
	defer runtime.KeepAlive(o)
	return call(func() C.QraceControlStatus {
		return C.qrace_control_conversion_options_set_time_step(o.pointer, C.double(seconds))
	})
}

// SetMaxOperations sets the most operations the schedule may have.
func (o *ConversionOptions) SetMaxOperations(max uint64) error {
	defer runtime.KeepAlive(o)
	return call(func() C.QraceControlStatus {
		return C.qrace_control_conversion_options_set_max_operations(o.pointer, C.uint64_t(max))
	})
}

// SetDevice gives the device the program is for, which says how long its gates take.
func (o *ConversionOptions) SetDevice(device Document[DeviceConfig]) error {
	h, err := device.get()
	if err != nil {
		return err
	}
	defer runtime.KeepAlive(o)
	defer runtime.KeepAlive(h)
	return call(func() C.QraceControlStatus {
		return C.qrace_control_conversion_options_set_device(o.pointer, (*C.QraceControlDeviceConfig)(h.pointer))
	})
}
