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

// Entanglement is which qubits a layer of an ansatz ties together.
type Entanglement int32

const (
	// EntanglementReverseLinear is each qubit with the next, the last pair first. It does what EntanglementFull does,
	// with fewer gates.
	EntanglementReverseLinear Entanglement = 0
	// EntanglementLinear is each qubit with the next, the first pair first.
	EntanglementLinear Entanglement = 1
	// EntanglementCircular is the last qubit with the first, and then as EntanglementLinear.
	EntanglementCircular Entanglement = 2
	// EntanglementFull is each qubit with every one after it.
	EntanglementFull Entanglement = 3
)

// QFT makes the quantum Fourier transform. Its Inverse undoes it.
func QFT(numQubits int) (*QuantumCircuit, error) {
	return newCircuit(layer.Qft(numQubits))
}

// PhaseEstimation makes the circuit that finds how far unitary turns the phase of a state. The first
// numEvaluationQubits qubits are measured afterwards: the number they make, of 2 to the power of how many they are, is
// the part of a whole turn. The qubits of the unitary follow them.
func PhaseEstimation(numEvaluationQubits int, unitary *QuantumCircuit) (*QuantumCircuit, error) {
	if unitary.err != nil {
		return nil, unitary.err
	}
	return newCircuit(layer.PhaseEstimation(numEvaluationQubits, unitary.handle))
}

// GroverOracle makes what marks the values a search looks for, each written as a key of counts is, qubit 0 last.
func GroverOracle(markedStates []string) (*QuantumCircuit, error) {
	return newCircuit(layer.GroverOracle(markedStates))
}

// GroverOperator makes one step of Grover's search. The search starts from what statePreparation makes of qubits at 0,
// or from every value alike if it is nil.
func GroverOperator(oracle, statePreparation *QuantumCircuit) (*QuantumCircuit, error) {
	if oracle.err != nil {
		return nil, oracle.err
	}
	if statePreparation == nil {
		return newCircuit(layer.GroverOperator(oracle.handle, nil))
	}
	if statePreparation.err != nil {
		return nil, statePreparation.err
	}
	return newCircuit(layer.GroverOperator(oracle.handle, statePreparation.handle))
}

// OptimalNumIterations works out how many steps of a search make a marked value most likely, where numSolutions of the
// values of numQubits qubits are marked and the search starts from every value alike.
func OptimalNumIterations(numSolutions, numQubits int) (int, error) {
	solutions, err := convert[uint64]("numSolutions", numSolutions)
	if err != nil {
		return 0, err
	}
	numIterations, err := layer.OptimalNumIterations(solutions, numQubits)
	return int(numIterations), err
}

// RealAmplitudes makes an ansatz for VQE, of real amplitudes: RY on each qubit, reps times followed by a layer of CX
// and RY again. Its parameters are theta_0 and on. Qiskit has 3 reps where none are given.
func RealAmplitudes(numQubits int, entanglement Entanglement, reps int) (*QuantumCircuit, error) {
	return newCircuit(layer.RealAmplitudes(numQubits, layer.Entanglement(entanglement), reps))
}

// EfficientSU2 makes an ansatz as RealAmplitudes does, with an RZ on each qubit after each layer of RY.
func EfficientSU2(numQubits int, entanglement Entanglement, reps int) (*QuantumCircuit, error) {
	return newCircuit(layer.EfficientSu2(numQubits, layer.Entanglement(entanglement), reps))
}

// QAOAAnsatz makes the ansatz of QAOA for a cost to make the least. Its parameters are beta_0 and on, and then gamma_0
// and on, reps of each.
func QAOAAnsatz(costOperator *SparsePauliOp, reps int) (*QuantumCircuit, error) {
	return newCircuit(layer.QaoaAnsatz(costOperator.handle, reps))
}

// Adder makes the sum of two numbers: b becomes a + b. The registers are a and b, of numStateQubits each, carry and
// helper, of one each.
func Adder(numStateQubits int) (*QuantumCircuit, error) {
	return newCircuit(layer.Adder(numStateQubits))
}

// Multiplier makes the product of two numbers: product becomes a * b. The registers are a and b, of numStateQubits
// each, product, twice as long, and helper, of one.
func Multiplier(numStateQubits int) (*QuantumCircuit, error) {
	return newCircuit(layer.Multiplier(numStateQubits))
}

// PrepareState makes a given state of qubits at 0. It has an amplitude for each value of the qubits, as the Amplitudes
// of a Statevector are.
func PrepareState(amplitudes []complex128) (*QuantumCircuit, error) {
	values := make([]layer.Complex, len(amplitudes))
	for index, amplitude := range amplitudes {
		values[index] = layer.Complex{Re: real(amplitude), Im: imag(amplitude)}
	}
	return newCircuit(layer.PrepareState(values))
}
