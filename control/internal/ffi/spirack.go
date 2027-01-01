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
	"unsafe"
)

// SpiRack is an open handle. It is not safe for use by several goroutines at once.
type SpiRack struct {
	handle *C.QraceControlSpiRack
}

func SpiRackConnect(port string, timeoutMs uint32) (*SpiRack, error) {
	cPort, textErr := newText("port", port)
	if textErr != nil {
		return nil, textErr
	}
	defer C.free(unsafe.Pointer(cPort))
	rack := &SpiRack{}
	err := call(func() C.QraceControlStatus {
		return C.qrace_control_spi_rack_connect(cPort, C.uint32_t(timeoutMs), &rack.handle)
	})
	if err != nil {
		return nil, err
	}
	return rack, nil
}

// Close frees the handle. Closing twice does nothing.
func (r *SpiRack) Close() {
	C.qrace_control_spi_rack_close(r.handle)
	r.handle = nil
}

func (r *SpiRack) GetFirmwareVersion() (string, error) {
	return callForJSON(func(text **C.char) C.QraceControlStatus {
		return C.qrace_control_spi_rack_get_firmware_version(r.handle, text)
	})
}

func (r *SpiRack) GetTemperature() (float64, error) {
	var temperature C.double
	err := call(func() C.QraceControlStatus { return C.qrace_control_spi_rack_get_temperature(r.handle, &temperature) })
	return float64(temperature), err
}

func (r *SpiRack) GetBatteryVoltages() (float64, float64, error) {
	var positive, negative C.double
	err := call(func() C.QraceControlStatus {
		return C.qrace_control_spi_rack_get_battery_voltages(r.handle, &positive, &negative)
	})
	return float64(positive), float64(negative), err
}

// SpiModuleType is a QraceControlSpiModuleType.
type SpiModuleType uint32

const (
	SpiS4g SpiModuleType = C.QRACE_CONTROL_SPI_S4G
	SpiD5a SpiModuleType = C.QRACE_CONTROL_SPI_D5A
)

// Span is a QraceControlSpan.
type Span uint32

const (
	SpanMaxUni Span = C.QRACE_CONTROL_SPAN_MAX_UNI
	SpanMaxBi  Span = C.QRACE_CONTROL_SPAN_MAX_BI
	SpanMinBi  Span = C.QRACE_CONTROL_SPAN_MIN_BI
	Span4VUni  Span = C.QRACE_CONTROL_SPAN_4V_UNI
	Span4VBi   Span = C.QRACE_CONTROL_SPAN_4V_BI
	Span8VUni  Span = C.QRACE_CONTROL_SPAN_8V_UNI
	Span8VBi   Span = C.QRACE_CONTROL_SPAN_8V_BI
	Span2VBi   Span = C.QRACE_CONTROL_SPAN_2V_BI
)

// SpiModule is a module that was added to a rack, at its address.
type SpiModule struct {
	Address uint8
	Type    SpiModuleType
}

func (r *SpiRack) AddSpiModule(address uint8, moduleType SpiModuleType) error {
	return call(func() C.QraceControlStatus {
		return C.qrace_control_spi_rack_add_spi_module(r.handle, C.uint8_t(address), uint32(moduleType))
	})
}

// GetModules returns the modules that were added, in the order of their addresses.
func (r *SpiRack) GetModules() ([]SpiModule, error) {
	var added C.QraceControlSpiModules
	if err := call(func() C.QraceControlStatus { return C.qrace_control_spi_rack_get_modules(r.handle, &added) }); err != nil {
		return nil, err
	}
	modules := make([]SpiModule, added.count)
	for index := range modules {
		module := added.modules[index]
		modules[index] = SpiModule{Address: uint8(module.address), Type: SpiModuleType(module.module_type)}
	}
	return modules, nil
}

func (r *SpiRack) SetCurrent(module, dac uint8, current float64) error {
	return call(func() C.QraceControlStatus {
		return C.qrace_control_spi_rack_set_current(r.handle, C.uint8_t(module), C.uint8_t(dac), C.double(current))
	})
}

func (r *SpiRack) GetCurrent(module, dac uint8) (float64, error) {
	var current C.double
	err := call(func() C.QraceControlStatus {
		return C.qrace_control_spi_rack_get_current(r.handle, C.uint8_t(module), C.uint8_t(dac), &current)
	})
	return float64(current), err
}

func (r *SpiRack) AddCouplers(spiConfig string) error {
	text, textErr := newText("spi_config", spiConfig)
	if textErr != nil {
		return textErr
	}
	defer C.free(unsafe.Pointer(text))
	return call(func() C.QraceControlStatus { return C.qrace_control_spi_rack_add_couplers(r.handle, text) })
}

func (r *SpiRack) SetCouplerCurrent(coupler string, current float64) error {
	name, textErr := newText("coupler", coupler)
	if textErr != nil {
		return textErr
	}
	defer C.free(unsafe.Pointer(name))
	return call(func() C.QraceControlStatus {
		return C.qrace_control_spi_rack_set_coupler_current(r.handle, name, C.double(current))
	})
}

func (r *SpiRack) GetCouplerCurrent(coupler string) (float64, error) {
	name, textErr := newText("coupler", coupler)
	if textErr != nil {
		return 0, textErr
	}
	defer C.free(unsafe.Pointer(name))
	var current C.double
	err := call(func() C.QraceControlStatus {
		return C.qrace_control_spi_rack_get_coupler_current(r.handle, name, &current)
	})
	return float64(current), err
}

func (r *SpiRack) SetVoltage(module, dac uint8, voltage float64) error {
	return call(func() C.QraceControlStatus {
		return C.qrace_control_spi_rack_set_voltage(r.handle, C.uint8_t(module), C.uint8_t(dac), C.double(voltage))
	})
}

func (r *SpiRack) GetVoltage(module, dac uint8) (float64, error) {
	var voltage C.double
	err := call(func() C.QraceControlStatus {
		return C.qrace_control_spi_rack_get_voltage(r.handle, C.uint8_t(module), C.uint8_t(dac), &voltage)
	})
	return float64(voltage), err
}

func (r *SpiRack) SetSpan(module, dac uint8, span Span) error {
	return call(func() C.QraceControlStatus {
		return C.qrace_control_spi_rack_set_span(r.handle, C.uint8_t(module), C.uint8_t(dac), uint32(span))
	})
}

func (r *SpiRack) GetSpan(module, dac uint8) (Span, error) {
	var span uint32
	err := call(func() C.QraceControlStatus {
		return C.qrace_control_spi_rack_get_span(r.handle, C.uint8_t(module), C.uint8_t(dac), &span)
	})
	return Span(span), err
}

func (r *SpiRack) GetStepsize(module, dac uint8) (float64, error) {
	var stepsize C.double
	err := call(func() C.QraceControlStatus {
		return C.qrace_control_spi_rack_get_stepsize(r.handle, C.uint8_t(module), C.uint8_t(dac), &stepsize)
	})
	return float64(stepsize), err
}

func (r *SpiRack) SetRamp(module, dac uint8, rate, maxStep float64) error {
	return call(func() C.QraceControlStatus {
		return C.qrace_control_spi_rack_set_ramp(
			r.handle, C.uint8_t(module), C.uint8_t(dac), C.double(rate), C.double(maxStep),
		)
	})
}

func (r *SpiRack) ClearRamp(module, dac uint8) error {
	return call(func() C.QraceControlStatus {
		return C.qrace_control_spi_rack_clear_ramp(r.handle, C.uint8_t(module), C.uint8_t(dac))
	})
}

func (r *SpiRack) GetRamp(module, dac uint8) (float64, float64, error) {
	var rate, maxStep C.double
	err := call(func() C.QraceControlStatus {
		return C.qrace_control_spi_rack_get_ramp(r.handle, C.uint8_t(module), C.uint8_t(dac), &rate, &maxStep)
	})
	return float64(rate), float64(maxStep), err
}

func (r *SpiRack) SetDacsZero() error {
	return call(func() C.QraceControlStatus { return C.qrace_control_spi_rack_set_dacs_zero(r.handle) })
}

// GetRampControl is called while nothing else uses the rack.
func (r *SpiRack) GetRampControl() (*RampControl, error) {
	control := &RampControl{}
	err := call(func() C.QraceControlStatus {
		return C.qrace_control_spi_rack_get_ramp_control(r.handle, &control.handle)
	})
	if err != nil {
		return nil, err
	}
	return control, nil
}

// RampControl stops the ramps of a rack. It is safe for use by several goroutines at once,
// but for Free, which nothing else may run beside.
type RampControl struct {
	handle *C.QraceControlRampControl
}

func (c *RampControl) Stop() error {
	return call(func() C.QraceControlStatus { return C.qrace_control_ramp_control_stop(c.handle) })
}

func (c *RampControl) IsRamping() (bool, error) {
	var isRamping C.bool
	err := call(func() C.QraceControlStatus { return C.qrace_control_ramp_control_is_ramping(c.handle, &isRamping) })
	return bool(isRamping), err
}

// Free frees the handle. Freeing twice does nothing.
func (c *RampControl) Free() {
	C.qrace_control_ramp_control_free(c.handle)
	c.handle = nil
}
