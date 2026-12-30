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
	"maps"
	"runtime"
	"slices"
	"unsafe"

	"github.com/qrace-org/qrace-go/control"
	"github.com/qrace-org/qrace-go/control/internal/input"
)

// Sequence is a sequence the library has checked. Its cleanup frees the library's handle.
type Sequence struct{ pointer *C.QraceControlSequence }

// Waveform is a waveform or a weight of a sequence.
type Waveform struct {
	Data  []float64
	Index *uint32
}

// AcquisitionSpec is room for what a program acquires.
type AcquisitionSpec struct {
	NumBins uint32
	Index   *uint32
}

// NewSequence has the library check and hold a sequence.
func NewSequence(
	program string, waveforms, weights map[string]Waveform, acquisitions map[string]AcquisitionSpec,
) (*Sequence, error) {
	var memory arena
	defer memory.free()
	cProgram, err := memory.text("program", program)
	if err != nil {
		return nil, err
	}
	cWaveforms, err := newWaveforms(&memory, waveforms)
	if err != nil {
		return nil, err
	}
	cWeights, err := newWaveforms(&memory, weights)
	if err != nil {
		return nil, err
	}
	cAcquisitions, err := newAcquisitionSpecs(&memory, acquisitions)
	if err != nil {
		return nil, err
	}
	sequence := &Sequence{}
	err = call(func() C.QraceControlStatus {
		return C.qrace_control_sequence_new(
			cProgram,
			unsafe.SliceData(cWaveforms), C.size_t(len(cWaveforms)),
			unsafe.SliceData(cWeights), C.size_t(len(cWeights)),
			unsafe.SliceData(cAcquisitions), C.size_t(len(cAcquisitions)),
			&sequence.pointer,
		)
	})
	if err != nil {
		return nil, err
	}
	sequence.freeOnceUnused()
	return sequence, nil
}

// ReadSequence has the library read and check the text of a sequence file.
func ReadSequence(text string, format control.Format) (*Sequence, error) {
	cFormat, err := getFormat(format)
	if err != nil {
		return nil, err
	}
	cText, err := newText("the sequence", text)
	if err != nil {
		return nil, err
	}
	defer C.free(unsafe.Pointer(cText))
	sequence := &Sequence{}
	err = call(func() C.QraceControlStatus { return C.qrace_control_sequence_read(cText, cFormat, &sequence.pointer) })
	if err != nil {
		return nil, err
	}
	sequence.freeOnceUnused()
	return sequence, nil
}

// freeOnceUnused frees the library's handle once nothing refers to the sequence.
func (s *Sequence) freeOnceUnused() {
	runtime.AddCleanup(s, func(pointer *C.QraceControlSequence) { C.qrace_control_sequence_free(pointer) }, s.pointer)
}

func newWaveforms(memory *arena, waveforms map[string]Waveform) ([]C.QraceControlWaveform, error) {
	written := newArray[C.QraceControlWaveform](memory, len(waveforms))
	for position, name := range slices.Sorted(maps.Keys(waveforms)) {
		cName, err := memory.text("name", name)
		if err != nil {
			return nil, err
		}
		waveform := waveforms[name]
		written[position] = C.QraceControlWaveform{
			name:   cName,
			data:   newCopy[C.double](memory, waveform.Data),
			length: C.size_t(len(waveform.Data)),
			index:  newIndex(memory, waveform.Index),
		}
	}
	return written, nil
}

// newAcquisitionSpecs lays specs out in C memory, in the order of their names.
func newAcquisitionSpecs(
	memory *arena, specs map[string]AcquisitionSpec,
) ([]C.QraceControlAcquisitionSpec, error) {
	written := newArray[C.QraceControlAcquisitionSpec](memory, len(specs))
	for position, name := range slices.Sorted(maps.Keys(specs)) {
		cName, err := memory.text("name", name)
		if err != nil {
			return nil, err
		}
		spec := specs[name]
		written[position] = C.QraceControlAcquisitionSpec{
			name: cName, num_bins: C.uint32_t(spec.NumBins), index: newIndex(memory, spec.Index),
		}
	}
	return written, nil
}

// newIndex copies an index to C memory; nil for none.
func newIndex(memory *arena, index *uint32) *C.uint32_t {
	if index == nil {
		return nil
	}
	return newCopy[C.uint32_t](memory, []uint32{*index})
}

// UploadSequence replaces the sequence of a sequencer. A nil sequence holds none.
func (c *QbloxCluster) UploadSequence(slot, sequencer uint32, sequence *Sequence) error {
	if sequence == nil {
		return input.Invalid("the zero qblox.Sequence holds none: make one with NewSequence")
	}
	defer runtime.KeepAlive(sequence)
	return call(func() C.QraceControlStatus {
		return C.qrace_control_qblox_upload_sequence(c.handle, C.uint32_t(slot), C.uint32_t(sequencer), sequence.pointer)
	})
}

func (c *QbloxCluster) DeleteAcquisitionData(slot, sequencer uint32) error {
	return call(func() C.QraceControlStatus {
		return C.qrace_control_qblox_delete_acquisition_data(c.handle, C.uint32_t(slot), C.uint32_t(sequencer))
	})
}

func (c *QbloxCluster) StoreScopeAcquisition(slot, sequencer uint32, name string) error {
	cName, textErr := newText("name", name)
	if textErr != nil {
		return textErr
	}
	defer C.free(unsafe.Pointer(cName))
	return call(func() C.QraceControlStatus {
		return C.qrace_control_qblox_store_scope_acquisition(c.handle, C.uint32_t(slot), C.uint32_t(sequencer), cName)
	})
}

// ScopePath is the raw input of one path.
type ScopePath struct {
	Data         []float64
	IsOutOfRange bool
	AvgCnt       uint32
}

// Acquisition is one named acquisition of a sequencer, copied out of the library.
type Acquisition struct {
	Name                                          string
	Index                                         uint32
	ScopePath0, ScopePath1                        ScopePath
	IntegrationPath0, IntegrationPath1, Threshold []float64
	AvgCnt                                        []uint32
}

func (c *QbloxCluster) GetAcquisitions(slot, sequencer uint32) ([]Acquisition, error) {
	var cAcquisitions *C.QraceControlAcquisitions
	err := call(func() C.QraceControlStatus {
		return C.qrace_control_qblox_get_acquisitions(c.handle, C.uint32_t(slot), C.uint32_t(sequencer), &cAcquisitions)
	})
	if err != nil {
		return nil, err
	}
	defer C.qrace_control_acquisitions_free(cAcquisitions)
	return getAcquisitions(cAcquisitions)
}

// getAcquisitions copies the library's acquisitions into Go.
func getAcquisitions(cAcquisitions *C.QraceControlAcquisitions) ([]Acquisition, error) {
	var count C.size_t
	if err := call(func() C.QraceControlStatus { return C.qrace_control_acquisitions_get_count(cAcquisitions, &count) }); err != nil {
		return nil, err
	}
	acquisitions := make([]Acquisition, count)
	for index := range acquisitions {
		var entry C.QraceControlAcquisition
		err := call(func() C.QraceControlStatus {
			return C.qrace_control_acquisitions_get(cAcquisitions, C.size_t(index), &entry)
		})
		if err != nil {
			return nil, err
		}
		acquisitions[index] = getAcquisition(&entry)
	}
	return acquisitions, nil
}

// getAcquisition copies an acquisition of the library's.
func getAcquisition(entry *C.QraceControlAcquisition) Acquisition {
	return Acquisition{
		Name:             C.GoString(entry.name),
		Index:            uint32(entry.index),
		ScopePath0:       getScopePath(entry.scope_path0),
		ScopePath1:       getScopePath(entry.scope_path1),
		IntegrationPath0: getCopy[float64](entry.integration_path0, entry.integration_path0_length),
		IntegrationPath1: getCopy[float64](entry.integration_path1, entry.integration_path1_length),
		Threshold:        getCopy[float64](entry.threshold, entry.threshold_length),
		AvgCnt:           getCopy[uint32](entry.avg_cnt, entry.avg_cnt_length),
	}
}

func getScopePath(path C.QraceControlScopePath) ScopePath {
	return ScopePath{
		Data:         getCopy[float64](path.data, path.length),
		IsOutOfRange: bool(path.is_out_of_range),
		AvgCnt:       uint32(path.avg_cnt),
	}
}
