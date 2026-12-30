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
	"unsafe"

	"github.com/qrace-org/qrace-go/control/internal/input"
)

// ValuesKind is which of a Result's slices hold its values.
type ValuesKind int

const (
	ValuesIQ           ValuesKind = C.QRACE_CONTROL_VALUES_IQ
	ValuesThresholded  ValuesKind = C.QRACE_CONTROL_VALUES_THRESHOLDED
	ValuesCounts       ValuesKind = C.QRACE_CONTROL_VALUES_COUNTS
	ValuesDistribution ValuesKind = C.QRACE_CONTROL_VALUES_DISTRIBUTION
	ValuesTimes        ValuesKind = C.QRACE_CONTROL_VALUES_TIMES
	ValuesTimeTraces   ValuesKind = C.QRACE_CONTROL_VALUES_TIME_TRACES
)

// protocols and binModes are the names of the library's enums, as JSON writes them.
var (
	protocols = map[C.QraceControlAcquisitionProtocol]string{
		C.QRACE_CONTROL_SSB_INTEGRATION_COMPLEX:                  "SSBIntegrationComplex",
		C.QRACE_CONTROL_NUMERICAL_SEPARATED_WEIGHTED_INTEGRATION: "NumericalSeparatedWeightedIntegration",
		C.QRACE_CONTROL_THRESHOLDED_IQ_INTEGRATION:               "ThresholdedIQIntegration",
		C.QRACE_CONTROL_TRACE:                                    "Trace",
		C.QRACE_CONTROL_TRIGGER_COUNT:                            "TriggerCount",
		C.QRACE_CONTROL_THRESHOLDED_TRIGGER_COUNT:                "ThresholdedTriggerCount",
		C.QRACE_CONTROL_TIMETAG:                                  "Timetag",
		C.QRACE_CONTROL_TIMETAG_TRACE:                            "TimetagTrace",
	}
	binModes = map[C.QraceControlBinMode]string{
		C.QRACE_CONTROL_BIN_MODE_AVERAGE:      "average",
		C.QRACE_CONTROL_BIN_MODE_APPEND:       "append",
		C.QRACE_CONTROL_BIN_MODE_DISTRIBUTION: "distribution",
	}
)

// Result is what one acquisition label measured, copied out of the library. Kind says which of
// the slices hold the values; the others are nil, and those it names are never nil.
type Result struct {
	Label       string
	Protocol    string
	BinMode     string
	Repetitions uint32
	Kind        ValuesKind
	// IQ holds points in the IQ plane.
	IQ []complex128
	// Values holds the numbers of the other kinds, those of time traces one after the other.
	Values []float64
	// Counts and Occurrences are a distribution.
	Counts, Occurrences []uint32
	// TraceEnds is where each time trace ends in Values.
	TraceEnds []int
}

// GetResults is what a run of instructions measured, read as arrays.
func (c *QbloxCluster) GetResults(instructions Document[ClusterInstructions]) ([]Result, error) {
	var cResults *C.QraceControlResults
	err := c.runInstructions(instructions, func(cluster *C.QraceControlQbloxCluster, i *C.QraceControlClusterInstructions) C.QraceControlStatus {
		return C.qrace_control_qblox_get_results(cluster, i, &cResults)
	})
	if err != nil {
		return nil, err
	}
	defer C.qrace_control_results_free(cResults)
	return getResults(cResults)
}

// getResults copies the library's results into Go.
func getResults(cResults *C.QraceControlResults) ([]Result, error) {
	var count C.size_t
	if err := call(func() C.QraceControlStatus { return C.qrace_control_results_get_count(cResults, &count) }); err != nil {
		return nil, err
	}
	results := make([]Result, count)
	for index := range results {
		var result C.QraceControlAcquisitionResult
		if err := call(func() C.QraceControlStatus { return C.qrace_control_results_get(cResults, C.size_t(index), &result) }); err != nil {
			return nil, err
		}
		results[index] = getResult(&result)
	}
	return results, nil
}

func getResult(result *C.QraceControlAcquisitionResult) Result {
	copied := Result{
		Label:       C.GoString(result.label),
		Protocol:    protocols[C.QraceControlAcquisitionProtocol(result.protocol)],
		BinMode:     binModes[C.QraceControlBinMode(result.bin_mode)],
		Repetitions: uint32(result.repetitions),
		Kind:        ValuesKind(result.kind),
	}
	length := int(result.length)
	switch copied.Kind {
	case ValuesIQ:
		copied.IQ = getPoints(result.values, result.imaginary, length)
	case ValuesDistribution:
		copied.Counts = slices.Clone(getSlice[uint32](result.counts, int(result.distribution_length)))
		copied.Occurrences = slices.Clone(getSlice[uint32](result.occurrences, int(result.distribution_length)))
	default:
		copied.Values = slices.Clone(getSlice[float64](result.values, length))
	}
	if copied.Kind == ValuesTimeTraces {
		copied.TraceEnds = getTraceEnds(result.trace_ends, result.trace_count)
	}
	return copied
}

// getPoints joins the two parts of points in the IQ plane, which the library keeps apart.
func getPoints(realParts, imaginaryParts *C.double, length int) []complex128 {
	i, q := getSlice[float64](realParts, length), getSlice[float64](imaginaryParts, length)
	points := make([]complex128, length)
	for index := range points {
		points[index] = complex(i[index], q[index])
	}
	return points
}

// getTraceEnds copies where the trace of each window ends among the values.
func getTraceEnds(start *C.size_t, count C.size_t) []int {
	ends := getSlice[C.size_t](start, int(count))
	copied := make([]int, len(ends))
	for index, end := range ends {
		copied[index] = int(end)
	}
	return copied
}

// QbloxJoinBits joins the bits of a register of results, laid out in C memory.
func QbloxJoinBits(results []Result, register string) ([]uint64, error) {
	var memory arena
	defer memory.free()
	cRegister, err := memory.text("register", register)
	if err != nil {
		return nil, err
	}
	written, err := newResults(&memory, results)
	if err != nil {
		return nil, err
	}
	var numbers *C.QraceControlNumbers
	err = call(func() C.QraceControlStatus {
		return C.qrace_control_qblox_join_bits(unsafe.SliceData(written), C.size_t(len(written)), cRegister, &numbers)
	})
	if err != nil {
		return nil, err
	}
	defer C.qrace_control_numbers_free(numbers)
	var values *C.uint64_t
	var length C.size_t
	if err := call(func() C.QraceControlStatus { return C.qrace_control_numbers_get(numbers, &values, &length) }); err != nil {
		return nil, err
	}
	return getCopy[uint64](values, length), nil
}

// newResults lays results out in C memory, as the library takes them.
func newResults(memory *arena, results []Result) ([]C.QraceControlAcquisitionResult, error) {
	written := newArray[C.QraceControlAcquisitionResult](memory, len(results))
	for index, result := range results {
		var err error
		if written[index], err = newResult(memory, result); err != nil {
			return nil, err
		}
	}
	return written, nil
}

// newResult writes a result as the library takes it.
func newResult(memory *arena, result Result) (C.QraceControlAcquisitionResult, error) {
	var written C.QraceControlAcquisitionResult
	label, err := memory.text("label", result.Label)
	if err != nil {
		return written, err
	}
	protocol, ok := findName(protocols, result.Protocol)
	if !ok {
		return written, input.Invalid("the result '%s' has no protocol '%s'", result.Label, result.Protocol)
	}
	binMode, ok := findName(binModes, result.BinMode)
	if !ok {
		return written, input.Invalid("the result '%s' has no bin mode '%s'", result.Label, result.BinMode)
	}
	// cgo names the types of the enums' fields after the C enums.
	written.label = label
	written.protocol = uint32(protocol)
	written.bin_mode = uint32(binMode)
	written.repetitions = C.uint32_t(result.Repetitions)
	written.kind = uint32(result.Kind)
	switch result.Kind {
	case ValuesIQ:
		written.values, written.imaginary = newPoints(memory, result.IQ)
		written.length = C.size_t(len(result.IQ))
	case ValuesDistribution:
		if len(result.Counts) != len(result.Occurrences) {
			return written, input.Invalid("the result '%s' has %d counts and %d occurrences; one of each",
				result.Label, len(result.Counts), len(result.Occurrences))
		}
		written.counts = newCopy[C.uint32_t](memory, result.Counts)
		written.occurrences = newCopy[C.uint32_t](memory, result.Occurrences)
		written.distribution_length = C.size_t(len(result.Counts))
	default:
		written.values = newCopy[C.double](memory, result.Values)
		written.length = C.size_t(len(result.Values))
	}
	if result.Kind == ValuesTimeTraces {
		written.trace_ends = newTraceEnds(memory, result.TraceEnds)
		written.trace_count = C.size_t(len(result.TraceEnds))
	}
	return written, nil
}

// newPoints splits points in the IQ plane into the two arrays the library takes.
func newPoints(memory *arena, points []complex128) (*C.double, *C.double) {
	i, q := make([]float64, len(points)), make([]float64, len(points))
	for index, point := range points {
		i[index], q[index] = real(point), imag(point)
	}
	return newCopy[C.double](memory, i), newCopy[C.double](memory, q)
}

// newTraceEnds copies where the trace of each window ends to C memory.
func newTraceEnds(memory *arena, traceEnds []int) *C.size_t {
	ends := make([]C.size_t, len(traceEnds))
	for index, end := range traceEnds {
		ends[index] = C.size_t(end)
	}
	return newCopy[C.size_t](memory, ends)
}

// findName is the value of an enum that has a name.
func findName[V comparable](names map[V]string, name string) (V, bool) {
	for value, known := range names {
		if known == name {
			return value, true
		}
	}
	var none V
	return none, false
}
