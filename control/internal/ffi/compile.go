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

// QbloxCompile compiles a timed schedule for the clusters of a hardware configuration.
func QbloxCompile(timed Document[TimedSchedule], hardware Document[HardwareConfig]) (Document[CompiledInstructions], error) {
	timedHandle, err := timed.get()
	if err != nil {
		return Document[CompiledInstructions]{}, err
	}
	hardwareHandle, err := hardware.get()
	if err != nil {
		return Document[CompiledInstructions]{}, err
	}
	defer runtime.KeepAlive(timedHandle)
	defer runtime.KeepAlive(hardwareHandle)
	return produce[CompiledInstructions](func(output *unsafe.Pointer) C.QraceControlStatus {
		return C.qrace_control_qblox_compile(
			(*C.QraceControlTimedSchedule)(timedHandle.pointer),
			(*C.QraceControlHardwareConfig)(hardwareHandle.pointer),
			(**C.QraceControlCompiledInstructions)(unsafe.Pointer(output)),
		)
	})
}

// CompileToDevice compiles a schedule of gates and pulses to a timed schedule.
func CompileToDevice(gates Document[Schedule], device Document[DeviceConfig]) (Document[TimedSchedule], error) {
	scheduleHandle, err := gates.get()
	if err != nil {
		return Document[TimedSchedule]{}, err
	}
	deviceHandle, err := device.get()
	if err != nil {
		return Document[TimedSchedule]{}, err
	}
	defer runtime.KeepAlive(scheduleHandle)
	defer runtime.KeepAlive(deviceHandle)
	return produce[TimedSchedule](func(output *unsafe.Pointer) C.QraceControlStatus {
		return C.qrace_control_compile_to_device(
			(*C.QraceControlSchedule)(scheduleHandle.pointer),
			(*C.QraceControlDeviceConfig)(deviceHandle.pointer),
			(**C.QraceControlTimedSchedule)(unsafe.Pointer(output)),
		)
	})
}

// ConvertToSchedule converts an OpenQASM 3 program to a schedule. Options that are nil are
// none.
func ConvertToSchedule(program string, options *ConversionOptions) (Document[Schedule], error) {
	cProgram, err := newText("program", program)
	if err != nil {
		return Document[Schedule]{}, err
	}
	defer C.free(unsafe.Pointer(cProgram))
	defer runtime.KeepAlive(options)
	return produce[Schedule](func(output *unsafe.Pointer) C.QraceControlStatus {
		return C.qrace_control_convert_to_schedule(
			cProgram, options.get(), (**C.QraceControlSchedule)(unsafe.Pointer(output)),
		)
	})
}

// ScheduleWithRepetitions gives a copy of a schedule that is run another number of times.
func ScheduleWithRepetitions(gates Document[Schedule], repetitions uint32) (Document[Schedule], error) {
	handle, err := gates.get()
	if err != nil {
		return Document[Schedule]{}, err
	}
	defer runtime.KeepAlive(handle)
	return produce[Schedule](func(output *unsafe.Pointer) C.QraceControlStatus {
		return C.qrace_control_schedule_with_repetitions(
			(*C.QraceControlSchedule)(handle.pointer), C.uint32_t(repetitions),
			(**C.QraceControlSchedule)(unsafe.Pointer(output)),
		)
	})
}

// Compile compiles an OpenQASM 3 program to instructions. Options that are nil are none.
func Compile(
	program string,
	device Document[DeviceConfig],
	hardware Document[HardwareConfig],
	repetitions uint32,
	options *ConversionOptions,
) (Document[CompiledInstructions], error) {
	deviceHandle, err := device.get()
	if err != nil {
		return Document[CompiledInstructions]{}, err
	}
	hardwareHandle, err := hardware.get()
	if err != nil {
		return Document[CompiledInstructions]{}, err
	}
	cProgram, err := newText("program", program)
	if err != nil {
		return Document[CompiledInstructions]{}, err
	}
	defer C.free(unsafe.Pointer(cProgram))
	defer runtime.KeepAlive(deviceHandle)
	defer runtime.KeepAlive(hardwareHandle)
	defer runtime.KeepAlive(options)
	return produce[CompiledInstructions](func(output *unsafe.Pointer) C.QraceControlStatus {
		return C.qrace_control_compile(
			cProgram,
			(*C.QraceControlDeviceConfig)(deviceHandle.pointer),
			(*C.QraceControlHardwareConfig)(hardwareHandle.pointer),
			C.uint32_t(repetitions),
			options.get(),
			(**C.QraceControlCompiledInstructions)(unsafe.Pointer(output)),
		)
	})
}

// ClusterNames are the names of the clusters that instructions were compiled for.
func ClusterNames(compiled Document[CompiledInstructions]) ([]string, error) {
	h, err := compiled.get()
	if err != nil {
		return nil, err
	}
	defer runtime.KeepAlive(h)
	pointer := (*C.QraceControlCompiledInstructions)(h.pointer)
	var count C.size_t
	if err := call(func() C.QraceControlStatus {
		return C.qrace_control_compiled_instructions_get_name_count(pointer, &count)
	}); err != nil {
		return nil, err
	}
	names := make([]string, count)
	for index := range names {
		var name *C.char
		err := call(func() C.QraceControlStatus {
			return C.qrace_control_compiled_instructions_get_name(pointer, C.size_t(index), &name)
		})
		if err != nil {
			return nil, err
		}
		names[index] = C.GoString(name)
	}
	return names, nil
}

// Generic is what to set the local oscillators outside the clusters to.
func Generic(compiled Document[CompiledInstructions]) (map[string]float64, error) {
	h, err := compiled.get()
	if err != nil {
		return nil, err
	}
	defer runtime.KeepAlive(h)
	pointer := (*C.QraceControlCompiledInstructions)(h.pointer)
	var count C.size_t
	err = call(func() C.QraceControlStatus {
		return C.qrace_control_compiled_instructions_get_generic_count(pointer, &count)
	})
	if err != nil {
		return nil, err
	}
	generic := make(map[string]float64, count)
	for index := range int(count) {
		var name *C.char
		var value C.double
		err := call(func() C.QraceControlStatus {
			return C.qrace_control_compiled_instructions_get_generic(pointer, C.size_t(index), &name, &value)
		})
		if err != nil {
			return nil, err
		}
		generic[C.GoString(name)] = float64(value)
	}
	return generic, nil
}

// Cluster is the instructions of the cluster of a name.
func Cluster(compiled Document[CompiledInstructions], name string) (Document[ClusterInstructions], error) {
	h, err := compiled.get()
	if err != nil {
		return Document[ClusterInstructions]{}, err
	}
	defer runtime.KeepAlive(h)
	cName, err := newText("name", name)
	if err != nil {
		return Document[ClusterInstructions]{}, err
	}
	defer C.free(unsafe.Pointer(cName))
	return produce[ClusterInstructions](func(output *unsafe.Pointer) C.QraceControlStatus {
		return C.qrace_control_compiled_instructions_get_cluster(
			(*C.QraceControlCompiledInstructions)(h.pointer), cName, (**C.QraceControlClusterInstructions)(unsafe.Pointer(output)),
		)
	})
}
