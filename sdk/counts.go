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
//

package qrace

import (
	layer "github.com/qrace-org/qrace-go/sdk/internal/generated/qrace"
)

// GetCountsOfShots counts what a circuit was measured as on hardware. For each bit, by its name, measured has a 0 or a
// 1 for every measurement into it, shot by shot. The keys are those of a simulation of the circuit.
func GetCountsOfShots(circuit *QuantumCircuit, measured map[string][]float64) (map[string]int, error) {
	if circuit.err != nil {
		return nil, circuit.err
	}
	bits, err := layer.MeasuredBitsNew()
	if err != nil {
		return nil, err
	}
	defer bits.Close()
	names, values := splitMap(measured)
	for index := range names {
		if err := layer.MeasuredBitsSet(bits, &names[index], values[index]); err != nil {
			return nil, err
		}
	}
	return readCounts(layer.GetCountsOfShots(circuit.handle, bits))
}

// GetExpectationValueOfCounts gives the mean of an observable over the shots that were counted. The observable is of I
// and Z only: a count says nothing of an X or a Y.
func GetExpectationValueOfCounts(counts map[string]int, observable *SparsePauliOp) (float64, error) {
	handle, err := newCounts(counts)
	if err != nil {
		return 0, err
	}
	defer handle.Close()
	return layer.GetExpectationValueOfCounts(handle, observable.handle)
}

// readCounts copies counts out of the library, and frees them there.
func readCounts(handle *layer.Counts, err error) (map[string]int, error) {
	if err != nil {
		return nil, err
	}
	defer handle.Close()
	length, err := layer.CountsGetCount(handle)
	if err != nil {
		return nil, err
	}
	counts := make(map[string]int, length)
	for index := range length {
		entry, err := layer.CountsGet(handle, index)
		if err != nil {
			return nil, err
		}
		counts[*entry.Key] = int(entry.Count)
	}
	return counts, nil
}

// newCounts copies counts into the library.
func newCounts(counts map[string]int) (*layer.Counts, error) {
	keys, numbers := splitMap(counts)
	values := make([]uint64, len(numbers))
	for index, number := range numbers {
		value, err := convert[uint64](keys[index], number)
		if err != nil {
			return nil, err
		}
		values[index] = value
	}
	return layer.CountsFromList(keys, values)
}
