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

	"github.com/qrace-org/qrace-go/control"
	"github.com/qrace-org/qrace-go/control/internal/input"
)

// Kind is a type of document, as the type parameter of a Document.
type Kind interface{ kind() kind }

type kind int

const (
	hardwareConfig kind = iota
	deviceConfig
	schedule
	timedSchedule
	compiledInstructions
	clusterInstructions
)

// The kinds of document.
type (
	HardwareConfig       struct{}
	DeviceConfig         struct{}
	Schedule             struct{}
	TimedSchedule        struct{}
	CompiledInstructions struct{}
	ClusterInstructions  struct{}
)

func (HardwareConfig) kind() kind       { return hardwareConfig }
func (DeviceConfig) kind() kind         { return deviceConfig }
func (Schedule) kind() kind             { return schedule }
func (TimedSchedule) kind() kind        { return timedSchedule }
func (CompiledInstructions) kind() kind { return compiledInstructions }
func (ClusterInstructions) kind() kind  { return clusterInstructions }

// kindNames are what the Go types that hold each kind are called.
var kindNames = [...]string{
	"qblox.HardwareConfig", "schedule.DeviceConfig", "schedule.Schedule", "schedule.TimedSchedule",
	"compiled instructions", "qblox.ClusterInstructions",
}

// Document is a document the library has read and checked, which cannot change. Its zero value
// holds none, and is refused where one is wanted. Copies share the library's handle, which is
// freed once no copy is left.
type Document[K Kind] struct{ handle *handle }

type handle struct {
	pointer unsafe.Pointer
	kind    kind
}

// Parse has the library read and check the text of a document.
func Parse[K Kind](text string, format control.Format) (Document[K], error) {
	var k K
	cFormat, err := getFormat(format)
	if err != nil {
		return Document[K]{}, err
	}
	cText, err := newText(kindNames[k.kind()], text)
	if err != nil {
		return Document[K]{}, err
	}
	defer C.free(unsafe.Pointer(cText))
	return produce[K](func(output *unsafe.Pointer) C.QraceControlStatus {
		return readDocument(k.kind(), cText, cFormat, output)
	})
}

// Read has the library read and check a file of a document, of the format its extension names.
func Read[K Kind](path string) (Document[K], error) {
	text, format, err := input.ReadFile(path)
	if err != nil {
		return Document[K]{}, err
	}
	return Parse[K](text, format)
}

// New has the library read and check a value that marshals to the JSON of a document.
func New[K Kind](value any) (Document[K], error) {
	var k K
	text, err := input.Marshal(kindNames[k.kind()], value)
	if err != nil {
		return Document[K]{}, err
	}
	return Parse[K](text, control.JSON)
}

// Document is the library's document, for the packages of qrace-control that take one.
func (d Document[K]) Document() Document[K] { return d }

// JSON is the document as the library writes it.
func (d Document[K]) JSON() (string, error) {
	h, err := d.get()
	if err != nil {
		return "", err
	}
	defer runtime.KeepAlive(h)
	return callForJSON(func(json **C.char) C.QraceControlStatus { return toJSON(h, json) })
}

// MarshalJSON writes the document; the zero value is an error.
func (d Document[K]) MarshalJSON() ([]byte, error) {
	text, err := d.JSON()
	return []byte(text), err
}

// UnmarshalJSON reads and checks a document.
func (d *Document[K]) UnmarshalJSON(text []byte) error {
	parsed, err := Parse[K](string(text), control.JSON)
	*d = parsed
	return err
}

// get is the handle, or an error for the zero value. The caller keeps the handle alive until the
// library is done with its pointer.
func (d Document[K]) get() (*handle, error) {
	if d.handle == nil {
		var k K
		return nil, input.Invalid("the zero %s holds none: make one with Parse, Read or New", kindNames[k.kind()])
	}
	return d.handle, nil
}

// produce runs a call that writes a handle, and holds what it wrote.
func produce[K Kind](action func(output *unsafe.Pointer) C.QraceControlStatus) (Document[K], error) {
	var k K
	var pointer unsafe.Pointer
	if err := call(func() C.QraceControlStatus { return action(&pointer) }); err != nil {
		return Document[K]{}, err
	}
	h := &handle{pointer: pointer, kind: k.kind()}
	// The cleanup is given a copy of the handle: one that refers to h would keep h alive.
	runtime.AddCleanup(h, freeHandle, handle{pointer: pointer, kind: k.kind()})
	return Document[K]{h}, nil
}

func getFormat(format control.Format) (C.QraceControlFormat, error) {
	switch format {
	case control.JSON:
		return C.QRACE_CONTROL_FORMAT_JSON, nil
	case control.YAML:
		return C.QRACE_CONTROL_FORMAT_YAML, nil
	case control.TOML:
		return C.QRACE_CONTROL_FORMAT_TOML, nil
	}
	return 0, input.Invalid("the format is %d, and must be control.JSON, YAML or TOML", int(format))
}

// readDocument has the library parse text as a document of a kind.
func readDocument(k kind, text *C.char, format C.QraceControlFormat, output *unsafe.Pointer) C.QraceControlStatus {
	switch k {
	case hardwareConfig:
		return C.qrace_control_hardware_config_read(text, format, (**C.QraceControlHardwareConfig)(unsafe.Pointer(output)))
	case deviceConfig:
		return C.qrace_control_device_config_read(text, format, (**C.QraceControlDeviceConfig)(unsafe.Pointer(output)))
	case schedule:
		return C.qrace_control_schedule_read(text, format, (**C.QraceControlSchedule)(unsafe.Pointer(output)))
	case timedSchedule:
		return C.qrace_control_timed_schedule_read(text, format, (**C.QraceControlTimedSchedule)(unsafe.Pointer(output)))
	case clusterInstructions:
		return C.qrace_control_cluster_instructions_read(text, format, (**C.QraceControlClusterInstructions)(unsafe.Pointer(output)))
	}
	panic("compiled instructions are made by compiling, not read")
}

func toJSON(h *handle, json **C.char) C.QraceControlStatus {
	switch h.kind {
	case hardwareConfig:
		return C.qrace_control_hardware_config_to_json((*C.QraceControlHardwareConfig)(h.pointer), json)
	case deviceConfig:
		return C.qrace_control_device_config_to_json((*C.QraceControlDeviceConfig)(h.pointer), json)
	case schedule:
		return C.qrace_control_schedule_to_json((*C.QraceControlSchedule)(h.pointer), json)
	case timedSchedule:
		return C.qrace_control_timed_schedule_to_json((*C.QraceControlTimedSchedule)(h.pointer), json)
	case compiledInstructions:
		return C.qrace_control_compiled_instructions_to_json((*C.QraceControlCompiledInstructions)(h.pointer), json)
	default:
		return C.qrace_control_cluster_instructions_to_json((*C.QraceControlClusterInstructions)(h.pointer), json)
	}
}

// freeHandle frees a document, by the function of its kind.
func freeHandle(h handle) {
	switch h.kind {
	case hardwareConfig:
		C.qrace_control_hardware_config_free((*C.QraceControlHardwareConfig)(h.pointer))
	case deviceConfig:
		C.qrace_control_device_config_free((*C.QraceControlDeviceConfig)(h.pointer))
	case schedule:
		C.qrace_control_schedule_free((*C.QraceControlSchedule)(h.pointer))
	case timedSchedule:
		C.qrace_control_timed_schedule_free((*C.QraceControlTimedSchedule)(h.pointer))
	case compiledInstructions:
		C.qrace_control_compiled_instructions_free((*C.QraceControlCompiledInstructions)(h.pointer))
	default:
		C.qrace_control_cluster_instructions_free((*C.QraceControlClusterInstructions)(h.pointer))
	}
}
