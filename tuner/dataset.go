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

package tuner

// Fit is a value a node found, with its standard error if the fit gives one.
type Fit struct {
	Value float64
	Error *float64
}

// Fits are an element's fits, by name.
type Fits map[string]Fit

// Axis is what a sweep steps through.
type Axis struct {
	Values     []float64
	Attributes map[string]any
}

// Variable is what was measured over the axes it names. Its values are in C order, the last axis
// varying fastest: Shape gives each axis's length. Real holds them, or Complex for an
// acquisition of I and Q; the other is nil.
type Variable struct {
	Axes       []string
	Shape      []int
	Real       []float64
	Complex    []complex128
	Attributes map[string]any
}

// IsComplex reports whether the variable is an acquisition of I and Q.
func (v *Variable) IsComplex() bool {
	return v.Complex != nil
}

// Dataset is what a node measured: its axes and variables by name, and what it was run with.
type Dataset struct {
	Axes       map[string]Axis
	Variables  map[string]Variable
	Attributes map[string]any
}
