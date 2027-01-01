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

package qrace

import (
	layer "github.com/qrace-org/qrace-go/sdk/internal/generated/qrace"
)

// Instruction is one thing a circuit does.
type Instruction struct {
	// Name is that of a gate, or gphase, measure, reset, barrier, delay, set_bit or if_else.
	Name string
	// Params are the angles in radians, the seconds of a delay, or the 0 or 1 that a bit is set to.
	Params []float64
	// Qubits are those it is on: the controls of a gate and then its targets.
	Qubits []int
	// Clbits are the bits it writes, after those that an if_else reads.
	Clbits []int
	// Condition is what an if_else is decided by, and nil for any other instruction.
	Condition *Condition
	// IfBlock is what an if_else does if its condition holds, and ElseBlock what it does if not.
	IfBlock, ElseBlock []Instruction
}

// Condition is what an if_else asks of bits: whether the number they make is one of some.
type Condition struct {
	// Clbits are the bits, the first of them the lowest bit of the number.
	Clbits []int
	// Values are the numbers it holds for.
	Values []uint64
}

// readInstructions copies instructions out of the library, and frees what it has for them.
func readInstructions(handle *layer.Instructions) []Instruction {
	defer handle.Close()
	instructions := make([]Instruction, must(layer.InstructionsGetCount(handle)))
	for index := range instructions {
		instructions[index] = Instruction{
			Name:      *must(layer.InstructionsGetName(handle, index)),
			Params:    must(layer.InstructionsGetParams(handle, index)),
			Qubits:    must(layer.InstructionsGetQubits(handle, index)),
			Clbits:    must(layer.InstructionsGetClbits(handle, index)),
			Condition: readCondition(handle, index),
			IfBlock:   readInstructions(must(layer.InstructionsGetIfBlock(handle, index))),
			ElseBlock: readInstructions(must(layer.InstructionsGetElseBlock(handle, index))),
		}
	}
	return instructions
}

func readCondition(handle *layer.Instructions, index int) *Condition {
	clbits := must(layer.InstructionsGetConditionClbits(handle, index))
	if len(clbits) == 0 {
		return nil
	}
	return &Condition{Clbits: clbits, Values: must(layer.InstructionsGetConditionValues(handle, index))}
}
