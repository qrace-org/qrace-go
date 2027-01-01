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
	"maps"
	"slices"

	layer "github.com/qrace-org/qrace-go/sdk/internal/generated/qrace"
)

// Register is some qubits, or some bits, under one name.
type Register struct {
	Name string
	Size int
}

// QuantumCircuit is a quantum circuit, built with Qiskit's methods. It is an OpenQASM 3 program underneath.
//
// A qubit is a number, from 0 in the order the qubits were added, and so is a bit. Angles are in radians.
//
// The methods that add to a circuit return no error. Once one has failed, the others add nothing, and Err gives why. So
// does everything that takes the circuit and returns an error, such as Draw and Simulate: a circuit that lacks a gate
// is never used.
//
// Several goroutines may use a circuit at the same time while none adds to it.
//
// The zero value cannot be used: a circuit is made by NewQuantumCircuit, or by a function that returns one.
type QuantumCircuit struct {
	handle *layer.QuantumCircuit
	err    error
}

// NewQuantumCircuit makes a circuit of qubits in a register q and bits in a register c.
func NewQuantumCircuit(numQubits, numClbits int) (*QuantumCircuit, error) {
	return newCircuit(layer.QuantumCircuitNew(numQubits, numClbits))
}

// QuantumCircuitFromQASM reads an OpenQASM 3 program, or an OpenQASM 2 one. All of it is kept.
func QuantumCircuitFromQASM(qasm string) (*QuantumCircuit, error) {
	return newCircuit(layer.QuantumCircuitFromQasm(&qasm))
}

// QuantumCircuitFromQASMFile reads the program in a file, with the files it includes, which are read from beside it.
func QuantumCircuitFromQASMFile(path string) (*QuantumCircuit, error) {
	return newCircuit(layer.QuantumCircuitFromQasmFile(&path))
}

// Err is the first failure of a method that adds to the circuit, or nil if none failed.
func (c *QuantumCircuit) Err() error {
	return c.err
}

// NumQubits is how many qubits the circuit has.
func (c *QuantumCircuit) NumQubits() int {
	return must(layer.QuantumCircuitNumQubits(c.handle))
}

// NumClbits is how many bits the circuit has.
func (c *QuantumCircuit) NumClbits() int {
	return must(layer.QuantumCircuitNumClbits(c.handle))
}

// QRegs lists the registers of qubits, in the order of their qubits.
func (c *QuantumCircuit) QRegs() []Register {
	registers := make([]Register, must(layer.QuantumCircuitGetQregCount(c.handle)))
	for index := range registers {
		register := must(layer.QuantumCircuitGetQreg(c.handle, index))
		registers[index] = Register{Name: *register.Name, Size: register.Size}
	}
	return registers
}

// CRegs lists the registers of bits, in the order of their bits.
func (c *QuantumCircuit) CRegs() []Register {
	registers := make([]Register, must(layer.QuantumCircuitGetCregCount(c.handle)))
	for index := range registers {
		register := must(layer.QuantumCircuitGetCreg(c.handle, index))
		registers[index] = Register{Name: *register.Name, Size: register.Size}
	}
	return registers
}

// Parameters lists the names of the parameters that have no value yet: the inputs of the program.
func (c *QuantumCircuit) Parameters() []string {
	names := make([]string, must(layer.QuantumCircuitGetParameterCount(c.handle)))
	for index := range names {
		names[index] = *must(layer.QuantumCircuitGetParameter(c.handle, index))
	}
	return names
}

// AddQuantumRegister adds qubits under a name, numbered after the ones there are.
func (c *QuantumCircuit) AddQuantumRegister(size int, name string) {
	c.add(func() error { return layer.QuantumCircuitAddQuantumRegister(c.handle, size, &name) })
}

// AddClassicalRegister adds bits under a name, numbered after the ones there are.
func (c *QuantumCircuit) AddClassicalRegister(size int, name string) {
	c.add(func() error { return layer.QuantumCircuitAddClassicalRegister(c.handle, size, &name) })
}

// Append applies a gate by its name: any that has a method, another of stdgates.inc, or one the program defines.
// Its angles are nil if it has none.
func (c *QuantumCircuit) Append(name string, angles []float64, qubits []int) {
	c.add(func() error { return layer.QuantumCircuitAppend(c.handle, &name, angles, qubits) })
}

// AppendExpressions applies a gate by its name, with angles written as OpenQASM 3 writes them: "theta", or
// "2 * theta + pi / 2". A name in them that the program does not have is a new parameter of the circuit.
func (c *QuantumCircuit) AppendExpressions(name string, angles []string, qubits []int) {
	c.add(func() error { return layer.QuantumCircuitAppendExpressions(c.handle, &name, angles, qubits) })
}

// Measure measures each qubit of a list into the bit at its place in the other.
func (c *QuantumCircuit) Measure(qubits, clbits []int) {
	c.add(func() error {
		if len(qubits) != len(clbits) {
			return newError(InvalidInput, "%d qubits cannot be measured into %d bits", len(qubits), len(clbits))
		}
		for index, qubit := range qubits {
			if err := layer.QuantumCircuitMeasure(c.handle, qubit, clbits[index]); err != nil {
				return err
			}
		}
		return nil
	})
}

// MeasureAll measures every qubit into a new register of bits, meas, after a barrier.
func (c *QuantumCircuit) MeasureAll() {
	c.add(func() error { return layer.QuantumCircuitMeasureAll(c.handle) })
}

// Reset puts a qubit back to 0.
func (c *QuantumCircuit) Reset(qubit int) {
	c.add(func() error { return layer.QuantumCircuitReset(c.handle, qubit) })
}

// Barrier puts a barrier on these qubits, or on all of them if none is given.
func (c *QuantumCircuit) Barrier(qubits ...int) {
	c.add(func() error { return layer.QuantumCircuitBarrier(c.handle, qubits) })
}

// Delay makes each qubit of a list wait, or all of them if it is empty. A unit is "ns", "us", "ms" or "s".
func (c *QuantumCircuit) Delay(duration float64, qubits []int, unit string) {
	c.add(func() error { return layer.QuantumCircuitDelay(c.handle, duration, qubits, &unit) })
}

// Copy makes a circuit that is the same, and changes apart from this one.
func (c *QuantumCircuit) Copy() *QuantumCircuit {
	return &QuantumCircuit{handle: must(layer.QuantumCircuitCopy(c.handle)), err: c.err}
}

// AssignParameters makes a circuit with these parameters given values. The others stay parameters.
func (c *QuantumCircuit) AssignParameters(values map[string]float64) (*QuantumCircuit, error) {
	if c.err != nil {
		return nil, c.err
	}
	names, numbers := splitMap(values)
	return newCircuit(layer.QuantumCircuitAssignParameters(c.handle, names, numbers))
}

// Compose makes a circuit of this one with another after it. Qubit n of the other is the n-th of qubits, and its bit n
// the n-th of clbits. If a list is nil, they are the first of this circuit's.
func (c *QuantumCircuit) Compose(other *QuantumCircuit, qubits, clbits []int) (*QuantumCircuit, error) {
	if c.err != nil {
		return nil, c.err
	}
	if other.err != nil {
		return nil, other.err
	}
	return newCircuit(layer.QuantumCircuitCompose(c.handle, other.handle, qubits, clbits))
}

// Inverse makes the circuit that undoes this one: the inverse of each gate, the last first.
func (c *QuantumCircuit) Inverse() (*QuantumCircuit, error) {
	if c.err != nil {
		return nil, c.err
	}
	return newCircuit(layer.QuantumCircuitInverse(c.handle))
}

// Control makes the circuit that does what this one does where numCtrlQubits more qubits are all 1. They are its first
// qubits, in a register control.
func (c *QuantumCircuit) Control(numCtrlQubits int) (*QuantumCircuit, error) {
	if c.err != nil {
		return nil, c.err
	}
	return newCircuit(layer.QuantumCircuitControl(c.handle, numCtrlQubits))
}

// Power makes the circuit that does this one exponent times, or its inverse if that is below 0.
func (c *QuantumCircuit) Power(exponent int) (*QuantumCircuit, error) {
	if c.err != nil {
		return nil, c.err
	}
	times, err := convert[int32]("exponent", exponent)
	if err != nil {
		return nil, err
	}
	return newCircuit(layer.QuantumCircuitPower(c.handle, times))
}

// Depth counts the steps the circuit takes if operations on different qubits are done at once.
func (c *QuantumCircuit) Depth() (int, error) {
	if c.err != nil {
		return 0, c.err
	}
	return layer.QuantumCircuitDepth(c.handle)
}

// Size counts the gates, measurements, resets and delays of the circuit.
func (c *QuantumCircuit) Size() (int, error) {
	if c.err != nil {
		return 0, c.err
	}
	return layer.QuantumCircuitSize(c.handle)
}

// CountOps counts each operation of the circuit, by name.
func (c *QuantumCircuit) CountOps() (map[string]int, error) {
	if c.err != nil {
		return nil, c.err
	}
	return readCounts(layer.QuantumCircuitCountOps(c.handle))
}

// Instructions lists what the circuit does: its loops are run, and its definitions opened down to the gates.
func (c *QuantumCircuit) Instructions() ([]Instruction, error) {
	if c.err != nil {
		return nil, c.err
	}
	handle, err := layer.QuantumCircuitGetInstructions(c.handle)
	if err != nil {
		return nil, err
	}
	return readInstructions(handle), nil
}

// ToQASM writes the circuit as the text of an OpenQASM 3 program.
func (c *QuantumCircuit) ToQASM() (string, error) {
	if c.err != nil {
		return "", c.err
	}
	return layer.QuantumCircuitToQasm(c.handle)
}

// newCircuit is the circuit of a handle that the library gave, or the error it gave instead.
func newCircuit(handle *layer.QuantumCircuit, err error) (*QuantumCircuit, error) {
	if err != nil {
		return nil, err
	}
	return &QuantumCircuit{handle: handle}, nil
}

// add makes an addition to the circuit, unless one has failed.
func (c *QuantumCircuit) add(addition func() error) {
	if c.err == nil {
		c.err = addition()
	}
}

// splitMap gives the keys of a map, and the value of each at its place in another list.
func splitMap[Value any](values map[string]Value) ([]string, []Value) {
	keys := slices.Sorted(maps.Keys(values))
	list := make([]Value, len(keys))
	for index, key := range keys {
		list[index] = values[key]
	}
	return keys, list
}
