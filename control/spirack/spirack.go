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

// Package spirack sets and reads the currents and voltages of a Qblox SPI rack: what does
// not change while a schedule runs, such as the current that biases a qubit's flux.
package spirack

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/qrace-org/qrace-go/control/internal/ffi"
	"github.com/qrace-org/qrace-go/control/internal/input"
	"github.com/qrace-org/qrace-go/control/internal/turn"
)

// ModuleType is the kind of a module in a rack.
type ModuleType string

const (
	// S4g has four current sources.
	S4g ModuleType = "S4g"
	// D5a has sixteen voltage sources.
	D5a ModuleType = "D5a"
)

// Span is the range of a DAC. Its 18 bits are spread over the span, so a narrower span has
// finer steps. The names are those of qblox-instruments.
type Span string

const (
	// RangeMaxUni is 0 to 50 mA, on an S4g.
	RangeMaxUni Span = "range_max_uni"
	// RangeMaxBi is -50 to 50 mA, on an S4g.
	RangeMaxBi Span = "range_max_bi"
	// RangeMinBi is -25 to 25 mA, on an S4g.
	RangeMinBi Span = "range_min_bi"
	// Range4VUni is 0 to 4 V, on a D5a.
	Range4VUni Span = "range_4V_uni"
	// Range4VBi is -4 to 4 V, on a D5a.
	Range4VBi Span = "range_4V_bi"
	// Range8VUni is 0 to 8 V, on a D5a.
	Range8VUni Span = "range_8V_uni"
	// Range8VBi is -8 to 8 V, on a D5a.
	Range8VBi Span = "range_8V_bi"
	// Range2VBi is -2 to 2 V, on a D5a.
	Range2VBi Span = "range_2V_bi"
)

// The types and the spans as the library numbers them.
var (
	moduleTypes = [...]ModuleType{ffi.SpiS4g: S4g, ffi.SpiD5a: D5a}
	spans       = [...]Span{
		ffi.SpanMaxUni: RangeMaxUni, ffi.SpanMaxBi: RangeMaxBi, ffi.SpanMinBi: RangeMinBi,
		ffi.Span4VUni: Range4VUni, ffi.Span4VBi: Range4VBi,
		ffi.Span8VUni: Range8VUni, ffi.Span8VBi: Range8VBi, ffi.Span2VBi: Range2VBi,
	}
)

// Ramp is how a DAC goes to a new value in steps rather than at once.
type Ramp struct {
	// Rate is how fast the output changes, in amperes or volts a second.
	Rate float64
	// MaxStep is the most the output changes in one step, in amperes or volts.
	MaxStep float64
}

// SpiRack is an open connection to an SPI rack. It is safe for use by several goroutines:
// their calls are made one at a time.
//
// A rack does not know what modules it holds: name each with AddSpiModule before using it. A
// DAC is named by the address of its module and its number in it.
//
// Once the context of a call is done, the call returns its error instead of waiting for its turn, and
// one that ramps stops the ramp: the DAC stays at the step it is on. Any other call that has begun is
// done first, which takes the timeout of Connect at most.
type SpiRack struct {
	turn   turn.Turn
	handle *ffi.SpiRack
	// A ramp has the turn until it is done, so what tells of it has a lock of its own: one that
	// any number of goroutines may read-lock at once, and only Close locks for itself.
	controlMutex sync.RWMutex
	control      *ffi.RampControl
}

// Connect opens the serial port of a rack's controller, such as "/dev/ttyACM0" or "COM4", and
// unlocks the rack. timeout is how long the rack has to answer anything asked of it. A port
// that starts with "socket://", as "socket://127.0.0.1:5026" does, is the TCP socket of an
// emulated rack.
//
// It fails with control.Connection if the port cannot be opened, and with control.Timeout
// if nothing answers as a rack does. If ctx is done first, it returns the error of ctx.
func Connect(ctx context.Context, port string, timeout time.Duration) (*SpiRack, error) {
	return turn.Connect(ctx, func() (*SpiRack, error) { return connect(port, timeout) })
}

func connect(port string, timeout time.Duration) (*SpiRack, error) {
	handle, err := ffi.SpiRackConnect(port, turn.ToMilliseconds(timeout))
	if err != nil {
		return nil, err
	}
	control, err := handle.GetRampControl()
	if err != nil {
		handle.Close()
		return nil, err
	}
	return &SpiRack{turn: turn.New(), handle: handle, control: control}, nil
}

// Close closes the connection. What the rack outputs stays as it is. Closing twice does
// nothing.
func (r *SpiRack) Close() {
	// It fails only once its context is done, and this one never is.
	_ = r.turn.Take(context.Background())
	defer r.turn.Give()
	if r.handle != nil {
		r.handle.Close()
		r.handle = nil
	}
	r.controlMutex.Lock()
	defer r.controlMutex.Unlock()
	if r.control != nil {
		r.control.Free()
		r.control = nil
	}
}

// IsRamping reports whether a call that ramps is under way: a set of a DAC that has a ramp,
// or SetDacsZero.
func (r *SpiRack) IsRamping() bool {
	r.controlMutex.RLock()
	defer r.controlMutex.RUnlock()
	if r.control == nil {
		return false
	}
	isRamping, err := r.control.IsRamping()
	return err == nil && isRamping
}

// GetFirmwareVersion returns the firmware version of the controller.
func (r *SpiRack) GetFirmwareVersion(ctx context.Context) (string, error) {
	return query(ctx, r, func(handle *ffi.SpiRack) (string, error) { return handle.GetFirmwareVersion() })
}

// GetTemperature returns the temperature of the controller, in degrees Celsius.
func (r *SpiRack) GetTemperature(ctx context.Context) (float64, error) {
	return query(ctx, r, func(handle *ffi.SpiRack) (float64, error) { return handle.GetTemperature() })
}

// GetBatteryVoltages returns the positive and the negative battery voltage, in volts.
func (r *SpiRack) GetBatteryVoltages(ctx context.Context) (positive, negative float64, err error) {
	err = r.run(ctx, func(handle *ffi.SpiRack) error {
		positive, negative, err = handle.GetBatteryVoltages()
		return err
	})
	return positive, negative, err
}

// AddSpiModule says that the module at an address, 1 to 15, is of a type, and reads its DACs.
// Nothing they output changes. A type is S4g or D5a, in any case.
//
// The address is set by switches on the module. A rack cannot tell what is at an address, or
// whether anything is: this fails only if what answers is not what a module of the type could
// answer.
func (r *SpiRack) AddSpiModule(ctx context.Context, address uint8, moduleType ModuleType) error {
	for code, name := range moduleTypes {
		if strings.EqualFold(string(moduleType), string(name)) {
			return r.run(ctx, func(handle *ffi.SpiRack) error {
				return handle.AddSpiModule(address, ffi.SpiModuleType(code))
			})
		}
	}
	return input.Invalid("%q is not a module type; there are S4g and D5a", moduleType)
}

// GetModules returns the modules that were added, by address.
func (r *SpiRack) GetModules() (map[uint8]ModuleType, error) {
	added, err := query(context.Background(), r, func(handle *ffi.SpiRack) ([]ffi.SpiModule, error) { return handle.GetModules() })
	if err != nil {
		return nil, err
	}
	modules := make(map[uint8]ModuleType, len(added))
	for _, module := range added {
		if int(module.Type) >= len(moduleTypes) {
			return nil, input.Internal("the library returned the module type %d", module.Type)
		}
		modules[module.Address] = moduleTypes[module.Type]
	}
	return modules, nil
}

// SetCurrent sets the current a DAC of an S4g outputs, in amperes.
//
// The current must be within the span of the DAC. It becomes the nearest step of the span
// towards the bottom of the span. If the DAC has a ramp, this returns when the ramp is done.
func (r *SpiRack) SetCurrent(ctx context.Context, module, dac uint8, current float64) error {
	return r.runRamp(ctx, func(handle *ffi.SpiRack) error { return handle.SetCurrent(module, dac, current) })
}

// GetCurrent reads the current a DAC of an S4g outputs, in amperes.
func (r *SpiRack) GetCurrent(ctx context.Context, module, dac uint8) (float64, error) {
	return query(ctx, r, func(handle *ffi.SpiRack) (float64, error) { return handle.GetCurrent(module, dac) })
}

// AddCouplers adds the couplers of an SPI configuration, to set the current of each by its name.
//
// The configuration is the text of an spi_config.toml, which the tuner reads too. This adds the S4g
// that each coupler is on, unless it was added before, and sets the ramp of its DAC. Nothing that the
// rack outputs changes.
func (r *SpiRack) AddCouplers(ctx context.Context, spiConfig string) error {
	return r.run(ctx, func(handle *ffi.SpiRack) error { return handle.AddCouplers(spiConfig) })
}

// SetCouplerCurrent sets the current that biases a coupler, in amperes, as SetCurrent does.
//
// The current must be within the coupler's max_current, either way.
func (r *SpiRack) SetCouplerCurrent(ctx context.Context, coupler string, current float64) error {
	return r.runRamp(ctx, func(handle *ffi.SpiRack) error { return handle.SetCouplerCurrent(coupler, current) })
}

// GetCouplerCurrent reads the current that biases a coupler, in amperes.
func (r *SpiRack) GetCouplerCurrent(ctx context.Context, coupler string) (float64, error) {
	return query(ctx, r, func(handle *ffi.SpiRack) (float64, error) { return handle.GetCouplerCurrent(coupler) })
}

// SetVoltage sets the voltage a DAC of a D5a outputs, in volts.
//
// The voltage must be within the span of the DAC. It becomes the nearest step of the span. If
// the DAC has a ramp, this returns when the ramp is done.
func (r *SpiRack) SetVoltage(ctx context.Context, module, dac uint8, voltage float64) error {
	return r.runRamp(ctx, func(handle *ffi.SpiRack) error { return handle.SetVoltage(module, dac, voltage) })
}

// GetVoltage reads the voltage a DAC of a D5a outputs, in volts.
func (r *SpiRack) GetVoltage(ctx context.Context, module, dac uint8) (float64, error) {
	return query(ctx, r, func(handle *ffi.SpiRack) (float64, error) { return handle.GetVoltage(module, dac) })
}

// SetSpan changes the span of a DAC, keeping what it outputs: the span and the value change
// at the same moment, and the value moves by at most half a step of the new span. A span is
// one of the constants, in any case.
//
// It fails if the new span does not hold what the DAC outputs.
func (r *SpiRack) SetSpan(ctx context.Context, module, dac uint8, span Span) error {
	for code, name := range spans {
		if strings.EqualFold(string(span), string(name)) {
			return r.run(ctx, func(handle *ffi.SpiRack) error { return handle.SetSpan(module, dac, ffi.Span(code)) })
		}
	}
	return input.Invalid("%q is not a span; an S4g has range_max_uni, range_max_bi, range_min_bi and "+
		"a D5a has range_4V_uni, range_4V_bi, range_8V_uni, range_8V_bi, range_2V_bi", span)
}

// GetSpan reads the span of a DAC.
func (r *SpiRack) GetSpan(ctx context.Context, module, dac uint8) (Span, error) {
	code, err := query(ctx, r, func(handle *ffi.SpiRack) (ffi.Span, error) { return handle.GetSpan(module, dac) })
	if err != nil {
		return "", err
	}
	if int(code) >= len(spans) {
		return "", input.Internal("the library returned the span %d", code)
	}
	return spans[code], nil
}

// GetStepsize returns the smallest change a DAC makes in its span, in amperes or volts.
func (r *SpiRack) GetStepsize(ctx context.Context, module, dac uint8) (float64, error) {
	return query(ctx, r, func(handle *ffi.SpiRack) (float64, error) { return handle.GetStepsize(module, dac) })
}

// SetRamp makes a DAC go to each new value in steps, or at once for nil, which is how a DAC
// starts. The rate and the step of a ramp are above 0.
func (r *SpiRack) SetRamp(module, dac uint8, ramp *Ramp) error {
	return r.run(context.Background(), func(handle *ffi.SpiRack) error {
		if ramp == nil {
			return handle.ClearRamp(module, dac)
		}
		return handle.SetRamp(module, dac, ramp.Rate, ramp.MaxStep)
	})
}

// GetRamp returns the ramp of a DAC; nil if it goes to a new value at once.
func (r *SpiRack) GetRamp(module, dac uint8) (*Ramp, error) {
	var ramp *Ramp
	err := r.run(context.Background(), func(handle *ffi.SpiRack) error {
		rate, maxStep, err := handle.GetRamp(module, dac)
		// The rate of a ramp is above 0, so 0 is no ramp.
		if err == nil && rate != 0 {
			ramp = &Ramp{Rate: rate, MaxStep: maxStep}
		}
		return err
	})
	return ramp, err
}

// SetDacsZero sets every DAC of every module that was added to 0, each by its ramp if it has
// one.
func (r *SpiRack) SetDacsZero(ctx context.Context) error {
	return r.runRamp(ctx, func(handle *ffi.SpiRack) error { return handle.SetDacsZero() })
}

// runRamp runs a call that ramps, and stops the ramp once ctx is done.
func (r *SpiRack) runRamp(ctx context.Context, action func(handle *ffi.SpiRack) error) error {
	return r.run(ctx, func(handle *ffi.SpiRack) error {
		return turn.StopWhenDone(ctx, r.control.Stop, func() error { return action(handle) })
	})
}

func (r *SpiRack) run(ctx context.Context, action func(handle *ffi.SpiRack) error) error {
	if err := r.turn.Take(ctx); err != nil {
		return err
	}
	defer r.turn.Give()
	if r.handle == nil {
		return input.Invalid("the SPI rack is closed")
	}
	return action(r.handle)
}

// query runs a call that returns a value.
func query[T any](ctx context.Context, r *SpiRack, action func(handle *ffi.SpiRack) (T, error)) (T, error) {
	var result T
	err := r.run(ctx, func(handle *ffi.SpiRack) error {
		var err error
		result, err = action(handle)
		return err
	})
	return result, err
}
