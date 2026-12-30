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

package qblox

import (
	"encoding/json"
	"math"

	"github.com/qrace-org/qrace-go/control"
	"github.com/qrace-org/qrace-go/control/internal/ffi"
	"github.com/qrace-org/qrace-go/control/internal/input"
)

// Identity is a cluster's answer to *IDN?.
type Identity struct {
	Manufacturer string `json:"manufacturer"`
	Model        string `json:"model"`
	// Serial and FirmwareVersion are empty if the cluster did not report them.
	Serial          string      `json:"serial"`
	FirmwareVersion string      `json:"firmware_version"`
	ScpiVersion     ScpiVersion `json:"scpi_version"`
}

// ScpiVersion is the version of the SCPI command set a cluster's firmware speaks.
type ScpiVersion struct {
	Major uint32 `json:"major"`
	Minor uint32 `json:"minor"`
}

// Module is a module in one of a cluster's slots.
type Module struct {
	Slot uint32 `json:"slot"`
	// Model is as the cluster names it, for example "cluster_qcm".
	Model string `json:"model"`
	IsRF  bool   `json:"is_rf"`
}

// Sequence is what one sequencer runs: its program, waveforms, weights and acquisitions, held
// by the library and checked as NewSequence makes it. It cannot change. The zero value holds
// none, and is refused where one is wanted.
type Sequence struct{ handle *ffi.Sequence }

// NewSequence makes a sequence of a Q1ASM program, its waveforms and weights by name, and room
// for what it acquires by name. A map that is nil holds nothing.
//
// It fails with control.InvalidInput if the program is not ASCII or too long, a name is one a
// cluster cannot hold, or a sample is outside -1 to 1.
func NewSequence(
	program string, waveforms, weights map[string]Waveform, acquisitions map[string]AcquisitionSpec,
) (Sequence, error) {
	handle, err := ffi.NewSequence(
		program, getEntries(waveforms, newWaveform), getEntries(weights, newWaveform),
		getEntries(acquisitions, func(spec AcquisitionSpec) ffi.AcquisitionSpec {
			return ffi.AcquisitionSpec{NumBins: spec.NumBins, Index: spec.Index}
		}),
	)
	return Sequence{handle}, err
}

// ParseSequence has the library read and check the text of a sequence file of qblox-instruments,
// which is JSON.
//
// It fails with control.InvalidInput for what NewSequence refuses, an attribute a sequence
// lacks and a name that is given twice.
func ParseSequence(text string, format control.Format) (Sequence, error) {
	handle, err := ffi.ReadSequence(text, format)
	return Sequence{handle}, err
}

// ReadSequence reads a sequence file, as ParseSequence does its text.
func ReadSequence(path string) (Sequence, error) {
	text, format, err := input.ReadFile(path)
	if err != nil {
		return Sequence{}, err
	}
	return ParseSequence(text, format)
}

func newWaveform(waveform Waveform) ffi.Waveform {
	return ffi.Waveform{Data: waveform.Data, Index: waveform.Index}
}

// getEntries converts each value of a map.
func getEntries[T, U any](entries map[string]T, convert func(T) U) map[string]U {
	converted := make(map[string]U, len(entries))
	for name, entry := range entries {
		converted[name] = convert(entry)
	}
	return converted
}

// SequenceView is what a sequencer of compiled instructions runs, in the layout of
// qblox-instruments' sequence files. NewSequence makes a Sequence of its fields.
type SequenceView struct {
	// Program is Q1ASM source.
	Program      string                     `json:"program"`
	Waveforms    map[string]Waveform        `json:"waveforms"`
	Weights      map[string]Waveform        `json:"weights"`
	Acquisitions map[string]AcquisitionSpec `json:"acquisitions"`
}

// MarshalJSON writes every field, an empty one as {}, as the other languages do.
func (s SequenceView) MarshalJSON() ([]byte, error) {
	type fields SequenceView
	written := fields(s)
	if written.Waveforms == nil {
		written.Waveforms = map[string]Waveform{}
	}
	if written.Weights == nil {
		written.Weights = map[string]Waveform{}
	}
	if written.Acquisitions == nil {
		written.Acquisitions = map[string]AcquisitionSpec{}
	}
	return json.Marshal(written)
}

// Waveform holds samples a program plays, or integrates an input against.
type Waveform struct {
	// Data holds samples between -1 and 1.
	Data []float64 `json:"data"`
	// Index is the number the program refers to it by; the cluster picks one if it is nil.
	Index *uint32 `json:"index,omitempty"`
}

// AcquisitionSpec is room for what a program acquires.
type AcquisitionSpec struct {
	NumBins uint32 `json:"num_bins"`
	// Index is the number the program refers to it by; the cluster picks one if it is nil.
	Index *uint32 `json:"index,omitempty"`
}

// SequencerStatuses is how bad a sequencer's flags are. It and SequencerStates are named as in
// qrace-control and qblox-instruments.
type SequencerStatuses string

const (
	StatusOkay    SequencerStatuses = "OKAY"
	StatusWarning SequencerStatuses = "WARNING"
	StatusError   SequencerStatuses = "ERROR"
)

// SequencerStates is where a sequencer is in a run.
type SequencerStates string

const (
	StateIdle    SequencerStates = "IDLE"
	StateArmed   SequencerStates = "ARMED"
	StateRunning SequencerStates = "RUNNING"
	// StateQ1Stopped is when the program has ended and the real-time part is still finishing.
	StateQ1Stopped SequencerStates = "Q1_STOPPED"
	StateStopped   SequencerStates = "STOPPED"
)

// SequencerStatus is a sequencer's answer to STATE?.
type SequencerStatus struct {
	Status    SequencerStatuses `json:"status"`
	State     SequencerStates   `json:"state"`
	ExitCode  int32             `json:"exit_code"`
	InfoFlags []string          `json:"info_flags"`
	WarnFlags []string          `json:"warn_flags"`
	ErrFlags  []string          `json:"err_flags"`
	Log       string            `json:"log"`
}

// Acquisition is one named acquisition of a sequencer, in the layout qblox-instruments returns.
type Acquisition struct {
	Index       uint32          `json:"index"`
	Acquisition AcquisitionData `json:"acquisition"`
}

type AcquisitionData struct {
	Scope Scope `json:"scope"`
	Bins  Bins  `json:"bins"`
}

// Scope holds the raw input traces.
type Scope struct {
	Path0 ScopePath `json:"path0"`
	Path1 ScopePath `json:"path1"`
}

type ScopePath struct {
	// Data holds samples between -1 and 1, averaged over AvgCnt traces.
	Data         Samples `json:"data"`
	IsOutOfRange bool    `json:"out-of-range"`
	AvgCnt       uint32  `json:"avg_cnt"`
}

// Bins has one entry per bin. A bin nothing was acquired into is NaN, with an AvgCnt of 0.
type Bins struct {
	Integration Integration `json:"integration"`
	Threshold   Samples     `json:"threshold"`
	AvgCnt      []uint32    `json:"avg_cnt"`
}

// Integration is the integrated input of each path, averaged over the bin's acquisitions.
type Integration struct {
	Path0 Samples `json:"path0"`
	Path1 Samples `json:"path1"`
}

// Samples is a list of numbers in which a missing value is NaN.
type Samples []float64

// UnmarshalJSON reads null as NaN: JSON has no way to write NaN.
func (s *Samples) UnmarshalJSON(data []byte) error {
	var values []*float64
	if err := json.Unmarshal(data, &values); err != nil {
		return err
	}
	*s = make(Samples, len(values))
	for i, value := range values {
		if value == nil {
			(*s)[i] = math.NaN()
		} else {
			(*s)[i] = *value
		}
	}
	return nil
}
