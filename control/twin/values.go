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

package twin

/*
#include <stdlib.h>
#include "qrace_twin.h"
*/
import "C"

import (
	"maps"
	"slices"
	"unsafe"

	"github.com/qrace-org/qrace-go/control/internal/input"
)

// cMemory is C memory that the values of a call are laid out in: a C struct may not point to Go
// memory. free frees all of it.
type cMemory struct {
	allocated []unsafe.Pointer
}

func (m *cMemory) allocate(size C.size_t) unsafe.Pointer {
	memory := C.calloc(1, size)
	m.allocated = append(m.allocated, memory)
	return memory
}

// newArray is an array of count zero values of a C type.
func newArray[T any](m *cMemory, count int) []T {
	var value T
	return unsafe.Slice((*T)(m.allocate(C.size_t(max(count, 1))*C.size_t(unsafe.Sizeof(value)))), count)
}

func (m *cMemory) text(name, value string) (*C.char, error) {
	text, err := newText(name, value)
	if err == nil {
		m.allocated = append(m.allocated, unsafe.Pointer(text))
	}
	return text, err
}

// double, uint64 and the like copy a number that may be left out: null if it is.
func (m *cMemory) double(value *float64) *C.double {
	if value == nil {
		return nil
	}
	number := (*C.double)(m.allocate(C.sizeof_double))
	*number = C.double(*value)
	return number
}

func (m *cMemory) uint64(value *uint64) *C.uint64_t {
	if value == nil {
		return nil
	}
	number := (*C.uint64_t)(m.allocate(C.sizeof_uint64_t))
	*number = C.uint64_t(*value)
	return number
}

func (m *cMemory) uint32(value *uint32) *C.uint32_t {
	if value == nil {
		return nil
	}
	number := (*C.uint32_t)(m.allocate(C.sizeof_uint32_t))
	*number = C.uint32_t(*value)
	return number
}

func (m *cMemory) bool(value *bool) *C.bool {
	if value == nil {
		return nil
	}
	flag := (*C.bool)(m.allocate(C.sizeof_bool))
	*flag = C.bool(*value)
	return flag
}

func (m *cMemory) free() {
	for _, memory := range m.allocated {
		C.free(memory)
	}
}

// newChip has the library make and check a chip. Free it with qrace_twin_chip_free.
func newChip(chip Chip) (*C.QraceTwinChip, error) {
	memory := &cMemory{}
	defer memory.free()
	values, err := memory.chip(chip)
	if err != nil {
		return nil, err
	}
	var made *C.QraceTwinChip
	err = call(func() C.QraceTwinStatus { return C.qrace_twin_chip_new(values, &made) })
	return made, err
}

// newWiring has the library make and check a wiring. Free it with qrace_twin_wiring_free.
func newWiring(wiring Wiring) (*C.QraceTwinWiring, error) {
	memory := &cMemory{}
	defer memory.free()
	values, err := memory.wiring(wiring)
	if err != nil {
		return nil, err
	}
	var made *C.QraceTwinWiring
	err = call(func() C.QraceTwinStatus { return C.qrace_twin_wiring_new(values, &made) })
	return made, err
}

// freeChip and freeWiring are what the tests, which cannot call C, free with.
func freeChip(chip *C.QraceTwinChip) {
	C.qrace_twin_chip_free(chip)
}

func freeWiring(wiring *C.QraceTwinWiring) {
	C.qrace_twin_wiring_free(wiring)
}

// chip lays out the values of a chip, its names in order so that what is refused is the same
// each time.
func (m *cMemory) chip(chip Chip) (*C.QraceTwinChipValues, error) {
	values := (*C.QraceTwinChipValues)(m.allocate(C.sizeof_QraceTwinChipValues))
	transmons, err := m.transmons(chip.Transmons)
	if err != nil {
		return nil, err
	}
	resonators, err := m.resonators(chip.Resonators)
	if err != nil {
		return nil, err
	}
	couplers, err := m.couplers(chip.Couplers)
	if err != nil {
		return nil, err
	}
	values.transmons, values.transmon_count = unsafe.SliceData(transmons), C.size_t(len(transmons))
	values.resonators, values.resonator_count = unsafe.SliceData(resonators), C.size_t(len(resonators))
	values.couplers, values.coupler_count = unsafe.SliceData(couplers), C.size_t(len(couplers))
	values.static_zz = m.bool(chip.StaticZZ)
	values.noise_seed = m.uint64(chip.NoiseSeed)
	values.flux_phase_bins = m.uint32(chip.FluxPhaseBins)
	return values, nil
}

// transmons lays out transmons, in the order of their names.
func (m *cMemory) transmons(transmons map[string]Transmon) ([]C.QraceTwinTransmon, error) {
	written := newArray[C.QraceTwinTransmon](m, len(transmons))
	for index, name := range slices.Sorted(maps.Keys(transmons)) {
		var err error
		if written[index], err = m.transmon(name, transmons[name]); err != nil {
			return nil, err
		}
	}
	return written, nil
}

// transmon lays out one transmon.
func (m *cMemory) transmon(name string, transmon Transmon) (C.QraceTwinTransmon, error) {
	var direction C.QraceTwinPhaseDirection
	switch transmon.PhaseDirection {
	case "", PhaseBehind:
		direction = C.QRACE_TWIN_PHASE_BEHIND
	case PhaseAhead:
		direction = C.QRACE_TWIN_PHASE_AHEAD
	default:
		return C.QraceTwinTransmon{}, input.Invalid("the phase_direction of transmon %s is %q, and must be %q or %q",
			name, transmon.PhaseDirection, PhaseAhead, PhaseBehind)
	}
	cName, err := m.text("name", name)
	if err != nil {
		return C.QraceTwinTransmon{}, err
	}
	return C.QraceTwinTransmon{
		name:            cName,
		frequency:       C.double(transmon.Frequency),
		anharmonicity:   C.double(transmon.Anharmonicity),
		rabi_frequency:  C.double(transmon.RabiFrequency),
		t1:              C.double(transmon.T1),
		t2:              C.double(transmon.T2),
		phase_direction: uint32(direction),

		residual_population: C.double(transmon.ResidualPopulation),
		frequency_drift:     C.double(transmon.FrequencyDrift),
	}, nil
}

// resonators lays out resonators, in the order of their names.
func (m *cMemory) resonators(resonators map[string]Resonator) ([]C.QraceTwinResonator, error) {
	written := newArray[C.QraceTwinResonator](m, len(resonators))
	for index, name := range slices.Sorted(maps.Keys(resonators)) {
		resonator := resonators[name]
		cName, err := m.text("name", name)
		if err != nil {
			return nil, err
		}
		written[index] = C.QraceTwinResonator{
			name:               cName,
			frequency:          C.double(resonator.Frequency),
			dispersive_shift:   C.double(resonator.DispersiveShift),
			bare_frequency:     C.double(resonator.BareFrequency),
			critical_amplitude: C.double(resonator.CriticalAmplitude),
			internal_quality:   C.double(resonator.InternalQuality),
			coupling_quality:   C.double(resonator.CouplingQuality),
		}
	}
	return written, nil
}

// couplers lays out couplers, in the order of their names.
func (m *cMemory) couplers(couplers map[string]Coupler) ([]C.QraceTwinCoupler, error) {
	written := newArray[C.QraceTwinCoupler](m, len(couplers))
	for index, name := range slices.Sorted(maps.Keys(couplers)) {
		if err := m.coupler(&written[index], name, couplers[name]); err != nil {
			return nil, err
		}
	}
	return written, nil
}

// coupler writes a coupler where target points, in C memory.
func (m *cMemory) coupler(target *C.QraceTwinCoupler, name string, coupler Coupler) error {
	var err error
	if target.name, err = m.text("name", name); err != nil {
		return err
	}
	for side, transmon := range coupler.Transmons {
		if target.transmons[side], err = m.text("transmons", transmon); err != nil {
			return err
		}
	}
	target.max_frequency = C.double(coupler.MaxFrequency)
	target.asymmetry = C.double(coupler.Asymmetry)
	target.anharmonicity = C.double(coupler.Anharmonicity)
	target.couplings = [2]C.double{C.double(coupler.Couplings[0]), C.double(coupler.Couplings[1])}
	target.direct_coupling = C.double(coupler.DirectCoupling)
	target.t1 = m.double(coupler.T1)
	target.t2 = m.double(coupler.T2)
	target.flux_offset = C.double(coupler.FluxOffset)
	target.flux_per_current = C.double(coupler.FluxPerCurrent)
	target.flux_per_amplitude = C.double(coupler.FluxPerAmplitude)
	return nil
}

func (m *cMemory) connector(connector Connector) (C.QraceTwinConnector, error) {
	component, err := m.text("component", connector.Component)
	if err != nil {
		return C.QraceTwinConnector{}, err
	}
	return C.QraceTwinConnector{
		component: component,
		slot:      C.uint32_t(connector.Slot),
		index:     C.uint32_t(connector.Index),
		gain:      C.double(connector.Gain),
	}, nil
}

// wiring lays out the values of a wiring, as chip does those of a chip.
func (m *cMemory) wiring(wiring Wiring) (*C.QraceTwinWiringValues, error) {
	values := (*C.QraceTwinWiringValues)(m.allocate(C.sizeof_QraceTwinWiringValues))
	drives, err := m.drives(wiring.Drives)
	if err != nil {
		return nil, err
	}
	feedlines, err := m.feedlines(wiring.Feedlines)
	if err != nil {
		return nil, err
	}
	fluxes, err := m.fluxes(wiring.Fluxes)
	if err != nil {
		return nil, err
	}
	biases, err := m.biases(wiring.Biases)
	if err != nil {
		return nil, err
	}
	crosstalk, err := m.crosstalk(wiring.Crosstalk)
	if err != nil {
		return nil, err
	}
	synq, err := m.texts("synq", wiring.SYNQ)
	if err != nil {
		return nil, err
	}
	values.drives, values.drive_count = unsafe.SliceData(drives), C.size_t(len(drives))
	values.feedlines, values.feedline_count = unsafe.SliceData(feedlines), C.size_t(len(feedlines))
	values.fluxes, values.flux_count = unsafe.SliceData(fluxes), C.size_t(len(fluxes))
	values.biases, values.bias_count = unsafe.SliceData(biases), C.size_t(len(biases))
	values.crosstalk, values.crosstalk_count = unsafe.SliceData(crosstalk), C.size_t(len(crosstalk))
	values.synq, values.synq_count = unsafe.SliceData(synq), C.size_t(len(synq))
	return values, nil
}

// drives lays out drive lines, in the order of their transmons.
func (m *cMemory) drives(drives map[string]Connector) ([]C.QraceTwinDrive, error) {
	written := newArray[C.QraceTwinDrive](m, len(drives))
	for index, transmon := range slices.Sorted(maps.Keys(drives)) {
		var err error
		if written[index].transmon, err = m.text("transmon", transmon); err != nil {
			return nil, err
		}
		if written[index].connector, err = m.connector(drives[transmon]); err != nil {
			return nil, err
		}
	}
	return written, nil
}

// feedlines lays out feedlines, in their order.
func (m *cMemory) feedlines(feedlines []Feedline) ([]C.QraceTwinFeedline, error) {
	written := newArray[C.QraceTwinFeedline](m, len(feedlines))
	for index, line := range feedlines {
		target := &written[index]
		transmons, err := m.texts("transmons", line.Transmons)
		if err != nil {
			return nil, err
		}
		target.transmons, target.transmon_count = unsafe.SliceData(transmons), C.size_t(len(transmons))
		if target.source, err = m.connector(line.Source); err != nil {
			return nil, err
		}
		if target.sink, err = m.connector(line.Sink); err != nil {
			return nil, err
		}
		target.noise = C.double(line.Noise)
		target.delay = C.int64_t(line.Delay)
	}
	return written, nil
}

// fluxes lays out flux lines, in the order of their couplers.
func (m *cMemory) fluxes(fluxes map[string]FluxLine) ([]C.QraceTwinFluxLine, error) {
	written := newArray[C.QraceTwinFluxLine](m, len(fluxes))
	for index, coupler := range slices.Sorted(maps.Keys(fluxes)) {
		line := fluxes[coupler]
		var err error
		if written[index].coupler, err = m.text("coupler", coupler); err != nil {
			return nil, err
		}
		if written[index].port, err = m.connector(line.Port); err != nil {
			return nil, err
		}
		written[index].mixer_frequency = m.double(line.MixerFrequency)
	}
	return written, nil
}

// biases lays out bias lines, in the order of their couplers.
func (m *cMemory) biases(biases map[string]BiasLine) ([]C.QraceTwinBiasLine, error) {
	written := newArray[C.QraceTwinBiasLine](m, len(biases))
	for index, coupler := range slices.Sorted(maps.Keys(biases)) {
		line := biases[coupler]
		var err error
		if written[index].coupler, err = m.text("coupler", coupler); err != nil {
			return nil, err
		}
		if written[index].component, err = m.text("component", line.Component); err != nil {
			return nil, err
		}
		written[index].module = C.uint8_t(line.Module)
		written[index].dac = C.uint8_t(line.Dac)
		written[index].resistance = m.double(line.Resistance)
	}
	return written, nil
}

// crosstalk lays out crosstalk, in its order.
func (m *cMemory) crosstalk(crosstalk []Crosstalk) ([]C.QraceTwinCrosstalk, error) {
	written := newArray[C.QraceTwinCrosstalk](m, len(crosstalk))
	for index, value := range crosstalk {
		var err error
		if written[index].line, err = m.text("line", value.Line); err != nil {
			return nil, err
		}
		if written[index].transmon, err = m.text("transmon", value.Transmon); err != nil {
			return nil, err
		}
		written[index].gain = C.double(value.Gain)
		written[index].phase = C.double(value.Phase)
	}
	return written, nil
}

// texts copies strings to an array of C strings.
func (m *cMemory) texts(name string, values []string) ([]*C.char, error) {
	written := newArray[*C.char](m, len(values))
	for index, value := range values {
		var err error
		if written[index], err = m.text(name, value); err != nil {
			return nil, err
		}
	}
	return written, nil
}

// getChip copies the values of a chip of the library's, which point into it.
func getChip(chip *C.QraceTwinChip) (Chip, error) {
	var values C.QraceTwinChipValues
	if err := call(func() C.QraceTwinStatus { return C.qrace_twin_chip_get_values(chip, &values) }); err != nil {
		return Chip{}, err
	}
	copied := Chip{
		Transmons:     map[string]Transmon{},
		Resonators:    map[string]Resonator{},
		Couplers:      map[string]Coupler{},
		StaticZZ:      copyNumber[bool](values.static_zz),
		NoiseSeed:     copyNumber[uint64](values.noise_seed),
		FluxPhaseBins: copyNumber[uint32](values.flux_phase_bins),
	}
	for _, transmon := range unsafe.Slice(values.transmons, values.transmon_count) {
		copied.Transmons[C.GoString(transmon.name)] = getTransmon(transmon)
	}
	for _, resonator := range unsafe.Slice(values.resonators, values.resonator_count) {
		copied.Resonators[C.GoString(resonator.name)] = getResonator(resonator)
	}
	for _, coupler := range unsafe.Slice(values.couplers, values.coupler_count) {
		copied.Couplers[C.GoString(coupler.name)] = getCoupler(coupler)
	}
	return copied, nil
}

// getTransmon copies a transmon of the library's.
func getTransmon(transmon C.QraceTwinTransmon) Transmon {
	direction := PhaseBehind
	if transmon.phase_direction == C.QRACE_TWIN_PHASE_AHEAD {
		direction = PhaseAhead
	}
	return Transmon{
		Frequency:      float64(transmon.frequency),
		Anharmonicity:  float64(transmon.anharmonicity),
		RabiFrequency:  float64(transmon.rabi_frequency),
		T1:             float64(transmon.t1),
		T2:             float64(transmon.t2),
		PhaseDirection: direction,

		ResidualPopulation: float64(transmon.residual_population),
		FrequencyDrift:     float64(transmon.frequency_drift),
	}
}

// getResonator copies a resonator of the library's.
func getResonator(resonator C.QraceTwinResonator) Resonator {
	return Resonator{
		Frequency:         float64(resonator.frequency),
		DispersiveShift:   float64(resonator.dispersive_shift),
		BareFrequency:     float64(resonator.bare_frequency),
		CriticalAmplitude: float64(resonator.critical_amplitude),
		InternalQuality:   float64(resonator.internal_quality),
		CouplingQuality:   float64(resonator.coupling_quality),
	}
}

// getCoupler copies a coupler of the library's.
func getCoupler(coupler C.QraceTwinCoupler) Coupler {
	return Coupler{
		Transmons:        [2]string{C.GoString(coupler.transmons[0]), C.GoString(coupler.transmons[1])},
		MaxFrequency:     float64(coupler.max_frequency),
		Asymmetry:        float64(coupler.asymmetry),
		Anharmonicity:    float64(coupler.anharmonicity),
		Couplings:        [2]float64{float64(coupler.couplings[0]), float64(coupler.couplings[1])},
		DirectCoupling:   float64(coupler.direct_coupling),
		T1:               copyNumber[float64](coupler.t1),
		T2:               copyNumber[float64](coupler.t2),
		FluxOffset:       float64(coupler.flux_offset),
		FluxPerCurrent:   float64(coupler.flux_per_current),
		FluxPerAmplitude: float64(coupler.flux_per_amplitude),
	}
}

func getConnector(connector C.QraceTwinConnector) Connector {
	return Connector{
		Component: C.GoString(connector.component),
		Slot:      uint32(connector.slot),
		Index:     uint32(connector.index),
		Gain:      float64(connector.gain),
	}
}

// getWiring copies the values of a wiring of the library's, which point into it.
func getWiring(wiring *C.QraceTwinWiring) (Wiring, error) {
	var values C.QraceTwinWiringValues
	if err := call(func() C.QraceTwinStatus { return C.qrace_twin_wiring_get_values(wiring, &values) }); err != nil {
		return Wiring{}, err
	}
	copied := Wiring{
		Drives:    map[string]Connector{},
		Feedlines: []Feedline{},
		Fluxes:    map[string]FluxLine{},
		Biases:    map[string]BiasLine{},
	}
	for _, drive := range unsafe.Slice(values.drives, values.drive_count) {
		copied.Drives[C.GoString(drive.transmon)] = getConnector(drive.connector)
	}
	for _, line := range unsafe.Slice(values.feedlines, values.feedline_count) {
		copied.Feedlines = append(copied.Feedlines, getFeedline(line))
	}
	for _, line := range unsafe.Slice(values.fluxes, values.flux_count) {
		copied.Fluxes[C.GoString(line.coupler)] = FluxLine{
			Port:           getConnector(line.port),
			MixerFrequency: copyNumber[float64](line.mixer_frequency),
		}
	}
	for _, line := range unsafe.Slice(values.biases, values.bias_count) {
		copied.Biases[C.GoString(line.coupler)] = BiasLine{
			Component:  C.GoString(line.component),
			Module:     uint8(line.module),
			Dac:        uint8(line.dac),
			Resistance: copyNumber[float64](line.resistance),
		}
	}
	for _, value := range unsafe.Slice(values.crosstalk, values.crosstalk_count) {
		copied.Crosstalk = append(copied.Crosstalk, Crosstalk{
			Line:     C.GoString(value.line),
			Transmon: C.GoString(value.transmon),
			Gain:     float64(value.gain),
			Phase:    float64(value.phase),
		})
	}
	for _, cluster := range unsafe.Slice(values.synq, values.synq_count) {
		copied.SYNQ = append(copied.SYNQ, C.GoString(cluster))
	}
	return copied, nil
}

// getFeedline copies a feedline of the library's.
func getFeedline(line C.QraceTwinFeedline) Feedline {
	transmons := []string{}
	for _, transmon := range unsafe.Slice(line.transmons, line.transmon_count) {
		transmons = append(transmons, C.GoString(transmon))
	}
	return Feedline{
		Transmons: transmons,
		Source:    getConnector(line.source),
		Sink:      getConnector(line.sink),
		Noise:     float64(line.noise),
		Delay:     int64(line.delay),
	}
}

// copyNumber copies what a pointer of the library's points to into Go; nil stays nil. G and T
// are a Go type and the C type of the same size.
func copyNumber[G, T any](value *T) *G {
	if value == nil {
		return nil
	}
	number := *(*G)(unsafe.Pointer(value))
	return &number
}
