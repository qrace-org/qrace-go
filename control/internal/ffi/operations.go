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

package ffi

/*
#include <stdlib.h>
#include "qrace_control.h"
*/
import "C"

import (
	"runtime"
	"slices"
	"sync"
	"unsafe"

	"github.com/qrace-org/qrace-go/control/internal/input"
)

// Operation is an operation of a schedule the library has checked. Copies share the library's
// handle, which is freed once no copy is left. Its zero value holds none.
type Operation struct{ handle *operationHandle }

type operationHandle struct{ pointer *C.QraceControlOperation }

// args lays the arguments of a call out in C memory, and keeps the first fault of one, which is
// returned in place of the call's.
type args struct {
	memory arena
	err    error
}

// text is text for C.
func (a *args) text(name, text string) *C.char {
	if a.err != nil {
		return nil
	}
	copied, err := a.memory.text(name, text)
	a.err = err
	return copied
}

// texts is an array of text for C, and its length.
func (a *args) texts(name string, texts []string) (**C.char, C.size_t) {
	array := newArray[*C.char](&a.memory, len(texts))
	for index, text := range texts {
		array[index] = a.text(name, text)
	}
	return unsafe.SliceData(array), C.size_t(len(texts))
}

// number is a pointer to a number for C, or null for none.
func (a *args) number(value *float64) *C.double {
	if value == nil {
		return nil
	}
	return newCopy[C.double](&a.memory, []float64{*value})
}

// numbers is an array of numbers for C; null for none.
func (a *args) numbers(values []float64) *C.double {
	return newCopy[C.double](&a.memory, values)
}

// flag is a pointer to a bool for C, or null for none.
func (a *args) flag(value *bool) *C.bool {
	if value == nil {
		return nil
	}
	return newCopy[C.bool](&a.memory, []C.bool{C.bool(*value)})
}

// toComplex is a complex number for C.
func toComplex(value complex128) C.QraceControlComplex {
	return C.QraceControlComplex{re: C.double(real(value)), im: C.double(imag(value))}
}

// complexes is an array of complex numbers for C; null for none.
func (a *args) complexes(values []complex128) *C.QraceControlComplex {
	array := newArray[C.QraceControlComplex](&a.memory, len(values))
	for index, value := range values {
		array[index] = toComplex(value)
	}
	return unsafe.SliceData(array)
}

// complexPointer is a pointer to a complex number for C, or null for none.
func (a *args) complexPointer(value *complex128) *C.QraceControlComplex {
	if value == nil {
		return nil
	}
	return a.complexes([]complex128{*value})
}

// OverrideKind is which value of an Override is set, as the library numbers them.
type OverrideKind uint32

const (
	OverrideNumber OverrideKind = C.QRACE_CONTROL_OVERRIDE_NUMBER
	OverrideText   OverrideKind = C.QRACE_CONTROL_OVERRIDE_TEXT
	OverrideFlag   OverrideKind = C.QRACE_CONTROL_OVERRIDE_FLAG
)

// Override replaces a value of the device configuration for one gate.
type Override struct {
	Name   string
	Kind   OverrideKind
	Number float64
	Text   string
	Flag   bool
}

// overrides is an array of overrides for C, and its length.
func (a *args) overrides(overrides []Override) (*C.QraceControlDeviceOverride, C.size_t) {
	array := newArray[C.QraceControlDeviceOverride](&a.memory, len(overrides))
	for index, given := range overrides {
		array[index] = C.QraceControlDeviceOverride{
			name: a.text("override", given.Name), kind: C.uint32_t(given.Kind),
			number: C.double(given.Number), flag: C.bool(given.Flag),
		}
		if given.Kind == OverrideText {
			array[index].text = a.text("override", given.Text)
		}
	}
	return unsafe.SliceData(array), C.size_t(len(overrides))
}

// makeOperation has the library make and check an operation of what create lays out and passes
// to it. The call is made only if everything could be laid out.
func makeOperation(create func(a *args, operation **C.QraceControlOperation) C.QraceControlStatus) (Operation, error) {
	var a args
	defer a.memory.free()
	var pointer *C.QraceControlOperation
	err := call(func() C.QraceControlStatus { return create(&a, &pointer) })
	if a.err != nil {
		C.qrace_control_operation_free(pointer)
		return Operation{}, a.err
	}
	if err != nil {
		return Operation{}, err
	}
	return newOperation(pointer), nil
}

func newOperation(pointer *C.QraceControlOperation) Operation {
	h := &operationHandle{pointer}
	runtime.AddCleanup(h, func(pointer *C.QraceControlOperation) { C.qrace_control_operation_free(pointer) }, pointer)
	return Operation{h}
}

// get is the handle, or an error for the zero value. The caller keeps the handle alive until
// the library is done with its pointer.
func (o Operation) get() (*operationHandle, error) {
	if o.handle == nil {
		return nil, input.Invalid("the zero schedule.Operation holds none: make one with schedule.NewOperation")
	}
	return o.handle, nil
}

// Check fails for the zero value, which holds none.
func (o Operation) Check() error {
	_, err := o.get()
	return err
}

// ScheduleOperation makes a schedule an operation of another.
func ScheduleOperation(schedule Document[Schedule]) (Operation, error) {
	h, err := schedule.get()
	if err != nil {
		return Operation{}, err
	}
	defer runtime.KeepAlive(h)
	return makeOperation(func(_ *args, operation **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_schedule((*C.QraceControlSchedule)(h.pointer), operation)
	})
}

// ScheduleBuilder is a schedule being built. It is safe for use by several goroutines; calls
// run one at a time.
type ScheduleBuilder struct {
	mutex   sync.Mutex
	pointer *C.QraceControlScheduleBuilder
}

// NewScheduleBuilder starts a schedule.
func NewScheduleBuilder(name string, repetitions uint32) (*ScheduleBuilder, error) {
	var a args
	defer a.memory.free()
	builder := &ScheduleBuilder{}
	err := call(func() C.QraceControlStatus {
		return C.qrace_control_schedule_builder_new(a.text("name", name), C.uint32_t(repetitions), &builder.pointer)
	})
	if a.err != nil {
		C.qrace_control_schedule_builder_free(builder.pointer)
		return nil, a.err
	}
	if err != nil {
		return nil, err
	}
	runtime.AddCleanup(builder, func(pointer *C.QraceControlScheduleBuilder) {
		C.qrace_control_schedule_builder_free(pointer)
	}, builder.pointer)
	return builder, nil
}

// SetClock gives a clock the frequency the schedule runs it at.
func (b *ScheduleBuilder) SetClock(clock string, frequency float64) error {
	var name *C.char
	return b.callPrepared(func(a *args) { name = a.text("clock", clock) }, func(builder *C.QraceControlScheduleBuilder) C.QraceControlStatus {
		return C.qrace_control_schedule_builder_set_clock(builder, name, C.double(frequency))
	})
}

// SetDuration gives the schedule a length.
func (b *ScheduleBuilder) SetDuration(duration float64) error {
	return b.callPrepared(func(*args) {}, func(builder *C.QraceControlScheduleBuilder) C.QraceControlStatus {
		return C.qrace_control_schedule_builder_set_duration(builder, C.double(duration))
	})
}

// Placement is where an operation goes; text that is empty is none.
type Placement struct {
	Label, RefOp    string
	RelTime         float64
	RefPt, RefPtNew uint32
	Constraints     []TimingConstraint
}

// TimingConstraint is one more place an operation may go; RefSchedulable empty is the start of
// the schedule.
type TimingConstraint struct {
	RelTime         float64
	RefSchedulable  string
	RefPt, RefPtNew uint32
}

// Add adds an operation where placement says, or where the one before it ends if it is nil.
func (b *ScheduleBuilder) Add(operation Operation, placement *Placement) error {
	h, err := operation.get()
	if err != nil {
		return err
	}
	defer runtime.KeepAlive(h)
	var cPlacement *C.QraceControlPlacement
	var constraints []C.QraceControlTimingConstraint
	return b.callPrepared(func(a *args) {
		if placement != nil {
			cPlacement, constraints = a.placement(placement)
		}
	}, func(builder *C.QraceControlScheduleBuilder) C.QraceControlStatus {
		return C.qrace_control_schedule_builder_add(
			builder, h.pointer, cPlacement, unsafe.SliceData(constraints), C.size_t(len(constraints)),
		)
	})
}

// placement is a placement and its timing constraints for C.
func (a *args) placement(placement *Placement) (*C.QraceControlPlacement, []C.QraceControlTimingConstraint) {
	cPlacement := &newArray[C.QraceControlPlacement](&a.memory, 1)[0]
	*cPlacement = C.QraceControlPlacement{
		label: a.optionalText("label", placement.Label), rel_time: C.double(placement.RelTime),
		ref_op: a.optionalText("ref_op", placement.RefOp),
		ref_pt: C.uint32_t(placement.RefPt), ref_pt_new: C.uint32_t(placement.RefPtNew),
	}
	constraints := newArray[C.QraceControlTimingConstraint](&a.memory, len(placement.Constraints))
	for index, constraint := range placement.Constraints {
		constraints[index] = C.QraceControlTimingConstraint{
			rel_time:        C.double(constraint.RelTime),
			ref_schedulable: a.optionalText("ref_schedulable", constraint.RefSchedulable),
			ref_pt:          C.uint32_t(constraint.RefPt), ref_pt_new: C.uint32_t(constraint.RefPtNew),
		}
	}
	return cPlacement, constraints
}

// Build is the schedule of the operations added so far, checked.
func (b *ScheduleBuilder) Build() (Document[Schedule], error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	defer runtime.KeepAlive(b)
	return produce[Schedule](func(output *unsafe.Pointer) C.QraceControlStatus {
		return C.qrace_control_schedule_builder_build(b.pointer, (**C.QraceControlSchedule)(unsafe.Pointer(output)))
	})
}

// callPrepared has prepare lay the arguments out, and makes the call only if they all could be.
func (b *ScheduleBuilder) callPrepared(prepare func(a *args), action func(builder *C.QraceControlScheduleBuilder) C.QraceControlStatus) error {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	defer runtime.KeepAlive(b)
	var a args
	defer a.memory.free()
	prepare(&a)
	if a.err != nil {
		return a.err
	}
	return call(func() C.QraceControlStatus { return action(b.pointer) })
}

// optionalText is text for C, or null if it is empty.
func (a *args) optionalText(name, text string) *C.char {
	if text == "" {
		return nil
	}
	return a.text(name, text)
}

// Gate is a gate that is no more than its qubits, as the library numbers them.
type Gate uint32

const (
	GateX       Gate = C.QRACE_CONTROL_GATE_X
	GateY       Gate = C.QRACE_CONTROL_GATE_Y
	GateX90     Gate = C.QRACE_CONTROL_GATE_X90
	GateY90     Gate = C.QRACE_CONTROL_GATE_Y90
	GateZ       Gate = C.QRACE_CONTROL_GATE_Z
	GateZ90     Gate = C.QRACE_CONTROL_GATE_Z90
	GateS       Gate = C.QRACE_CONTROL_GATE_S
	GateSDagger Gate = C.QRACE_CONTROL_GATE_S_DAGGER
	GateT       Gate = C.QRACE_CONTROL_GATE_T
	GateTDagger Gate = C.QRACE_CONTROL_GATE_T_DAGGER
	GateH       Gate = C.QRACE_CONTROL_GATE_H
	GateReset   Gate = C.QRACE_CONTROL_GATE_RESET
	GateCZ      Gate = C.QRACE_CONTROL_GATE_CZ
	GateCNOT    Gate = C.QRACE_CONTROL_GATE_CNOT
)

// The library's numbers of the choices an operation has.
const (
	PointStart       = uint32(C.QRACE_CONTROL_REFERENCE_POINT_START)
	PointCenter      = uint32(C.QRACE_CONTROL_REFERENCE_POINT_CENTER)
	PointEnd         = uint32(C.QRACE_CONTROL_REFERENCE_POINT_END)
	LoopRealtime     = uint32(C.QRACE_CONTROL_LOOP_STRATEGY_REALTIME)
	LoopUnrolled     = uint32(C.QRACE_CONTROL_LOOP_STRATEGY_UNROLLED)
	TriggerOr        = uint32(C.QRACE_CONTROL_TRIGGER_OPERATOR_OR)
	TriggerNor       = uint32(C.QRACE_CONTROL_TRIGGER_OPERATOR_NOR)
	TriggerAnd       = uint32(C.QRACE_CONTROL_TRIGGER_OPERATOR_AND)
	TriggerNand      = uint32(C.QRACE_CONTROL_TRIGGER_OPERATOR_NAND)
	TriggerXor       = uint32(C.QRACE_CONTROL_TRIGGER_OPERATOR_XOR)
	TriggerXnor      = uint32(C.QRACE_CONTROL_TRIGGER_OPERATOR_XNOR)
	LessThan         = uint32(C.QRACE_CONTROL_TRIGGER_CONDITION_LESS_THAN)
	GreaterThanEqual = uint32(C.QRACE_CONTROL_TRIGGER_CONDITION_GREATER_THAN_EQUAL_TO)
	SourceFirst      = uint32(C.QRACE_CONTROL_TIME_SOURCE_FIRST)
	SourceSecond     = uint32(C.QRACE_CONTROL_TIME_SOURCE_SECOND)
	SourceLast       = uint32(C.QRACE_CONTROL_TIME_SOURCE_LAST)
	RefStart         = uint32(C.QRACE_CONTROL_TIME_REF_START)
	RefEnd           = uint32(C.QRACE_CONTROL_TIME_REF_END)
	RefFirst         = uint32(C.QRACE_CONTROL_TIME_REF_FIRST)
	RefTimestamp     = uint32(C.QRACE_CONTROL_TIME_REF_TIMESTAMP)
	RefPort          = uint32(C.QRACE_CONTROL_TIME_REF_PORT)
	InterpLinear     = uint32(C.QRACE_CONTROL_INTERPOLATION_LINEAR)
	InterpNearest    = uint32(C.QRACE_CONTROL_INTERPOLATION_NEAREST)
	InterpZero       = uint32(C.QRACE_CONTROL_INTERPOLATION_ZERO)
	InterpSlinear    = uint32(C.QRACE_CONTROL_INTERPOLATION_SLINEAR)
	InterpQuadratic  = uint32(C.QRACE_CONTROL_INTERPOLATION_QUADRATIC)
	InterpCubic      = uint32(C.QRACE_CONTROL_INTERPOLATION_CUBIC)
)

// GateOperation makes a gate that is no more than its qubits.
func GateOperation(gate Gate, qubits []string, overrides []Override) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		cQubits, qubitCount := a.texts("qubit", qubits)
		cOverrides, overrideCount := a.overrides(overrides)
		return C.qrace_control_operation_gate(C.enum_QraceControlGate(gate), cQubits, qubitCount, cOverrides, overrideCount, out)
	})
}

// Rxy makes a rotation about an axis in the equator.
func Rxy(theta, phi float64, qubit string, overrides []Override) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		cOverrides, count := a.overrides(overrides)
		return C.qrace_control_operation_rxy(C.double(theta), C.double(phi), a.text("qubit", qubit), cOverrides, count, out)
	})
}

// Rz makes a rotation about z.
func Rz(theta float64, qubit string, overrides []Override) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		cOverrides, count := a.overrides(overrides)
		return C.qrace_control_operation_rz(C.double(theta), a.text("qubit", qubit), cOverrides, count, out)
	})
}

// Measure makes a measurement; text that is empty is none.
func Measure(
	qubits []string, acqLabel, acqProtocol string, average *bool, feedbackLabel string, overrides []Override,
) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		cQubits, qubitCount := a.texts("qubit", qubits)
		cOverrides, overrideCount := a.overrides(overrides)
		return C.qrace_control_operation_measure(
			cQubits, qubitCount, a.optionalText("acq_label", acqLabel),
			a.optionalText("acq_protocol", acqProtocol), a.flag(average),
			a.optionalText("feedback_trigger_label", feedbackLabel), cOverrides, overrideCount, out,
		)
	})
}

// ConditionalReset makes a measurement that turns a qubit found in 1 to 0.
func ConditionalReset(qubit, acqLabel string, average *bool) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_conditional_reset(
			a.text("qubit", qubit), a.optionalText("acq_label", acqLabel), a.flag(average), out,
		)
	})
}

// IdlePulse makes nothing, for a while.
func IdlePulse(duration float64) (Operation, error) {
	return makeOperation(func(_ *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_idle_pulse(C.double(duration), out)
	})
}

// SquarePulse makes a pulse of a constant amplitude. An empty clock is the default.
func SquarePulse(amplitude complex128, duration float64, port, clock string, phase float64) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_square_pulse(
			toComplex(amplitude), C.double(duration), a.text("port", port), a.optionalText("clock", clock),
			C.double(phase), out,
		)
	})
}

// DRAGPulse makes a Gaussian with its derivative on the other quadrature.
func DRAGPulse(amplitude, beta, duration float64, port, clock string, sigma *float64, phase float64) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_drag_pulse(
			C.double(amplitude), C.double(beta), C.double(duration), a.text("port", port), a.text("clock", clock),
			a.number(sigma), C.double(phase), out,
		)
	})
}

// GaussPulse makes a Gaussian.
func GaussPulse(amplitude, duration float64, port, clock string, sigma *float64, phase float64) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_gauss_pulse(
			C.double(amplitude), C.double(duration), a.text("port", port), a.optionalText("clock", clock),
			a.number(sigma), C.double(phase), out,
		)
	})
}

// RampPulse makes a line from zero to the amplitude.
func RampPulse(amplitude, duration float64, port, clock string, phase float64) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_ramp_pulse(
			C.double(amplitude), C.double(duration), a.text("port", port), a.optionalText("clock", clock),
			C.double(phase), out,
		)
	})
}

// SoftSquarePulse makes a square with Hann-shaped edges.
func SoftSquarePulse(amplitude, duration float64, port, clock string, phase float64) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_soft_square_pulse(
			C.double(amplitude), C.double(duration), a.text("port", port), a.optionalText("clock", clock),
			C.double(phase), out,
		)
	})
}

// NumericalPulse makes a pulse of samples at their times.
func NumericalPulse(
	samples []complex128, times []float64, port, clock string, amplitude *complex128, interpolation uint32,
	phase float64,
) (Operation, error) {
	if len(samples) != len(times) {
		return Operation{}, input.Invalid(
			"the operation is the NumericalPulse with %d samples and %d times; each sample has a time",
			len(samples), len(times),
		)
	}
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_numerical_pulse(
			a.complexes(samples), a.numbers(times), C.size_t(len(samples)), a.text("port", port),
			a.optionalText("clock", clock), a.complexPointer(amplitude), C.uint32_t(interpolation),
			C.double(phase), out,
		)
	})
}

// VoltageOffset makes a constant output level.
func VoltageOffset(pathI, pathQ float64, port, clock string) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_voltage_offset(
			C.double(pathI), C.double(pathQ), a.text("port", port), a.optionalText("clock", clock), out,
		)
	})
}

// ShiftClockPhase makes a shift of the phase of a clock.
func ShiftClockPhase(shift float64, clock string) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_shift_clock_phase(C.double(shift), a.text("clock", clock), out)
	})
}

// SetClockPhase makes a setting of the phase of a clock.
func SetClockPhase(phase float64, clock string) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_set_clock_phase(C.double(phase), a.text("clock", clock), out)
	})
}

// terms is names and the factor of each for C, in the order of the names.
func (a *args) terms(name string, terms map[string]float64) (**C.char, *C.double, C.size_t) {
	names := make([]string, 0, len(terms))
	for term := range terms {
		names = append(names, term)
	}
	slices.Sort(names)
	factors := make([]float64, len(names))
	for index, term := range names {
		factors[index] = terms[term]
	}
	texts, count := a.texts(name, names)
	return texts, a.numbers(factors), count
}

// StretchDelay makes a wait that compiling for a device solves.
func StretchDelay(duration float64, stretches map[string]float64) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		names, factors, count := a.terms("stretches", stretches)
		return C.qrace_control_operation_stretch_delay(C.double(duration), names, factors, count, out)
	})
}

// Synchronize makes a point where lines meet.
func Synchronize() (Operation, error) {
	return makeOperation(func(_ *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_synchronize(out)
	})
}

// ReadClockPhase makes a reading of the phase of a clock.
func ReadClockPhase(clock, reading string) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_read_clock_phase(a.text("clock", clock), a.text("reading", reading), out)
	})
}

// ShiftClockPhaseByReadings makes a shift of the phase of a clock by what was read.
func ShiftClockPhaseByReadings(shift float64, clock string, readings map[string]float64) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		names, factors, count := a.terms("readings", readings)
		return C.qrace_control_operation_shift_clock_phase_by_readings(
			C.double(shift), a.text("clock", clock), names, factors, count, out,
		)
	})
}

// SetClockPhaseByReadings makes a setting of the phase of a clock by what was read.
func SetClockPhaseByReadings(phase float64, clock string, readings map[string]float64) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		names, factors, count := a.terms("readings", readings)
		return C.qrace_control_operation_set_clock_phase_by_readings(
			C.double(phase), a.text("clock", clock), names, factors, count, out,
		)
	})
}

// ResetClockPhase makes a reset of the phase of a clock.
func ResetClockPhase(clock string) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_reset_clock_phase(a.text("clock", clock), out)
	})
}

// SetClockFrequency makes a setting of the frequency of a clock; nil returns it to its own.
func SetClockFrequency(clock string, frequency *float64) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_set_clock_frequency(a.text("clock", clock), a.number(frequency), out)
	})
}

// IQIntegration makes an integration of the input against weights.
func IQIntegration(
	port, clock string, duration *float64, acqLabel string, weightsA, weightsB []float64, average *bool,
) (Operation, error) {
	count := max(len(weightsA), len(weightsB))
	if (weightsA != nil && len(weightsA) != count) || (weightsB != nil && len(weightsB) != count) {
		return Operation{}, input.Invalid(
			"the operation is the IQIntegration with %d weights_a and %d weights_b; each path has as many",
			len(weightsA), len(weightsB),
		)
	}
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_iq_integration(
			a.text("port", port), a.text("clock", clock), a.number(duration), a.text("acq_label", acqLabel),
			a.weights(weightsA), a.weights(weightsB), C.size_t(count), a.flag(average), out,
		)
	})
}

// ThresholdedIQIntegration makes an integration of the input compared with a threshold.
func ThresholdedIQIntegration(
	port, clock string, duration float64, acqLabel string, rotation, threshold float64, average *bool,
	feedbackLabel string,
) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_thresholded_iq_integration(
			a.text("port", port), a.text("clock", clock), C.double(duration), a.text("acq_label", acqLabel),
			C.double(rotation), C.double(threshold), a.flag(average),
			a.optionalText("feedback_trigger_label", feedbackLabel), out,
		)
	})
}

// Trace makes a recording of the raw input.
func Trace(duration float64, port, clock, acqLabel string) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_trace(
			C.double(duration), a.text("port", port), a.text("clock", clock), a.text("acq_label", acqLabel), out,
		)
	})
}

// TriggerCount makes a count of the triggers on an input.
func TriggerCount(
	port, clock string, duration float64, acqLabel string, average *bool, fineStart, fineEnd float64,
) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_trigger_count(
			a.text("port", port), a.text("clock", clock), C.double(duration), a.text("acq_label", acqLabel),
			a.flag(average), C.double(fineStart), C.double(fineEnd), out,
		)
	})
}

// TriggerCountDistribution makes a count of the triggers that keeps how many repetitions had
// each count.
func TriggerCountDistribution(
	port, clock string, duration float64, acqLabel string, fineStart, fineEnd float64,
) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_trigger_count_distribution(
			a.text("port", port), a.text("clock", clock), C.double(duration), a.text("acq_label", acqLabel),
			C.double(fineStart), C.double(fineEnd), out,
		)
	})
}

// ThresholdedTriggerCount makes a count of the triggers compared with a threshold.
func ThresholdedTriggerCount(
	port, clock string, duration float64, threshold, condition uint32, acqLabel string, average *bool,
	feedbackLabel string,
) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_thresholded_trigger_count(
			a.text("port", port), a.text("clock", clock), C.double(duration), C.uint32_t(threshold),
			C.uint32_t(condition), a.text("acq_label", acqLabel), a.flag(average),
			a.optionalText("feedback_trigger_label", feedbackLabel), out,
		)
	})
}

// Timetag makes a record of the time of one trigger on an input.
func Timetag(
	duration float64, port, clock, acqLabel string, average *bool, source, ref uint32, refPort string,
	fineStart, fineEnd float64,
) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_timetag(
			C.double(duration), a.text("port", port), a.optionalText("clock", clock), a.text("acq_label", acqLabel),
			a.flag(average), C.uint32_t(source), C.uint32_t(ref), a.optionalText("time_ref_port", refPort),
			C.double(fineStart), C.double(fineEnd), out,
		)
	})
}

// TimetagTrace makes a record of the times of all the triggers on an input.
func TimetagTrace(
	duration float64, port, clock, acqLabel string, ref uint32, refPort string, fineStart, fineEnd float64,
) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_timetag_trace(
			C.double(duration), a.text("port", port), a.optionalText("clock", clock), a.text("acq_label", acqLabel),
			C.uint32_t(ref), a.optionalText("time_ref_port", refPort), C.double(fineStart), C.double(fineEnd), out,
		)
	})
}

// MarkerPulse makes a digital output high for a while.
func MarkerPulse(duration float64, port, clock string, fineStart, fineEnd float64) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_marker_pulse(
			C.double(duration), a.text("port", port), a.optionalText("clock", clock), C.double(fineStart),
			C.double(fineEnd), out,
		)
	})
}

// Timestamp makes the mark of the instant time tags are counted from.
func Timestamp(port, clock string) (Operation, error) {
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_timestamp(a.text("port", port), a.optionalText("clock", clock), out)
	})
}

// Stepped makes a pulse of which a parameter steps each pass of the loop it is in.
func Stepped(operation Operation, step float64) (Operation, error) {
	h, err := operation.get()
	if err != nil {
		return Operation{}, err
	}
	defer runtime.KeepAlive(h)
	return makeOperation(func(_ *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_stepped(h.pointer, C.double(step), out)
	})
}

// Loop makes an operation that does its body a number of times.
func Loop(body Operation, repetitions, strategy uint32) (Operation, error) {
	h, err := body.get()
	if err != nil {
		return Operation{}, err
	}
	defer runtime.KeepAlive(h)
	return makeOperation(func(_ *args, out **C.QraceControlOperation) C.QraceControlStatus {
		return C.qrace_control_operation_loop(h.pointer, C.uint32_t(repetitions), C.uint32_t(strategy), out)
	})
}

// Conditional makes an operation that does its body only if measurements came to 1.
func Conditional(body Operation, labels []string, operator uint32) (Operation, error) {
	h, err := body.get()
	if err != nil {
		return Operation{}, err
	}
	defer runtime.KeepAlive(h)
	return makeOperation(func(a *args, out **C.QraceControlOperation) C.QraceControlStatus {
		cLabels, count := a.texts("label", labels)
		return C.qrace_control_operation_conditional(h.pointer, cLabels, count, C.uint32_t(operator), out)
	})
}

// weights is an array of weights for C, or null for none.
func (a *args) weights(values []float64) *C.double {
	if values == nil {
		return nil
	}
	return a.numbers(values)
}
