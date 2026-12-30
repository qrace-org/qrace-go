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
	"github.com/qrace-org/qrace-go/control/internal/ffi"
	"github.com/qrace-org/qrace-go/control/qasm"
)

// OutputType is the type an output of a program is declared with, or the type of its
// elements.
type OutputType int

// The types of an output, in the order of QraceControlOutputType.
const (
	BoolOutput OutputType = iota
	IntOutput
	UintOutput
	FloatOutput
	// AngleOutput is in radians.
	AngleOutput
	BitOutput
)

// Output is what one output of a program is in each repetition. Its values are repetition by
// repetition; within one, the elements in the order of their indexes, the last index
// changing first, and bit 0 of a register first.
type Output struct {
	Type OutputType
	// Width is the width in bits an int or a uint is declared with, 0 if none.
	Width uint32
	// Shape is empty for one value; the size of a register of bits, or the dimensions of an
	// array.
	Shape []int
	// Bools are the values of a bool and of bits. It is nil for other types.
	Bools []bool
	// Ints are the values of an int and a uint. It is nil for other types.
	Ints []int64
	// Floats are the values of a float and an angle. It is nil for other types.
	Floats []float64
}

// ComputeOutputs works out the output variables of an OpenQASM 3 program from what a run of
// it measured, by name.
//
// results are those of all the clusters that ran the program, repetitions is what it was
// compiled for, and options those it was compiled with.
//
// It fails with control.InvalidInput if the results do not hold a bit that an output
// depends on for every repetition, or if a value cannot be worked out in one.
func ComputeOutputs(
	program string,
	results map[string]AcquisitionResult,
	repetitions uint32,
	options qasm.Options,
) (map[string]Output, error) {
	built, err := options.Build()
	if err != nil {
		return nil, err
	}
	computed, err := ffi.ComputeOutputs(program, built, writeResults(results), repetitions)
	if err != nil {
		return nil, err
	}
	return newOutputs(computed), nil
}

// newOutputs are outputs as the library gave them, by name.
func newOutputs(computed []ffi.Output) map[string]Output {
	outputs := make(map[string]Output, len(computed))
	for _, output := range computed {
		outputs[output.Name] = Output{
			Type:   OutputType(output.Type),
			Width:  output.Width,
			Shape:  output.Shape,
			Bools:  output.Bools,
			Ints:   output.Integers,
			Floats: output.Floats,
		}
	}
	return outputs
}
