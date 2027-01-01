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

// H is the Hadamard gate.
func (c *QuantumCircuit) H(qubit int) {
	c.Append("h", nil, []int{qubit})
}

// X is the Pauli X gate: a bit flip.
func (c *QuantumCircuit) X(qubit int) {
	c.Append("x", nil, []int{qubit})
}

// Y is the Pauli Y gate.
func (c *QuantumCircuit) Y(qubit int) {
	c.Append("y", nil, []int{qubit})
}

// Z is the Pauli Z gate: a phase flip.
func (c *QuantumCircuit) Z(qubit int) {
	c.Append("z", nil, []int{qubit})
}

// S is the square root of Z.
func (c *QuantumCircuit) S(qubit int) {
	c.Append("s", nil, []int{qubit})
}

// Sdg is the inverse of S.
func (c *QuantumCircuit) Sdg(qubit int) {
	c.Append("sdg", nil, []int{qubit})
}

// T is the square root of S.
func (c *QuantumCircuit) T(qubit int) {
	c.Append("t", nil, []int{qubit})
}

// Tdg is the inverse of T.
func (c *QuantumCircuit) Tdg(qubit int) {
	c.Append("tdg", nil, []int{qubit})
}

// SX is the square root of X.
func (c *QuantumCircuit) SX(qubit int) {
	c.Append("sx", nil, []int{qubit})
}

// ID is the gate that does nothing.
func (c *QuantumCircuit) ID(qubit int) {
	c.Append("id", nil, []int{qubit})
}

// P is a phase of theta on 1, and none on 0.
func (c *QuantumCircuit) P(theta float64, qubit int) {
	c.Append("p", []float64{theta}, []int{qubit})
}

// RX is a turn by theta about the x axis.
func (c *QuantumCircuit) RX(theta float64, qubit int) {
	c.Append("rx", []float64{theta}, []int{qubit})
}

// RY is a turn by theta about the y axis.
func (c *QuantumCircuit) RY(theta float64, qubit int) {
	c.Append("ry", []float64{theta}, []int{qubit})
}

// RZ is a turn by phi about the z axis.
func (c *QuantumCircuit) RZ(phi float64, qubit int) {
	c.Append("rz", []float64{phi}, []int{qubit})
}

// U is any gate on one qubit, by its three angles: OpenQASM's U.
func (c *QuantumCircuit) U(theta, phi, lam float64, qubit int) {
	c.Append("U", []float64{theta, phi, lam}, []int{qubit})
}

// CX is X on the target if the control is 1: the CNOT gate.
func (c *QuantumCircuit) CX(control, target int) {
	c.Append("cx", nil, []int{control, target})
}

// CY is Y on the target if the control is 1.
func (c *QuantumCircuit) CY(control, target int) {
	c.Append("cy", nil, []int{control, target})
}

// CZ is Z on the target if the control is 1.
func (c *QuantumCircuit) CZ(control, target int) {
	c.Append("cz", nil, []int{control, target})
}

// CH is the Hadamard gate on the target if the control is 1.
func (c *QuantumCircuit) CH(control, target int) {
	c.Append("ch", nil, []int{control, target})
}

// CP is P on the target if the control is 1.
func (c *QuantumCircuit) CP(theta float64, control, target int) {
	c.Append("cp", []float64{theta}, []int{control, target})
}

// CRX is RX on the target if the control is 1.
func (c *QuantumCircuit) CRX(theta float64, control, target int) {
	c.Append("crx", []float64{theta}, []int{control, target})
}

// CRY is RY on the target if the control is 1.
func (c *QuantumCircuit) CRY(theta float64, control, target int) {
	c.Append("cry", []float64{theta}, []int{control, target})
}

// CRZ is RZ on the target if the control is 1.
func (c *QuantumCircuit) CRZ(theta float64, control, target int) {
	c.Append("crz", []float64{theta}, []int{control, target})
}

// CU is Qiskit's u on the target, with a phase of gamma more, if the control is 1.
func (c *QuantumCircuit) CU(theta, phi, lam, gamma float64, control, target int) {
	c.Append("cu", []float64{theta, phi, lam, gamma}, []int{control, target})
}

// Swap has two qubits change places.
func (c *QuantumCircuit) Swap(qubit1, qubit2 int) {
	c.Append("swap", nil, []int{qubit1, qubit2})
}

// CCX is X on the target if both controls are 1: the Toffoli gate.
func (c *QuantumCircuit) CCX(control1, control2, target int) {
	c.Append("ccx", nil, []int{control1, control2, target})
}

// CSwap has two targets change places if the control is 1: the Fredkin gate.
func (c *QuantumCircuit) CSwap(control, target1, target2 int) {
	c.Append("cswap", nil, []int{control, target1, target2})
}
