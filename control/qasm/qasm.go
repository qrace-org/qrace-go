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

// Package qasm parses OpenQASM 3 programs and converts them to schedules.
package qasm

import (
	"encoding/json"
	"maps"
	"slices"

	"github.com/qrace-org/qrace-go/control/internal/ffi"
	"github.com/qrace-org/qrace-go/control/internal/input"
	"github.com/qrace-org/qrace-go/control/schedule"
)

// Options is what a program is given when it is converted.
type Options struct {
	// Inputs is the value of each input of the program, by its name.
	Inputs map[string]Input
	// Includes is the text of each file the program includes, by the name it is included
	// as. The gate libraries stdgates.inc and qelib1.inc are known without being given.
	Includes map[string]string
	// TimeStep is how long 1dt is, in seconds: the time step of the hardware the program
	// is for. At 0, a program that uses dt is control.Unsupported.
	TimeStep float64
	// LoopStrategy says how a for over a range is converted whose passes differ only in what
	// a loop of the instrument can step. It is such a schedule.LoopOperation unless this is
	// schedule.Unrolled, which writes every loop out, pass after pass.
	LoopStrategy schedule.LoopStrategy
	// Device is the device the program is for, which says how long its gates take: a
	// durationof or a stretch of them is control.Unsupported without it. Compiling a
	// program uses the device it compiles for instead.
	Device schedule.DeviceConfig
	// MaxOperations is the most operations the schedule may have, those inside loops
	// counted once. A program that needs more is control.Unsupported. At 0 there is no
	// limit.
	MaxOperations uint64
	// Repetitions is how many times the schedule a program is converted to is run. At 0 it
	// is once.
	Repetitions uint32
}

type inputKind int

const (
	noInput inputKind = iota
	boolInput
	intInput
	floatInput
)

// Input is the value of an input of a program: a bool, a whole number or a float, or an array
// of one of these. A duration is a number of seconds. Make one with Bool, Int, Float, Bools,
// Ints or Floats; the zero value holds none, and is refused.
type Input struct {
	kind     inputKind
	bools    []bool
	integers []int64
	floats   []float64
	// dimensions are those of an array, and none for a single value.
	dimensions []int
}

// Bool is an input that is a bool.
func Bool(value bool) Input { return Input{kind: boolInput, bools: []bool{value}} }

// Int is an input that is a whole number.
func Int(value int64) Input { return Input{kind: intInput, integers: []int64{value}} }

// Float is an input that is a number.
func Float(value float64) Input { return Input{kind: floatInput, floats: []float64{value}} }

// Bools is an input that is an array of bools. With no dimensions it has one, of all the
// values. With several, the values are those of the array one after the other, the last
// dimension varying fastest.
func Bools(values []bool, dimensions ...int) Input {
	return Input{kind: boolInput, bools: slices.Clone(values), dimensions: getDimensions(len(values), dimensions)}
}

// Ints is an input that is an array of whole numbers, shaped as Bools are.
func Ints(values []int64, dimensions ...int) Input {
	return Input{kind: intInput, integers: slices.Clone(values), dimensions: getDimensions(len(values), dimensions)}
}

// Floats is an input that is an array of numbers, shaped as Bools are.
func Floats(values []float64, dimensions ...int) Input {
	return Input{kind: floatInput, floats: slices.Clone(values), dimensions: getDimensions(len(values), dimensions)}
}

func getDimensions(length int, dimensions []int) []int {
	if len(dimensions) == 0 {
		return []int{length}
	}
	return slices.Clone(dimensions)
}

// Build gives the library the options, which checks them. Options that are the zero value are
// none, and nil.
//
// It fails with control.InvalidInput if an input is not a value an input takes.
func (options Options) Build() (*ffi.ConversionOptions, error) {
	hasDevice := options.Device != (schedule.DeviceConfig{})
	if options.Inputs == nil && options.Includes == nil && options.TimeStep == 0 && options.LoopStrategy == 0 &&
		options.MaxOperations == 0 && !hasDevice {
		return nil, nil
	}
	built, err := ffi.NewConversionOptions()
	if err != nil {
		return nil, err
	}
	if err := options.addInputs(built); err != nil {
		return nil, err
	}
	if err := options.addIncludes(built); err != nil {
		return nil, err
	}
	if err := options.addSettings(built); err != nil {
		return nil, err
	}
	if hasDevice {
		if err := built.SetDevice(options.Device.Document()); err != nil {
			return nil, err
		}
	}
	return built, nil
}

// addInputs gives the library the inputs, in the order of their names, so that which one is
// refused is the same each time.
func (options Options) addInputs(built *ffi.ConversionOptions) error {
	for _, name := range slices.Sorted(maps.Keys(options.Inputs)) {
		if err := addInput(built, name, options.Inputs[name]); err != nil {
			return err
		}
	}
	return nil
}

// addInput gives the library one input, as the type it holds.
func addInput(built *ffi.ConversionOptions, name string, value Input) error {
	switch value.kind {
	case boolInput:
		return built.AddBools(name, value.bools, value.dimensions)
	case intInput:
		return built.AddIntegers(name, value.integers, value.dimensions)
	case floatInput:
		return built.AddFloats(name, value.floats, value.dimensions)
	default:
		return input.Invalid("the input '%s' holds no value: make one with qasm.Bool, Int or Float", name)
	}
}

// addIncludes gives the library the files a program may include.
func (options Options) addIncludes(built *ffi.ConversionOptions) error {
	for _, name := range slices.Sorted(maps.Keys(options.Includes)) {
		if err := built.AddInclude(name, options.Includes[name]); err != nil {
			return err
		}
	}
	return nil
}

// addSettings gives the library the settings that are not at their zero value.
func (options Options) addSettings(built *ffi.ConversionOptions) error {
	if options.LoopStrategy != 0 {
		if err := built.SetLoopStrategy(uint32(options.LoopStrategy)); err != nil {
			return err
		}
	}
	if options.TimeStep != 0 {
		if err := built.SetTimeStep(options.TimeStep); err != nil {
			return err
		}
	}
	if options.MaxOperations != 0 {
		return built.SetMaxOperations(options.MaxOperations)
	}
	return nil
}

// ProgramSummary is what a program declares.
type ProgramSummary struct {
	// QubitRegisters are those of qubit and qreg, in the order they are declared in.
	QubitRegisters []RegisterSummary `json:"qubit_registers"`
	// BitRegisters are those of bit and creg, inputs and outputs among them.
	BitRegisters []RegisterSummary `json:"bit_registers"`
	// HighestHardwareQubit is the highest i of a hardware qubit $i that is named anywhere,
	// or nil if none is.
	HighestHardwareQubit *uint64              `json:"highest_hardware_qubit"`
	Calibrations         []CalibrationSummary `json:"calibrations"`
	Externs              []ExternSummary      `json:"externs"`
	// Frames are those that cals and defcals name, in the order they are first named.
	Frames []string `json:"frames"`
}

// RegisterSummary is a register a program declares. A size of 1 is that of one declared
// without a size.
type RegisterSummary struct {
	Name     string `json:"name"`
	Size     uint64 `json:"size"`
	IsGlobal bool   `json:"is_global"`
}

// CalibrationSummary is a defcal of a program.
type CalibrationSummary struct {
	Name          string   `json:"name"`
	Qubits        []string `json:"qubits"`
	ArgumentCount uint64   `json:"argument_count"`
	HasResult     bool     `json:"has_result"`
}

// ExternSummary is an extern declaration of a program.
type ExternSummary struct {
	Name          string `json:"name"`
	ArgumentCount uint64 `json:"argument_count"`
}

// Inspect reads what a program, and the files it includes, declare, without converting it.
// Of the options only Includes is used.
//
// It fails with control.InvalidInput if a text does not parse, a file was not given, or the
// size of a register is not a whole number known from constants.
func Inspect(program string, options Options) (ProgramSummary, error) {
	var summary ProgramSummary
	built, err := Options{Includes: options.Includes}.Build()
	if err != nil {
		return summary, err
	}
	text, err := ffi.QasmInspect(program, built)
	if err != nil {
		return summary, err
	}
	err = json.Unmarshal([]byte(text), &summary)
	return summary, err
}

// Parse parses an OpenQASM 3 program and returns its syntax tree as JSON text, in the shape
// of the Python package openqasm3: each node an object with its type under "node". It is text,
// not Go types, as the tree is open-ended and has dozens of types of node.
//
// It fails with control.InvalidInput, naming the line and the column, if the text is not a
// program.
func Parse(program string) (string, error) {
	return ffi.QasmParse(program)
}

// ConvertToSchedule converts an OpenQASM 3 program to a schedule of gates that is run once,
// which schedule.CompileToDevice takes.
//
// It fails with control.InvalidInput if the program does not make sense, and with
// control.Unsupported if it has what is not converted yet. Either names the line and the
// column.
func ConvertToSchedule(program string) (schedule.Schedule, error) {
	return ConvertToScheduleWith(program, Options{})
}

// ConvertToScheduleWith converts an OpenQASM 3 program as ConvertToSchedule does, with the
// values of its inputs and the files it includes.
//
// It fails with control.InvalidInput too if an input of the program is given no value, a
// value is given for an input it does not have, or it includes a file that is not given.
func ConvertToScheduleWith(program string, options Options) (schedule.Schedule, error) {
	given, err := options.Build()
	if err != nil {
		return schedule.Schedule{}, err
	}
	converted, err := ffi.ConvertToSchedule(program, given)
	if err != nil {
		return schedule.Schedule{}, err
	}
	if options.Repetitions == 0 {
		return schedule.FromDocument(converted), nil
	}
	return schedule.FromDocument(converted).WithRepetitions(options.Repetitions)
}
