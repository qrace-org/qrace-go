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
	"encoding/json"
	"unsafe"

	"github.com/qrace-org/qrace-go/control"
	"github.com/qrace-org/qrace-go/control/internal/input"
)

// PhaseDirection is where a drive's carrier goes by a positive phase shift.
type PhaseDirection string

const (
	// PhaseAhead is ahead, as Qblox documents.
	PhaseAhead PhaseDirection = "ahead"
	// PhaseBehind is behind, as the Rz of qblox-scheduler needs. It is the default.
	PhaseBehind PhaseDirection = "behind"
)

// ModuleType is the type of a module of a cluster.
type ModuleType string

// The types of module that a twin's cluster holds.
const (
	QCM   ModuleType = "qcm"
	QCMRF ModuleType = "qcm-rf"
	QRM   ModuleType = "qrm"
	QRMRF ModuleType = "qrm-rf"
	QTM   ModuleType = "qtm"
)

// Transmon is a fixed-frequency transmon, as it is, not as its calibration finds it.
type Transmon struct {
	// Frequency of the transition from |0> to |1>, in Hz.
	Frequency float64 `json:"frequency"`
	// Anharmonicity is the frequency of |1> to |2> less that of |0> to |1>, in Hz; below 0.
	Anharmonicity float64 `json:"anharmonicity"`
	// RabiFrequency is the Rabi frequency, in Hz, of a resonant drive of amplitude 1 at the chip.
	RabiFrequency float64 `json:"rabi_frequency"`
	// T1 is the relaxation time, in seconds.
	T1 float64 `json:"t1"`
	// T2 is the dephasing time, in seconds: at most twice T1.
	T2 float64 `json:"t2"`
	// PhaseDirection is where its drive's carrier goes by a positive phase shift; PhaseBehind if
	// left empty.
	PhaseDirection PhaseDirection `json:"phase_direction,omitempty"`
	// ResidualPopulation is the population of |1> that it relaxes to, as its bath excites it, from 0
	// up to 0.5.
	ResidualPopulation float64 `json:"residual_population,omitempty"`
	// FrequencyDrift is how far its frequency wanders, in Hz over the square root of a second the
	// chip plays.
	FrequencyDrift float64 `json:"frequency_drift,omitempty"`
}

// Resonator is a transmon's readout resonator, a hanger on its feedline.
type Resonator struct {
	// Frequency of its dip with its transmon in |0>, at a weak readout, in Hz.
	Frequency float64 `json:"frequency"`
	// DispersiveShift is the shift of its dip, in Hz, with its transmon in |1>; twice that in |2>.
	// It is not 0: a readout tells the states apart by it.
	DispersiveShift float64 `json:"dispersive_shift"`
	// BareFrequency of its dip at a readout too strong for the transmon to shift it, in Hz.
	BareFrequency float64 `json:"bare_frequency"`
	// CriticalAmplitude is the amplitude at the chip at which its dip is half way to its bare
	// frequency.
	CriticalAmplitude float64 `json:"critical_amplitude"`
	InternalQuality   float64 `json:"internal_quality"`
	CouplingQuality   float64 `json:"coupling_quality"`
}

// Coupler is a flux-tunable coupler: a transmon of a SQUID between two transmons.
type Coupler struct {
	// Transmons are the names of the two it couples.
	Transmons [2]string `json:"transmons"`
	// MaxFrequency of its transition from |0> to |1> at zero flux, in Hz.
	MaxFrequency float64 `json:"max_frequency"`
	// Asymmetry of its SQUID's junctions, from 0 to 1: the part of its Josephson energy left at
	// half a flux quantum; 0 for a symmetric SQUID.
	Asymmetry float64 `json:"asymmetry"`
	// Anharmonicity in Hz; below 0, as of a transmon.
	Anharmonicity float64 `json:"anharmonicity"`
	// Couplings are its exchange coupling to each of its transmons, in their order, in Hz;
	// neither is 0.
	Couplings [2]float64 `json:"couplings"`
	// DirectCoupling is the exchange coupling between its transmons themselves, in Hz.
	DirectCoupling float64 `json:"direct_coupling"`
	// T1 is its relaxation time, in seconds; nil if it does not decay.
	T1 *float64 `json:"t1"`
	// T2 is its dephasing time, in seconds; given with T1, and at most twice it.
	T2 *float64 `json:"t2"`
	// FluxOffset is its flux, in flux quanta, without a current or a pulse.
	FluxOffset float64 `json:"flux_offset"`
	// FluxPerCurrent is the flux, in flux quanta, of an ampere of DC current.
	FluxPerCurrent float64 `json:"flux_per_current"`
	// FluxPerAmplitude is the flux, in flux quanta, of an amplitude of 1 on its flux line at the
	// chip; not 0.
	FluxPerAmplitude float64 `json:"flux_per_amplitude"`
}

// Chip is a chip: its transmons and their resonators, by transmon name, and its couplers.
type Chip struct {
	Transmons  map[string]Transmon  `json:"transmons"`
	Resonators map[string]Resonator `json:"resonators"`
	Couplers   map[string]Coupler   `json:"couplers"`
	// StaticZZ is whether two driven transmons pick up the static ZZ of the parked coupler
	// between them; true if nil.
	StaticZZ *bool `json:"static_zz,omitempty"`
	// NoiseSeed seeds which level each reading finds and the noise on it, so that a run reads
	// the same each time; fresh for each twin if nil.
	NoiseSeed *uint64 `json:"noise_seed"`
	// FluxPhaseBins is how many bins a turn of a flux pulse's carrier phase is rounded to, from 4
	// to 2^20, so that the pulses of shots whose phases run on share what they play; nil leaves
	// them exact.
	FluxPhaseBins *uint32 `json:"flux_phase_bins"`
}

// Connector is an RF output or input of a module of a cluster, and the gain of the cable on it.
type Connector struct {
	// Component is the name of the cluster; not empty.
	Component string `json:"component"`
	// Slot is the module's slot, from 1.
	Slot  uint32 `json:"slot"`
	Index uint32 `json:"index"`
	// Gain of the cable in dB, attenuators and amplifiers together.
	Gain float64 `json:"gain"`
}

// Feedline is a readout feedline: the resonators hanging on it, and where it meets the cluster.
type Feedline struct {
	// Transmons are the names of those whose resonators hang on it; at least one.
	Transmons []string `json:"transmons"`
	// Source is the output that drives it, with its gain to the chip.
	Source Connector `json:"source"`
	// Sink is the input it reaches, with its gain from the chip.
	Sink Connector `json:"sink"`
	// Noise is the standard deviation of the I, and of the Q, that the input averages over a
	// microsecond, in full-scale units, before the module's attenuation; 0 or more.
	Noise float64 `json:"noise"`
	// Delay is the time of flight from its output to its input, in ns; 0 or more.
	Delay int64 `json:"delay"`
}

// FluxLine is a coupler's flux line: the output that drives it, through a mixer if the output
// is RF.
type FluxLine struct {
	Port Connector `json:"port"`
	// MixerFrequency is the frequency of the local oscillator that mixes an RF output down, in
	// Hz; nil for a baseband output.
	MixerFrequency *float64 `json:"mixer_frequency"`
}

// BiasLine is a coupler's DC bias: an output of a module of an SPI rack, whose current it takes.
type BiasLine struct {
	// Component is the name of the rack.
	Component string `json:"component"`
	// Module is the module's address in the rack, from 1 to 15.
	Module uint8 `json:"module"`
	// Dac is the output's index on the module.
	Dac uint8 `json:"dac"`
	// Resistance is the resistance, in ohms, that turns the voltage of a D5a into a current; nil
	// on an S4g, which drives a current.
	Resistance *float64 `json:"resistance"`
}

// Crosstalk is what a transmon's drive line plays that also reaches another transmon.
type Crosstalk struct {
	// Line is the transmon whose drive line it is.
	Line string `json:"line"`
	// Transmon is the transmon it also reaches.
	Transmon string `json:"transmon"`
	// Gain is its amplitude at that transmon, against the line's at its own.
	Gain float64 `json:"gain"`
	// Phase is how far its carrier is ahead there of the line's at its own, in degrees.
	Phase float64 `json:"phase"`
}

// Wiring is how the instruments are wired to the chip.
type Wiring struct {
	// Drives is the output that drives each transmon's drive line, by transmon name.
	Drives    map[string]Connector `json:"drives"`
	Feedlines []Feedline           `json:"feedlines"`
	// Fluxes is the flux line of each coupler, by coupler name.
	Fluxes map[string]FluxLine `json:"fluxes"`
	// Biases is the DC bias of each coupler, by coupler name.
	Biases map[string]BiasLine `json:"biases"`
	// Crosstalk is what drive lines play that reaches other transmons.
	Crosstalk []Crosstalk `json:"crosstalk,omitempty"`
	// SYNQ are the clusters that SYNQ cables join, and that share their reference, by name;
	// those play from one start.
	SYNQ []string `json:"synq,omitempty"`
}

// MarshalJSON writes a chip as a file of one holds it, which ParseChip reads: a map that is nil
// is empty, not null, which is what a Go value of one is not told apart from.
func (c Chip) MarshalJSON() ([]byte, error) {
	type plain Chip
	c.Transmons = getMap(c.Transmons)
	c.Resonators = getMap(c.Resonators)
	c.Couplers = getMap(c.Couplers)
	return json.Marshal(plain(c))
}

// MarshalJSON writes a wiring as a file of one holds it, as Chip.MarshalJSON writes a chip.
func (w Wiring) MarshalJSON() ([]byte, error) {
	type plain Wiring
	w.Drives = getMap(w.Drives)
	w.Fluxes = getMap(w.Fluxes)
	w.Biases = getMap(w.Biases)
	feedlines := make([]Feedline, len(w.Feedlines))
	for index, line := range w.Feedlines {
		if line.Transmons == nil {
			line.Transmons = []string{}
		}
		feedlines[index] = line
	}
	w.Feedlines = feedlines
	return json.Marshal(plain(w))
}

func getMap[V any](values map[string]V) map[string]V {
	if values == nil {
		return map[string]V{}
	}
	return values
}

// Validate refuses a chip that the library refuses: one with a value out of its range, such as a
// field left at 0 that cannot be 0, or whose names do not match. Start refuses it too.
func (c Chip) Validate() error {
	chip, err := newChip(c)
	if err == nil {
		C.qrace_twin_chip_free(chip)
	}
	return err
}

// Validate refuses a wiring that has a value out of its range, such as a slot left at 0. What it
// names that the chip and the cluster lack is refused when a twin is started.
func (w Wiring) Validate() error {
	wiring, err := newWiring(w)
	if err == nil {
		C.qrace_twin_wiring_free(wiring)
	}
	return err
}

// ParseChip reads a chip from text of a format. The text may hold no attribute that a Chip does
// not, and every value must be in its range.
func ParseChip(text string, format control.Format) (Chip, error) {
	chip, err := readChip(text, format)
	if err != nil {
		return Chip{}, err
	}
	defer C.qrace_twin_chip_free(chip)
	return getChip(chip)
}

// ParseWiring reads a wiring from text of a format, as ParseChip does a chip.
func ParseWiring(text string, format control.Format) (Wiring, error) {
	wiring, err := readWiring(text, format)
	if err != nil {
		return Wiring{}, err
	}
	defer C.qrace_twin_wiring_free(wiring)
	return getWiring(wiring)
}

// ReadChip reads a chip from a file of JSON, YAML or TOML, by its extension.
func ReadChip(path string) (Chip, error) {
	text, format, err := input.ReadFile(path)
	if err != nil {
		return Chip{}, err
	}
	return ParseChip(text, format)
}

// ReadWiring reads a wiring from a file of JSON, YAML or TOML, by its extension.
func ReadWiring(path string) (Wiring, error) {
	text, format, err := input.ReadFile(path)
	if err != nil {
		return Wiring{}, err
	}
	return ParseWiring(text, format)
}

func readChip(text string, format control.Format) (*C.QraceTwinChip, error) {
	var chip *C.QraceTwinChip
	err := withText(text, format, func(text *C.char, format C.QraceControlFormat) C.QraceTwinStatus {
		return C.qrace_twin_chip_read(text, format, &chip)
	})
	return chip, err
}

func readWiring(text string, format control.Format) (*C.QraceTwinWiring, error) {
	var wiring *C.QraceTwinWiring
	err := withText(text, format, func(text *C.char, format C.QraceControlFormat) C.QraceTwinStatus {
		return C.qrace_twin_wiring_read(text, format, &wiring)
	})
	return wiring, err
}

// withText runs a call that reads text of a format.
func withText(text string, format control.Format, action func(*C.char, C.QraceControlFormat) C.QraceTwinStatus) error {
	var cFormat C.QraceControlFormat
	switch format {
	case control.JSON:
		cFormat = C.QRACE_CONTROL_FORMAT_JSON
	case control.YAML:
		cFormat = C.QRACE_CONTROL_FORMAT_YAML
	case control.TOML:
		cFormat = C.QRACE_CONTROL_FORMAT_TOML
	default:
		return input.Invalid("the format is %d, and must be control.JSON, YAML or TOML", int(format))
	}
	cText, err := newText("text", text)
	if err != nil {
		return err
	}
	defer C.free(unsafe.Pointer(cText))
	return call(func() C.QraceTwinStatus { return action(cText, cFormat) })
}
