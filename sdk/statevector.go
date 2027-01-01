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
	"context"
	"fmt"
	"slices"
	"unsafe"

	layer "github.com/qrace-org/qrace-go/sdk/internal/generated/qrace"
)

// maxListedQubits is the most qubits a state may have to be given as a key for each value: about a million.
const maxListedQubits = 20

// Statevector is the state of some qubits, which GetStatevector gives, and StatevectorFromLabel. Several goroutines may
// use it at the same time.
//
// It takes 16 bytes for each value the qubits can have, which Go's garbage collector does not see. Close gives them
// back at once. The zero value cannot be used.
type Statevector struct {
	handle *layer.Statevector
}

// StatevectorFromLabel makes a state with a letter a qubit, qubit 0 last: 0, 1, + for an H of a 0, - for an H of a 1,
// and r and l for those with an S after the H.
func StatevectorFromLabel(label string) (*Statevector, error) {
	handle, err := layer.StatevectorFromLabel(&label)
	if err != nil {
		return nil, err
	}
	return &Statevector{handle}, nil
}

// Close frees the state, which cannot be used any more. One that is not closed is freed some time after nothing refers
// to it.
func (s *Statevector) Close() {
	s.handle.Close()
}

// NumQubits is how many qubits the state is of.
func (s *Statevector) NumQubits() (int, error) {
	return layer.StatevectorNumQubits(s.handle)
}

// Amplitudes gives the amplitude of each value of the qubits, at the index the value is as a number: bit q of the index
// is qubit q.
func (s *Statevector) Amplitudes() ([]complex128, error) {
	return readComplexes(layer.StatevectorGetAmplitudes(s.handle))
}

// Amplitude gives one amplitude: the one at index of Amplitudes.
func (s *Statevector) Amplitude(index int) (complex128, error) {
	value, err := layer.StatevectorGetAmplitude(s.handle, index)
	return complex(value.Re, value.Im), err
}

// Probabilities gives how likely each value of the qubits is to be measured, at the index its amplitude has.
func (s *Statevector) Probabilities() ([]float64, error) {
	return layer.StatevectorGetProbabilities(s.handle)
}

// ProbabilitiesDict gives how likely each value of the qubits is to be measured, by the value as a key of counts writes
// it: qubit 0 last. A value that is never measured is left out. It is for a state of 20 qubits at most.
func (s *Statevector) ProbabilitiesDict() (map[string]float64, error) {
	numQubits, err := s.NumQubits()
	if err != nil {
		return nil, err
	}
	if numQubits > maxListedQubits {
		return nil, newError(Unsupported,
			"ProbabilitiesDict is for %d qubits at most, and the state has %d: use Probabilities",
			maxListedQubits, numQubits)
	}
	probabilities, err := s.Probabilities()
	if err != nil {
		return nil, err
	}
	likely := map[string]float64{}
	for index, probability := range probabilities {
		if probability > 0 {
			likely[fmt.Sprintf("%0*b", numQubits, index)] = probability
		}
	}
	return likely, nil
}

// ExpectationValue gives what the state is expected to measure of an observable: its mean over many shots.
func (s *Statevector) ExpectationValue(observable *SparsePauliOp) (float64, error) {
	return layer.StatevectorExpectationValue(s.handle, observable.handle)
}

// Evolve gives the state that the gates of a circuit on as many qubits leave of this one, which stays as it is. It
// returns early as Simulate does.
func (s *Statevector) Evolve(ctx context.Context, circuit *QuantumCircuit) (*Statevector, error) {
	state := s.handle
	return runLong(ctx, circuit, func(circuit *layer.QuantumCircuit) (*Statevector, error) {
		handle, err := layer.StatevectorEvolve(state, circuit)
		if err != nil {
			return nil, err
		}
		return &Statevector{handle}, nil
	})
}

// SampleCounts measures every qubit of shots copies of the state, and counts what they were, as the counts of a
// simulation are. The same seed gives the same counts, and nil gives others each time. It returns early as Simulate
// does.
func (s *Statevector) SampleCounts(ctx context.Context, shots int, seed *uint64) (map[string]int, error) {
	number, err := convert[uint64]("shots", shots)
	if err != nil {
		return nil, err
	}
	state, seed := s.handle, copySeed(seed)
	return runInTurn(ctx, doNothing, func() (map[string]int, error) {
		return readCounts(layer.StatevectorSampleCounts(state, number, seed))
	})
}

// Measure measures some qubits, or every one if qubits is empty. It gives what they were, the first of them last, and
// the state after that: the state it is called on stays as it is. The same seed gives the same value, and nil gives
// another each time. It returns early as Simulate does.
func (s *Statevector) Measure(ctx context.Context, qubits []int, seed *uint64) (string, *Statevector, error) {
	state, qubits, seed := s.handle, slices.Clone(qubits), copySeed(seed)
	measured, err := runInTurn(ctx, doNothing, func() (measuredState, error) {
		return measure(state, qubits, seed)
	})
	return measured.value, measured.Statevector, err
}

// readComplexes gives the complex numbers of the library as those of Go.
func readComplexes(values []layer.Complex, err error) ([]complex128, error) {
	if err != nil {
		return nil, err
	}
	// Both are two numbers of 64 bits, and a state may fill too much of the memory to be copied once more.
	return unsafe.Slice((*complex128)(unsafe.Pointer(unsafe.SliceData(values))), len(values)), nil
}

// measuredState is what qubits were measured as, and the state after that.
type measuredState struct {
	*Statevector
	value string
}

func measure(state *layer.Statevector, qubits []int, seed *uint64) (measuredState, error) {
	measured, err := layer.StatevectorMeasure(state, qubits, seed)
	if err != nil {
		return measuredState{}, err
	}
	defer measured.Close()
	value, err := layer.MeasuredStateGetValue(measured)
	if err != nil {
		return measuredState{}, err
	}
	after, err := layer.MeasuredStateGetStatevector(measured)
	if err != nil {
		return measuredState{}, err
	}
	return measuredState{&Statevector{after}, value}, nil
}

// copySeed copies a seed that a user may change while a call they have left goes on.
func copySeed(seed *uint64) *uint64 {
	if seed == nil {
		return nil
	}
	copied := *seed
	return &copied
}

func doNothing() {}
