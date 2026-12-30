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

package schedule

import (
	"maps"
	"slices"

	"github.com/qrace-org/qrace-go/control/internal/ffi"
	"github.com/qrace-org/qrace-go/control/internal/input"
)

// A schedule is built in code with a Builder: each operation is a struct of this package, which
// the library checks when it is added, or when NewOperation makes an Operation of it, and the
// schedule is checked when it is built. A value an operation cannot have is
// control.InvalidInput.
//
// The fields are qblox-scheduler's, in its units: durations are seconds, angles and phases
// degrees, frequencies hertz, and amplitudes fractions of the output's full scale. Text that is
// optional is none when it is empty; a pointer that is nil is the default qblox-scheduler gives;
// an enum that is 0 is its default. Text that is required, such as a port, is refused when it is
// empty, so that a field left out is never taken for a value.

// Spec is what NewOperation, Builder.Add and the bodies of LoopOperation and
// ConditionalOperation take: an operation struct of this package, an Operation, or a Schedule,
// which is done as one operation.
type Spec interface {
	operation() (ffi.Operation, error)
}

// Operation is an operation the library has made and checked, to add to schedules as it is. Its
// zero value holds none.
type Operation struct{ handle ffi.Operation }

// NewOperation has the library make and check an operation.
func NewOperation(spec Spec) (Operation, error) {
	operation, err := getOperation(spec)
	return Operation{operation}, err
}

func getOperation(spec Spec) (ffi.Operation, error) {
	if spec == nil {
		return ffi.Operation{}, input.Invalid("the operation is nil")
	}
	return spec.operation()
}

func (o Operation) operation() (ffi.Operation, error) { return o.handle, o.handle.Check() }

func (s Schedule) operation() (ffi.Operation, error) { return ffi.ScheduleOperation(s.Document()) }

// ReferencePoint is a point of an operation that another is placed against. 0 is the default:
// End for the one placed against, and Start for the one placed.
type ReferencePoint uint32

const (
	Start  = ReferencePoint(ffi.PointStart)
	Center = ReferencePoint(ffi.PointCenter)
	End    = ReferencePoint(ffi.PointEnd)
)

// Placement is where an operation goes: RelTime seconds from the point RefPt of the operation
// labelled RefOp to its own point RefPtNew. Its zero value is where the one before it ends, or
// the start of the schedule for the first.
type Placement struct {
	// Label is the name others are placed against it by; none if it is empty.
	Label   string
	RelTime float64
	// RefOp is the label of the operation it is placed against; the one before it if it is
	// empty.
	RefOp             string
	RefPt, RefPtNew   ReferencePoint
	TimingConstraints []TimingConstraint
}

// TimingConstraint is one more place an operation may go, as Placement says, from the operation
// labelled RefSchedulable, or from the start of the schedule if it is empty. The operation starts
// at the latest of its places.
type TimingConstraint struct {
	RelTime         float64
	RefSchedulable  string
	RefPt, RefPtNew ReferencePoint
}

// Builder builds a schedule. It is safe for use by several goroutines. Its zero value holds
// none: make one with NewBuilder.
type Builder struct{ handle *ffi.ScheduleBuilder }

// NewBuilder starts a schedule called name, which may be empty, run repetitions times.
func NewBuilder(name string, repetitions uint32) (*Builder, error) {
	handle, err := ffi.NewScheduleBuilder(name, repetitions)
	if err != nil {
		return nil, err
	}
	return &Builder{handle}, nil
}

func (b *Builder) get() (*ffi.ScheduleBuilder, error) {
	if b == nil || b.handle == nil {
		return nil, input.Invalid("the zero schedule.Builder holds none: make one with NewBuilder")
	}
	return b.handle, nil
}

// SetClock gives a clock the frequency the schedule runs it at, in place of the device
// configuration's.
func (b *Builder) SetClock(clock string, frequency float64) error {
	handle, err := b.get()
	if err != nil {
		return err
	}
	return handle.SetClock(clock, frequency)
}

// SetDuration gives the schedule a length, in seconds: its operations end within it, and what
// follows it waits for all of it.
func (b *Builder) SetDuration(duration float64) error {
	handle, err := b.get()
	if err != nil {
		return err
	}
	return handle.SetDuration(duration)
}

// Add adds an operation where the one before it ends.
func (b *Builder) Add(spec Spec) error {
	return b.add(spec, nil)
}

// AddAt adds an operation where placement says. A label another operation has is refused here;
// that each label it is placed against is one an operation has is checked by Build.
func (b *Builder) AddAt(spec Spec, placement Placement) error {
	constraints := make([]ffi.TimingConstraint, len(placement.TimingConstraints))
	for index, constraint := range placement.TimingConstraints {
		constraints[index] = ffi.TimingConstraint{
			RelTime: constraint.RelTime, RefSchedulable: constraint.RefSchedulable,
			RefPt: uint32(constraint.RefPt), RefPtNew: uint32(constraint.RefPtNew),
		}
	}
	return b.add(spec, &ffi.Placement{
		Label: placement.Label, RefOp: placement.RefOp, RelTime: placement.RelTime,
		RefPt: uint32(placement.RefPt), RefPtNew: uint32(placement.RefPtNew), Constraints: constraints,
	})
}

func (b *Builder) add(spec Spec, placement *ffi.Placement) error {
	handle, err := b.get()
	if err != nil {
		return err
	}
	operation, err := getOperation(spec)
	if err != nil {
		return err
	}
	return handle.Add(operation, placement)
}

// Build is the schedule of the operations added so far, checked. The builder can be added to
// and built again.
func (b *Builder) Build() (Schedule, error) {
	handle, err := b.get()
	if err != nil {
		return Schedule{}, err
	}
	document, err := handle.Build()
	return Schedule{document}, err
}

// Override is a value that replaces the device configuration's for one gate. Its zero value is
// refused.
type Override struct{ value ffi.Override }

// Overrides are values that replace the device configuration's for one gate, by
// qblox-scheduler's names, such as amp180.
type Overrides map[string]Override

// OverrideNumber is an override that is a number.
func OverrideNumber(value float64) Override {
	return Override{ffi.Override{Kind: ffi.OverrideNumber, Number: value}}
}

// OverrideText is an override that is text.
func OverrideText(value string) Override {
	return Override{ffi.Override{Kind: ffi.OverrideText, Text: value}}
}

// OverrideFlag is an override that is true or false.
func OverrideFlag(value bool) Override {
	return Override{ffi.Override{Kind: ffi.OverrideFlag, Flag: value}}
}

func (o Overrides) get() []ffi.Override {
	overrides := make([]ffi.Override, 0, len(o))
	for _, name := range slices.Sorted(maps.Keys(o)) {
		value := o[name].value
		value.Name = name
		overrides = append(overrides, value)
	}
	return overrides
}

// QubitGate is a gate on one qubit.
type QubitGate struct {
	Qubit     string
	Overrides Overrides
}

func (g QubitGate) make(gate ffi.Gate) (ffi.Operation, error) {
	return ffi.GateOperation(gate, []string{g.Qubit}, g.Overrides.get())
}

// X, Y, X90, Y90, Z, Z90, S, SDagger, T and TDagger are rotations of one qubit by 180 or 90
// degrees, and by 90 and 45 degrees about z for S and T.
type (
	X       QubitGate
	Y       QubitGate
	X90     QubitGate
	Y90     QubitGate
	Z       QubitGate
	Z90     QubitGate
	S       QubitGate
	SDagger QubitGate
	T       QubitGate
	TDagger QubitGate
)

func (g X) operation() (ffi.Operation, error)       { return QubitGate(g).make(ffi.GateX) }
func (g Y) operation() (ffi.Operation, error)       { return QubitGate(g).make(ffi.GateY) }
func (g X90) operation() (ffi.Operation, error)     { return QubitGate(g).make(ffi.GateX90) }
func (g Y90) operation() (ffi.Operation, error)     { return QubitGate(g).make(ffi.GateY90) }
func (g Z) operation() (ffi.Operation, error)       { return QubitGate(g).make(ffi.GateZ) }
func (g Z90) operation() (ffi.Operation, error)     { return QubitGate(g).make(ffi.GateZ90) }
func (g S) operation() (ffi.Operation, error)       { return QubitGate(g).make(ffi.GateS) }
func (g SDagger) operation() (ffi.Operation, error) { return QubitGate(g).make(ffi.GateSDagger) }
func (g T) operation() (ffi.Operation, error)       { return QubitGate(g).make(ffi.GateT) }
func (g TDagger) operation() (ffi.Operation, error) { return QubitGate(g).make(ffi.GateTDagger) }

// QubitsGate is a gate on one qubit or more.
type QubitsGate struct {
	Qubits    []string
	Overrides Overrides
}

// H is a Hadamard gate on each of its qubits; Reset waits for its qubits to relax.
type (
	H     QubitsGate
	Reset QubitsGate
)

func (g H) operation() (ffi.Operation, error) {
	return ffi.GateOperation(ffi.GateH, g.Qubits, g.Overrides.get())
}

func (g Reset) operation() (ffi.Operation, error) {
	return ffi.GateOperation(ffi.GateReset, g.Qubits, g.Overrides.get())
}

// TwoQubitGate is a gate on a control and a target qubit.
type TwoQubitGate struct {
	Control, Target string
	Overrides       Overrides
}

// CZ and CNOT are controlled Z and X gates.
type (
	CZ   TwoQubitGate
	CNOT TwoQubitGate
)

func (g CZ) operation() (ffi.Operation, error) {
	return ffi.GateOperation(ffi.GateCZ, []string{g.Control, g.Target}, g.Overrides.get())
}

func (g CNOT) operation() (ffi.Operation, error) {
	return ffi.GateOperation(ffi.GateCNOT, []string{g.Control, g.Target}, g.Overrides.get())
}

// Rxy is a rotation by Theta about the axis in the equator at the angle Phi from x.
type Rxy struct {
	Theta, Phi float64
	Qubit      string
	Overrides  Overrides
}

func (g Rxy) operation() (ffi.Operation, error) {
	return ffi.Rxy(g.Theta, g.Phi, g.Qubit, g.Overrides.get())
}

// Rz is a rotation by Theta about z.
type Rz struct {
	Theta     float64
	Qubit     string
	Overrides Overrides
}

func (g Rz) operation() (ffi.Operation, error) { return ffi.Rz(g.Theta, g.Qubit, g.Overrides.get()) }

// Measure is a measurement of qubits.
type Measure struct {
	Qubits []string
	// AcqLabel is what the result is returned under; the device's if it is empty.
	AcqLabel string
	// AcqProtocol is how, such as ThresholdedAcquisition; SSBIntegrationComplex if it is empty.
	AcqProtocol string
	// AverageSegmentRepetitions is whether repetitions are averaged; nil is true.
	AverageSegmentRepetitions *bool
	// FeedbackTriggerLabel is the name the result is sent under to a ConditionalOperation; none
	// if it is empty.
	FeedbackTriggerLabel string
	Overrides            Overrides
}

func (g Measure) operation() (ffi.Operation, error) {
	return ffi.Measure(
		g.Qubits, g.AcqLabel, g.AcqProtocol, g.AverageSegmentRepetitions, g.FeedbackTriggerLabel,
		g.Overrides.get(),
	)
}

// ConditionalReset is a measurement of a qubit that, if it is found in 1, turns it to 0.
type ConditionalReset struct {
	Qubit                     string
	AcqLabel                  string
	AverageSegmentRepetitions *bool
}

func (g ConditionalReset) operation() (ffi.Operation, error) {
	return ffi.ConditionalReset(g.Qubit, g.AcqLabel, g.AverageSegmentRepetitions)
}

// IdlePulse is nothing, for Duration.
type IdlePulse struct{ Duration float64 }

func (p IdlePulse) operation() (ffi.Operation, error) { return ffi.IdlePulse(p.Duration) }

// SquarePulse is a pulse of a constant amplitude. An empty Clock is cl0.baseband, as for each
// pulse whose Clock may be left out.
type SquarePulse struct {
	Amplitude   complex128
	Duration    float64
	Port, Clock string
	Phase       float64
}

func (p SquarePulse) operation() (ffi.Operation, error) {
	return ffi.SquarePulse(p.Amplitude, p.Duration, p.Port, p.Clock, p.Phase)
}

// DRAGPulse is a Gaussian with its derivative on the other quadrature. Its Clock is required; a
// nil Sigma is an eighth of the duration.
type DRAGPulse struct {
	Amplitude, Beta, Duration float64
	Port, Clock               string
	Sigma                     *float64
	Phase                     float64
}

func (p DRAGPulse) operation() (ffi.Operation, error) {
	return ffi.DRAGPulse(p.Amplitude, p.Beta, p.Duration, p.Port, p.Clock, p.Sigma, p.Phase)
}

// GaussPulse is a Gaussian. A nil Sigma is an eighth of the duration.
type GaussPulse struct {
	Amplitude, Duration float64
	Port, Clock         string
	Sigma               *float64
	Phase               float64
}

func (p GaussPulse) operation() (ffi.Operation, error) {
	return ffi.GaussPulse(p.Amplitude, p.Duration, p.Port, p.Clock, p.Sigma, p.Phase)
}

// RampPulse is a line from zero to the amplitude.
type RampPulse struct {
	Amplitude, Duration float64
	Port, Clock         string
	Phase               float64
}

func (p RampPulse) operation() (ffi.Operation, error) {
	return ffi.RampPulse(p.Amplitude, p.Duration, p.Port, p.Clock, p.Phase)
}

// SoftSquarePulse is a square with Hann-shaped edges.
type SoftSquarePulse struct {
	Amplitude, Duration float64
	Port, Clock         string
	Phase               float64
}

func (p SoftSquarePulse) operation() (ffi.Operation, error) {
	return ffi.SoftSquarePulse(p.Amplitude, p.Duration, p.Port, p.Clock, p.Phase)
}

// Interpolation is how a NumericalPulse's samples become samples on the instrument's time grid.
// 0 is InterpolationLinear.
type Interpolation uint32

const (
	InterpolationLinear    = Interpolation(ffi.InterpLinear)
	InterpolationNearest   = Interpolation(ffi.InterpNearest)
	InterpolationZero      = Interpolation(ffi.InterpZero)
	InterpolationSlinear   = Interpolation(ffi.InterpSlinear)
	InterpolationQuadratic = Interpolation(ffi.InterpQuadratic)
	InterpolationCubic     = Interpolation(ffi.InterpCubic)
)

// NumericalPulse is a pulse of samples, each at its time in TSamples from the start of the pulse.
// A nil Amplitude, which scales them, is 1.
type NumericalPulse struct {
	Samples       []complex128
	TSamples      []float64
	Port, Clock   string
	Amplitude     *complex128
	Interpolation Interpolation
	Phase         float64
}

func (p NumericalPulse) operation() (ffi.Operation, error) {
	return ffi.NumericalPulse(
		p.Samples, p.TSamples, p.Port, p.Clock, p.Amplitude, uint32(p.Interpolation), p.Phase,
	)
}

// VoltageOffset is a constant output level, which holds until it is set again.
type VoltageOffset struct {
	OffsetPathI, OffsetPathQ float64
	Port, Clock              string
}

func (p VoltageOffset) operation() (ffi.Operation, error) {
	return ffi.VoltageOffset(p.OffsetPathI, p.OffsetPathQ, p.Port, p.Clock)
}

// ShiftClockPhase is a shift of the phase of a clock.
type ShiftClockPhase struct {
	PhaseShift float64
	Clock      string
}

func (p ShiftClockPhase) operation() (ffi.Operation, error) {
	return ffi.ShiftClockPhase(p.PhaseShift, p.Clock)
}

// SetClockPhase is a setting of the phase of a clock, whatever it was shifted by before.
type SetClockPhase struct {
	Phase float64
	Clock string
}

func (p SetClockPhase) operation() (ffi.Operation, error) { return ffi.SetClockPhase(p.Phase, p.Clock) }

// ResetClockPhase is a reset of the phase of a clock to 0.
type ResetClockPhase struct{ Clock string }

func (p ResetClockPhase) operation() (ffi.Operation, error) { return ffi.ResetClockPhase(p.Clock) }

// StretchDelay is a wait of Duration seconds and of each stretch, by its name, times its
// factor, which compiling for a device solves: the line it is in, between two Synchronize,
// lasts until the second. It is an extension of qrace-control.
type StretchDelay struct {
	Duration  float64
	Stretches map[string]float64
}

func (d StretchDelay) operation() (ffi.Operation, error) {
	return ffi.StretchDelay(d.Duration, d.Stretches)
}

// Synchronize is a point where lines meet, which the lines with a stretch end at. It is an
// extension of qrace-control.
type Synchronize struct{}

func (Synchronize) operation() (ffi.Operation, error) { return ffi.Synchronize() }

// ReadClockPhase keeps the phase a clock has by then under a name, for what is compiled for a
// device. It is an extension of qrace-control.
type ReadClockPhase struct{ Clock, Reading string }

func (p ReadClockPhase) operation() (ffi.Operation, error) {
	return ffi.ReadClockPhase(p.Clock, p.Reading)
}

// ShiftClockPhaseByReadings is a shift of the phase of a clock by PhaseShift degrees and by
// each reading times its factor. It is an extension of qrace-control.
type ShiftClockPhaseByReadings struct {
	PhaseShift float64
	Clock      string
	Readings   map[string]float64
}

func (p ShiftClockPhaseByReadings) operation() (ffi.Operation, error) {
	return ffi.ShiftClockPhaseByReadings(p.PhaseShift, p.Clock, p.Readings)
}

// SetClockPhaseByReadings is a setting of the phase of a clock to Phase degrees and each
// reading times its factor. It is an extension of qrace-control.
type SetClockPhaseByReadings struct {
	Phase    float64
	Clock    string
	Readings map[string]float64
}

func (p SetClockPhaseByReadings) operation() (ffi.Operation, error) {
	return ffi.SetClockPhaseByReadings(p.Phase, p.Clock, p.Readings)
}

// SetClockFrequency is a setting of the frequency of a clock; a nil Frequency returns it to its
// own.
type SetClockFrequency struct {
	Clock     string
	Frequency *float64
}

func (p SetClockFrequency) operation() (ffi.Operation, error) {
	return ffi.SetClockFrequency(p.Clock, p.Frequency)
}

// IQIntegration is an integration of the input against weights: real ones for each path, spread
// evenly over the duration, or a square window if they are nil. A nil Duration is a nanosecond
// per weight.
type IQIntegration struct {
	Port, Clock               string
	Duration                  *float64
	AcqLabel                  string
	WeightsA, WeightsB        []float64
	AverageSegmentRepetitions *bool
}

func (p IQIntegration) operation() (ffi.Operation, error) {
	return ffi.IQIntegration(
		p.Port, p.Clock, p.Duration, p.AcqLabel, p.WeightsA, p.WeightsB, p.AverageSegmentRepetitions,
	)
}

// ThresholdedIQIntegration is an integration of the input whose result, rotated by AcqRotation
// degrees, is compared with AcqThreshold.
type ThresholdedIQIntegration struct {
	Port, Clock               string
	Duration                  float64
	AcqLabel                  string
	AcqRotation, AcqThreshold float64
	AverageSegmentRepetitions *bool
	FeedbackTriggerLabel      string
}

func (p ThresholdedIQIntegration) operation() (ffi.Operation, error) {
	return ffi.ThresholdedIQIntegration(
		p.Port, p.Clock, p.Duration, p.AcqLabel, p.AcqRotation, p.AcqThreshold,
		p.AverageSegmentRepetitions, p.FeedbackTriggerLabel,
	)
}

// Trace is a recording of the raw input.
type Trace struct {
	Duration              float64
	Port, Clock, AcqLabel string
}

func (p Trace) operation() (ffi.Operation, error) {
	return ffi.Trace(p.Duration, p.Port, p.Clock, p.AcqLabel)
}

// TriggerCount is a count of the triggers on an input. Its window opens FineStartDelay seconds
// after it starts and closes FineEndDelay seconds after it ends, finer than a nanosecond.
type TriggerCount struct {
	Port, Clock                  string
	Duration                     float64
	AcqLabel                     string
	AverageSegmentRepetitions    *bool
	FineStartDelay, FineEndDelay float64
}

func (p TriggerCount) operation() (ffi.Operation, error) {
	return ffi.TriggerCount(
		p.Port, p.Clock, p.Duration, p.AcqLabel, p.AverageSegmentRepetitions, p.FineStartDelay,
		p.FineEndDelay,
	)
}

// TriggerCountDistribution is a count of the triggers on an input that keeps how many
// repetitions had each count.
type TriggerCountDistribution struct {
	Port, Clock                  string
	Duration                     float64
	AcqLabel                     string
	FineStartDelay, FineEndDelay float64
}

func (p TriggerCountDistribution) operation() (ffi.Operation, error) {
	return ffi.TriggerCountDistribution(
		p.Port, p.Clock, p.Duration, p.AcqLabel, p.FineStartDelay, p.FineEndDelay,
	)
}

// TriggerCondition is the counts of triggers a ThresholdedTriggerCount is 1 for. 0 is
// GreaterThanEqualTo.
type TriggerCondition uint32

const (
	LessThan           = TriggerCondition(ffi.LessThan)
	GreaterThanEqualTo = TriggerCondition(ffi.GreaterThanEqual)
)

// ThresholdedTriggerCount is a count of the triggers on an input compared with Threshold.
type ThresholdedTriggerCount struct {
	Port, Clock               string
	Duration                  float64
	Threshold                 uint32
	FeedbackTriggerCondition  TriggerCondition
	AcqLabel                  string
	AverageSegmentRepetitions *bool
	FeedbackTriggerLabel      string
}

func (p ThresholdedTriggerCount) operation() (ffi.Operation, error) {
	return ffi.ThresholdedTriggerCount(
		p.Port, p.Clock, p.Duration, p.Threshold, uint32(p.FeedbackTriggerCondition), p.AcqLabel,
		p.AverageSegmentRepetitions, p.FeedbackTriggerLabel,
	)
}

// TimeSource is the trigger of a window whose time a Timetag is. 0 is SourceFirst.
type TimeSource uint32

const (
	SourceFirst  = TimeSource(ffi.SourceFirst)
	SourceSecond = TimeSource(ffi.SourceSecond)
	SourceLast   = TimeSource(ffi.SourceLast)
)

// TimeRef is what the time of a time tag is counted from. 0 is RefStart. RefPort is the first
// trigger on TimeRefPort.
type TimeRef uint32

const (
	RefStart     = TimeRef(ffi.RefStart)
	RefEnd       = TimeRef(ffi.RefEnd)
	RefFirst     = TimeRef(ffi.RefFirst)
	RefTimestamp = TimeRef(ffi.RefTimestamp)
	RefPort      = TimeRef(ffi.RefPort)
)

// Timetag is a record of the time of one trigger on an input. An empty Clock is digital, as for
// each operation on a digital port. TimeRefPort is given with RefPort only.
type Timetag struct {
	Duration                     float64
	Port, Clock, AcqLabel        string
	AverageSegmentRepetitions    *bool
	TimeSource                   TimeSource
	TimeRef                      TimeRef
	TimeRefPort                  string
	FineStartDelay, FineEndDelay float64
}

func (p Timetag) operation() (ffi.Operation, error) {
	return ffi.Timetag(
		p.Duration, p.Port, p.Clock, p.AcqLabel, p.AverageSegmentRepetitions, uint32(p.TimeSource),
		uint32(p.TimeRef), p.TimeRefPort, p.FineStartDelay, p.FineEndDelay,
	)
}

// TimetagTrace is a record of the times of all the triggers on an input, counted as Timetag
// counts them.
type TimetagTrace struct {
	Duration                     float64
	Port, Clock, AcqLabel        string
	TimeRef                      TimeRef
	TimeRefPort                  string
	FineStartDelay, FineEndDelay float64
}

func (p TimetagTrace) operation() (ffi.Operation, error) {
	return ffi.TimetagTrace(
		p.Duration, p.Port, p.Clock, p.AcqLabel, uint32(p.TimeRef), p.TimeRefPort, p.FineStartDelay,
		p.FineEndDelay,
	)
}

// MarkerPulse is a digital output high for a while.
type MarkerPulse struct {
	Duration                     float64
	Port, Clock                  string
	FineStartDelay, FineEndDelay float64
}

func (p MarkerPulse) operation() (ffi.Operation, error) {
	return ffi.MarkerPulse(p.Duration, p.Port, p.Clock, p.FineStartDelay, p.FineEndDelay)
}

// Timestamp marks the instant time tags with RefTimestamp are counted from.
type Timestamp struct{ Port, Clock string }

func (p Timestamp) operation() (ffi.Operation, error) { return ffi.Timestamp(p.Port, p.Clock) }

// LoopStrategy is how a LoopOperation is run. 0 is the default, which writes it out unless it
// is told otherwise.
type LoopStrategy uint32

const (
	// Realtime has the instrument run the loop: its program has the body once.
	Realtime = LoopStrategy(ffi.LoopRealtime)
	// Unrolled writes the body out in the timed schedule, pass after pass.
	Unrolled = LoopStrategy(ffi.LoopUnrolled)
)

// LoopOperation does Body Repetitions times, one after the other.
type LoopOperation struct {
	Body        Spec
	Repetitions uint32
	Strategy    LoopStrategy
}

func (o LoopOperation) operation() (ffi.Operation, error) {
	body, err := getOperation(o.Body)
	if err != nil {
		return ffi.Operation{}, err
	}
	return ffi.Loop(body, o.Repetitions, uint32(o.Strategy))
}

// SteppedOperation is a pulse of which a parameter steps each pass of the loop it is in: what
// Operation is given in the first pass, and Step more in each pass after it. The parameter is
// the amplitude of a pulse, the frequency of a SetClockFrequency in Hz, the shift of a
// ShiftClockPhase in degrees, or the duration of an IdlePulse in seconds.
type SteppedOperation struct {
	Operation Spec
	Step      float64
}

func (o SteppedOperation) operation() (ffi.Operation, error) {
	operation, err := getOperation(o.Operation)
	if err != nil {
		return ffi.Operation{}, err
	}
	return ffi.Stepped(operation, o.Step)
}

// TriggerOperator is which of the measurements a ConditionalOperation is on came to 1 for it to
// be done. 0 is TriggerOr.
type TriggerOperator uint32

const (
	TriggerOr   = TriggerOperator(ffi.TriggerOr)
	TriggerNor  = TriggerOperator(ffi.TriggerNor)
	TriggerAnd  = TriggerOperator(ffi.TriggerAnd)
	TriggerNand = TriggerOperator(ffi.TriggerNand)
	TriggerXor  = TriggerOperator(ffi.TriggerXor)
	TriggerXnor = TriggerOperator(ffi.TriggerXnor)
)

// ConditionalOperation does Body only if the measurements with the FeedbackTriggerLabels came
// to 1 as Operator says: with one label, if its last measurement came to 1.
type ConditionalOperation struct {
	Body                  Spec
	FeedbackTriggerLabels []string
	Operator              TriggerOperator
}

func (o ConditionalOperation) operation() (ffi.Operation, error) {
	body, err := getOperation(o.Body)
	if err != nil {
		return ffi.Operation{}, err
	}
	return ffi.Conditional(body, o.FeedbackTriggerLabels, uint32(o.Operator))
}
