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
	"cmp"
	"context"
	"maps"

	layer "github.com/qrace-org/qrace-go/sdk/internal/generated/qrace"
)

// Relaxation is how a qubit loses its state as time passes, in seconds.
type Relaxation struct {
	// T1 is how long a qubit at 1 takes to fall to 0. It is above 0.
	T1 float64
	// T2 is how long the phase between 0 and 1 takes to fade: above 0, and at most twice T1.
	T2 float64
	// GateSeconds is how long a gate lasts.
	GateSeconds float64
}

// NoiseModel is what goes wrong with the qubits, and how often. A chance is from 0 to 1.
type NoiseModel struct {
	// BitFlip is the chance that a gate flips a qubit it is on: an X after it.
	BitFlip float64
	// PhaseFlip is the chance that a gate flips the phase of a qubit it is on: a Z after it.
	PhaseFlip float64
	// Depolarizing is the chance that a gate on one qubit is followed by an X, a Y or a Z, each as likely.
	Depolarizing float64
	// DepolarizingTwoQubit is the same chance for a gate on two qubits or more, for each of its qubits.
	DepolarizingTwoQubit float64
	// DepolarizingPair is the chance that a gate on two qubits is followed by an error on the pair, each of the 15 as
	// likely.
	DepolarizingPair float64
	// Readout0As1 is the chance that a qubit at 0 is read as 1.
	Readout0As1 float64
	// Readout1As0 is the chance that a qubit at 1 is read as 0.
	Readout1As0 float64
	// Relaxation is how a qubit loses its state as time passes: it does not if this is nil.
	Relaxation *Relaxation
	// Local has the gates and qubits with noise of their own. Of several that fit, the last counts.
	Local []LocalNoise
}

// LocalNoise is the noise of some gates or qubits, in place of that of the model it is in.
type LocalNoise struct {
	// Gate is the name of the gates it is for, such as cx: every gate if it is empty, and qubits that wait or are read.
	Gate string
	// Qubits has none for every qubit, one for that qubit, and several for the gates on exactly those.
	Qubits []int
	// Noise is what goes wrong with them. It has no Local of its own.
	Noise NoiseModel
}

// SimulationOptions says how a circuit is simulated. Each option may be left out.
type SimulationOptions struct {
	// Shots is how many times the circuit is run: 1024 if it is 0.
	Shots int
	// Seed is what the random numbers start from: the same seed gives the same counts. If it is nil, each run has one
	// of its own.
	Seed *uint64
	// MaxQubits is the most qubits a circuit may use, unless its gates are Clifford gates alone. If it is 0 they are
	// 28, whose state takes 4 GiB.
	MaxQubits int
	// Noise is how noisy the qubits are. If it is nil, gates and measurements are exact.
	Noise *NoiseModel
}

// SimulationResult is what a simulation measured.
type SimulationResult struct {
	// Shots is how many times the circuit was run.
	Shots int
	// Seed is what the random numbers started from: given again, it gives the same counts again.
	Seed   uint64
	counts map[string]int
}

// GetCounts gives how many shots measured each value of the bits. A key has a character a bit, the first bit last: a
// circuit that flips qubit 0 of two and measures both counts "01".
func (r *SimulationResult) GetCounts() map[string]int {
	return maps.Clone(r.counts)
}

// Simulate runs a circuit shot by shot, with the noise of the options if they have any, and counts what its bits
// measured. Options that are nil are none.
//
// If ctx is done first, Simulate returns its error, and what was started goes on unseen until it is done.
func Simulate(ctx context.Context, circuit *QuantumCircuit, options *SimulationOptions) (*SimulationResult, error) {
	handle, err := newSimulationOptions(options)
	if err != nil {
		return nil, err
	}
	defer handle.Close()
	return runLong(ctx, circuit, func(circuit *layer.QuantumCircuit) (*SimulationResult, error) {
		result, err := layer.Simulate(circuit, handle)
		if err != nil {
			return nil, err
		}
		defer result.Close()
		return readResult(result)
	})
}

// GetStatevector gives the state a circuit leaves that neither measures nor resets a qubit it has used. The circuit has
// 28 qubits at most. It returns early as Simulate does.
func GetStatevector(ctx context.Context, circuit *QuantumCircuit) (*Statevector, error) {
	return runLong(ctx, circuit, func(circuit *layer.QuantumCircuit) (*Statevector, error) {
		handle, err := layer.GetStatevector(circuit)
		if err != nil {
			return nil, err
		}
		return &Statevector{handle}, nil
	})
}

// GetExpectationValue gives what an observable is expected to measure of the state a circuit leaves: its mean over many
// shots. A circuit of Clifford gates alone may have up to 10,000 qubits, and any other 28. It returns early as Simulate
// does.
func GetExpectationValue(ctx context.Context, circuit *QuantumCircuit, observable *SparsePauliOp) (float64, error) {
	operator := observable.handle
	return runLong(ctx, circuit, func(circuit *layer.QuantumCircuit) (float64, error) {
		return layer.GetExpectationValue(circuit, operator)
	})
}

// EstimateExpectationValue gives what an observable is expected to measure of the state a circuit leaves on the noisy
// qubits of the options: the mean over their shots. The circuit may measure and reset as it goes. Options that are nil
// are none. It returns early as Simulate does.
func EstimateExpectationValue(
	ctx context.Context,
	circuit *QuantumCircuit,
	observable *SparsePauliOp,
	options *SimulationOptions,
) (float64, error) {
	handle, err := newSimulationOptions(options)
	if err != nil {
		return 0, err
	}
	defer handle.Close()
	operator := observable.handle
	return runLong(ctx, circuit, func(circuit *layer.QuantumCircuit) (float64, error) {
		return layer.EstimateExpectationValue(circuit, operator, handle)
	})
}

// GetGradient gives how fast the expected value of an observable grows with each parameter of a circuit: a number a
// parameter, in the order of its Parameters. Every parameter is given a value. It returns early as Simulate does.
func GetGradient(
	ctx context.Context,
	circuit *QuantumCircuit,
	values map[string]float64,
	observable *SparsePauliOp,
) ([]float64, error) {
	names, numbers := splitMap(values)
	operator := observable.handle
	return runLong(ctx, circuit, func(circuit *layer.QuantumCircuit) ([]float64, error) {
		gradient, err := layer.GetGradient(circuit, names, numbers, operator)
		if err != nil {
			return nil, err
		}
		defer gradient.Close()
		return layer.GradientGetValues(gradient)
	})
}

// newSimulationOptions copies options into the library.
func newSimulationOptions(options *SimulationOptions) (*layer.SimulationOptions, error) {
	handle, err := layer.SimulationOptionsNew()
	if err != nil || options == nil {
		return handle, err
	}
	if options.Shots != 0 {
		shots, err := convert[uint64]("Shots", options.Shots)
		if err != nil {
			return nil, err
		}
		if err := layer.SimulationOptionsSetShots(handle, shots); err != nil {
			return nil, err
		}
	}
	if options.Seed != nil {
		if err := layer.SimulationOptionsSetSeed(handle, *options.Seed); err != nil {
			return nil, err
		}
	}
	if options.MaxQubits != 0 {
		if err := layer.SimulationOptionsSetMaxQubits(handle, options.MaxQubits); err != nil {
			return nil, err
		}
	}
	if options.Noise != nil {
		noise, err := newNoiseModel(options.Noise)
		if err != nil {
			return nil, err
		}
		defer noise.Close()
		if err := layer.SimulationOptionsSetNoise(handle, noise); err != nil {
			return nil, err
		}
	}
	return handle, nil
}

// newNoiseModel copies a noise model into the library.
func newNoiseModel(noise *NoiseModel) (*layer.NoiseModel, error) {
	handle, err := layer.NoiseModelNew()
	if err != nil {
		return nil, err
	}
	// The first error of these, if any has one.
	err = cmp.Or(
		layer.NoiseModelSetBitFlip(handle, noise.BitFlip),
		layer.NoiseModelSetPhaseFlip(handle, noise.PhaseFlip),
		layer.NoiseModelSetDepolarizing(handle, noise.Depolarizing),
		layer.NoiseModelSetDepolarizingTwoQubit(handle, noise.DepolarizingTwoQubit),
		layer.NoiseModelSetDepolarizingPair(handle, noise.DepolarizingPair),
		layer.NoiseModelSetReadout0As1(handle, noise.Readout0As1),
		layer.NoiseModelSetReadout1As0(handle, noise.Readout1As0),
	)
	if err == nil && noise.Relaxation != nil {
		times := noise.Relaxation
		err = layer.NoiseModelSetRelaxation(handle, times.T1, times.T2, times.GateSeconds)
	}
	for _, local := range noise.Local {
		err = cmp.Or(err, addLocal(handle, local))
	}
	return handle, err
}

func addLocal(noise *layer.NoiseModel, local LocalNoise) error {
	own, err := newNoiseModel(&local.Noise)
	if err != nil {
		return err
	}
	defer own.Close()
	var gate *string
	if local.Gate != "" {
		gate = &local.Gate
	}
	return layer.NoiseModelAddLocal(noise, gate, local.Qubits, own)
}

func readResult(handle *layer.SimulationResult) (*SimulationResult, error) {
	counts, err := readCounts(layer.SimulationResultGetCounts(handle))
	if err != nil {
		return nil, err
	}
	shots, err := layer.SimulationResultGetShots(handle)
	if err != nil {
		return nil, err
	}
	seed, err := layer.SimulationResultGetSeed(handle)
	return &SimulationResult{Shots: int(shots), Seed: seed, counts: counts}, err
}
