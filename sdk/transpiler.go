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

	layer "github.com/qrace-org/qrace-go/sdk/internal/generated/qrace"
)

// Target is a device, as a circuit is fitted to it: its qubits, its gates and which qubits are coupled. Several
// goroutines may use it at the same time. The zero value cannot be used: NewTarget makes one, and
// TargetFromDeviceConfig.
type Target struct {
	handle *layer.Target
}

// NewTarget makes a device of qubits counted from 0. The couplingMap is the pairs of qubits a gate can be on, either
// way round, and basisGates are named as in stdgates.inc.
func NewTarget(numQubits int, couplingMap [][2]int, basisGates []string) (*Target, error) {
	couplings := make([]layer.Coupling, len(couplingMap))
	for index, pair := range couplingMap {
		couplings[index] = layer.Coupling{Qubit1: pair[0], Qubit2: pair[1]}
	}
	return newTarget(layer.TargetNew(numQubits, couplings, basisGates))
}

// TargetFromDeviceConfig makes the device that a device configuration of qrace-control describes, from the text of its JSON
// or YAML file. Qubits and couplings that are not calibrated are left out.
func TargetFromDeviceConfig(text string) (*Target, error) {
	return newTarget(layer.TargetFromDeviceConfig(&text))
}

// Qubits lists the numbers of the qubits. One may be missing, as that of a qubit out of use.
func (t *Target) Qubits() []int {
	return must(layer.TargetGetQubits(t.handle))
}

// CouplingMap lists the pairs of qubits a gate can be on, either way round.
func (t *Target) CouplingMap() [][2]int {
	pairs := make([][2]int, must(layer.TargetGetCouplingCount(t.handle)))
	for index := range pairs {
		coupling := must(layer.TargetGetCoupling(t.handle, index))
		pairs[index] = [2]int{coupling.Qubit1, coupling.Qubit2}
	}
	return pairs
}

// TranspileOptions says how a circuit is fitted to a target. Each option may be left out.
type TranspileOptions struct {
	// OptimizationLevel is how much is done to make the circuit short, from 0 to 3: 2 if it is nil.
	OptimizationLevel *int
	// InitialLayout is the qubit of the target that each qubit of the circuit starts on: chosen if it is nil.
	InitialLayout []int
	// ShouldResetQubits is whether the circuit starts by resetting the qubits it uses, which a device starts a shot
	// with as the last one left them. It does if this is nil.
	ShouldResetQubits *bool
}

// FittedCircuit is a circuit fitted to a target, and where its qubits are.
type FittedCircuit struct {
	// Circuit is on the qubits of the target, which it names as hardware qubits: $3.
	Circuit *QuantumCircuit
	// InitialLayout is the qubit of the target that each qubit of the circuit starts on.
	InitialLayout []int
	// FinalLayout is the one it is on at the end, which differs where qubits were swapped to meet.
	FinalLayout []int
}

// Transpile fits a circuit to a device: it gives one that does the same with the gates of the target only, on qubits it
// couples. Options that are nil are none. It returns early as Simulate does.
func Transpile(
	ctx context.Context,
	circuit *QuantumCircuit,
	target *Target,
	options *TranspileOptions,
) (*FittedCircuit, error) {
	handle, err := newTranspileOptions(options)
	if err != nil {
		return nil, err
	}
	defer handle.Close()
	device := target.handle
	return runLong(ctx, circuit, func(circuit *layer.QuantumCircuit) (*FittedCircuit, error) {
		fitted, err := layer.Transpile(circuit, device, handle)
		if err != nil {
			return nil, err
		}
		defer fitted.Close()
		return readFitted(fitted)
	})
}

func newTarget(handle *layer.Target, err error) (*Target, error) {
	if err != nil {
		return nil, err
	}
	return &Target{handle}, nil
}

// newTranspileOptions copies options into the library.
func newTranspileOptions(options *TranspileOptions) (*layer.TranspileOptions, error) {
	handle, err := layer.TranspileOptionsNew()
	if err != nil || options == nil {
		return handle, err
	}
	if options.OptimizationLevel != nil {
		level, err := convert[uint8]("OptimizationLevel", *options.OptimizationLevel)
		if err != nil {
			return nil, err
		}
		if err := layer.TranspileOptionsSetOptimizationLevel(handle, level); err != nil {
			return nil, err
		}
	}
	if options.InitialLayout != nil {
		if err := layer.TranspileOptionsSetInitialLayout(handle, options.InitialLayout); err != nil {
			return nil, err
		}
	}
	if options.ShouldResetQubits != nil {
		if err := layer.TranspileOptionsSetShouldResetQubits(handle, *options.ShouldResetQubits); err != nil {
			return nil, err
		}
	}
	return handle, nil
}

func readFitted(handle *layer.FittedCircuit) (*FittedCircuit, error) {
	circuit, err := newCircuit(layer.FittedCircuitGetCircuit(handle))
	if err != nil {
		return nil, err
	}
	initialLayout, err := layer.FittedCircuitGetInitialLayout(handle)
	if err != nil {
		return nil, err
	}
	finalLayout, err := layer.FittedCircuitGetFinalLayout(handle)
	return &FittedCircuit{Circuit: circuit, InitialLayout: initialLayout, FinalLayout: finalLayout}, err
}
