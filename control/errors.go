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

// Package qrace-control turns OpenQASM 3 programs into instructions for radio frequency
// controllers, and runs them. It wraps the qrace-control library through its C ABI.
//
// The qblox package compiles a program for a Qblox cluster, with
// CompileProgram, and runs it. Each stage is a function of its own: Parse and
// ConvertToSchedule in the qasm package, CompileToDevice in the schedule package and Compile
// in the qblox package.
package control

// ErrorKind is the broad cause of an Error, for callers that react differently to each.
type ErrorKind int32

const (
	// Connection: the instrument could not be reached, or the connection broke.
	Connection ErrorKind = iota + 1
	// Timeout: the instrument did not answer in time.
	Timeout
	// Protocol: the instrument answered with something its protocol does not allow.
	Protocol
	// Instrument: the instrument reported an error of its own.
	Instrument
	// Unsupported: the instrument, or something asked of it, is not supported.
	Unsupported
	// InvalidInput: the caller passed a value that cannot be used.
	InvalidInput
	// Internal: a fault in qrace-control itself.
	Internal
	// Stopped: the caller stopped what was being done before it was done.
	Stopped
)

// String names the kind, as in "invalid input".
func (k ErrorKind) String() string {
	switch k {
	case Connection:
		return "connection"
	case Timeout:
		return "timeout"
	case Protocol:
		return "protocol"
	case Instrument:
		return "instrument"
	case Unsupported:
		return "unsupported"
	case InvalidInput:
		return "invalid input"
	case Internal:
		return "internal"
	case Stopped:
		return "stopped"
	default:
		return "unknown"
	}
}

// Error is what every failing call returns. Message starts with the kind, in words.
//
// Line and Column are where in the text of a program the failure is, both from 1 and the
// column in characters. They are 0 for a failure that is not at a place in a program: only
// parsing and converting one give a place.
type Error struct {
	Kind    ErrorKind
	Message string
	Line    int
	Column  int
	// Detail is what a program is refused for, in parts, or nil if the failure says none.
	Detail *Detail
}

// Detail is what a program is refused for, in parts, for a caller that words it itself. Kind
// says which refusal it is, such as "gate_arity" or "unknown_gate", and which of the fields
// say more: see the reference of the errors.
type Detail struct {
	Kind string `json:"kind"`
	// Name is the gate, value, qubit, bit, frame, waveform, function, extern, input or
	// grammar, or the register or alias; empty for an alias indexed where it is made.
	Name     string `json:"name"`
	Gate     string `json:"gate"`
	Function string `json:"function"`
	Bit      string `json:"bit"`
	File     string `json:"file"`
	Written  string `json:"written"`
	Fault    string `json:"fault"`
	Qubit    string `json:"qubit"`
	// Qubits are the names of the qubits for uncoupled_qubits and no_calibration, and a
	// number of them for measurement_size: a []string or a float64.
	Qubits         any    `json:"qubits"`
	Bits           uint64 `json:"bits"`
	TakesArguments uint64 `json:"takes_arguments"`
	TakesQubits    uint64 `json:"takes_qubits"`
	GivenArguments uint64 `json:"given_arguments"`
	GivenQubits    uint64 `json:"given_qubits"`
	// Takes and Given are the numbers of arguments of argument_count.
	Takes    []uint64 `json:"takes"`
	Given    uint64   `json:"given"`
	IsOfBits bool     `json:"is_of_bits"`
	Size     uint64   `json:"size"`
	Index    int64    `json:"index"`
	Max      uint64   `json:"max"`
	// DeviceQubits is how many qubits the device of qubit_not_on_device has; its qubit
	// is Number.
	DeviceQubits uint64 `json:"device_qubits"`
	Number       uint64 `json:"number"`
	// Frame and Hertz are those of negative_frequency.
	Frame string  `json:"frame"`
	Hertz float64 `json:"hertz"`
	// Found is how what is not_a_waveform is written; Name is it, if it is written as a name.
	Found string `json:"found"`
	// Sizes are those of the registers of register_sizes_differ; the bits of a capture_target
	// are Size.
	Sizes []uint64 `json:"sizes"`
	// IsDuration is of unknown_value, and OfCapture of undeclared_bit, index_out_of_range and
	// not_a_register.
	IsDuration bool `json:"is_duration"`
	OfCapture  bool `json:"of_capture"`
}

func (e *Error) Error() string {
	return e.Message
}

// Is reports whether target is an *Error of the same kind, so that
// errors.Is(err, &control.Error{Kind: control.Timeout}) works.
func (e *Error) Is(target error) bool {
	other, ok := target.(*Error)
	return ok && other.Kind == e.Kind
}
