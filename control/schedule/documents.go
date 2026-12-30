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
	"fmt"

	"github.com/qrace-org/qrace-go/control"
	"github.com/qrace-org/qrace-go/control/internal/ffi"
)

// The documents of this package are held by the library, and checked where they are made, so
// that none that is wrong exists to be compiled: an attribute that a document does not have, one
// of the wrong type and one out of its range are control.InvalidInput. They cannot change. The
// zero value of each holds none, and is refused where one is wanted.
//
// They are the formats of qblox-scheduler, which have hundreds of attributes, so none is a struct
// for each of them. Text is made into one with the Parse function of its type, a file with Read,
// and a Go value that marshals to its JSON with New. Its JSON method and MarshalJSON write it as
// the library does; UnmarshalJSON reads and checks one.

type (
	deviceDocument   = ffi.Document[ffi.DeviceConfig]
	scheduleDocument = ffi.Document[ffi.Schedule]
	timedDocument    = ffi.Document[ffi.TimedSchedule]
)

// DeviceConfig is a qblox-scheduler device configuration.
type DeviceConfig struct{ deviceDocument }

// ParseDeviceConfig reads the text of a device configuration, control.JSON or control.YAML.
func ParseDeviceConfig(text string, format control.Format) (DeviceConfig, error) {
	document, err := ffi.Parse[ffi.DeviceConfig](text, format)
	return DeviceConfig{document}, err
}

// ReadDeviceConfig reads a device configuration from a file ending in .json, .yaml or .yml.
func ReadDeviceConfig(path string) (DeviceConfig, error) {
	document, err := ffi.Read[ffi.DeviceConfig](path)
	return DeviceConfig{document}, err
}

// SchedulingStrategy is whether a device schedules each operation as soon or as late as it can.
// 0 is ASAP.
type SchedulingStrategy uint32

const (
	ASAP SchedulingStrategy = iota
	ALAP
)

// NewDeviceConfig makes the configuration of a device of no qubits: one that compiles
// schedules of pulses and of the gates their own calibrations play, as a converted program's
// are. A strategy that is neither ASAP nor ALAP is control.InvalidInput.
func NewDeviceConfig(name string, strategy SchedulingStrategy) (DeviceConfig, error) {
	names := map[SchedulingStrategy]string{ASAP: "asap", ALAP: "alap"}
	strategyName, ok := names[strategy]
	if !ok {
		strategyName = fmt.Sprintf("strategy %d", strategy)
	}
	document, err := ffi.New[ffi.DeviceConfig](map[string]any{
		"name": name, "elements": map[string]any{}, "edges": map[string]any{},
		"scheduling_strategy": strategyName,
	})
	return DeviceConfig{document}, err
}

// Schedule is a schedule of gates and pulse-level operations: name, repetitions, clocks and
// operations.
type Schedule struct{ scheduleDocument }

// WithRepetitions is a copy of the schedule that is run repetitions times.
//
// It fails with control.InvalidInput if repetitions is 0, or the schedule is the zero value.
func (s Schedule) WithRepetitions(repetitions uint32) (Schedule, error) {
	repeated, err := ffi.ScheduleWithRepetitions(s.Document(), repetitions)
	if err != nil {
		return Schedule{}, err
	}
	return FromDocument(repeated), nil
}

// FromDocument is the schedule of a document the library holds, for the packages of qrace-control
// that make one; only they can name its type.
func FromDocument(document ffi.Document[ffi.Schedule]) Schedule {
	return Schedule{document}
}

// ParseSchedule reads the text of a schedule, control.JSON.
func ParseSchedule(text string, format control.Format) (Schedule, error) {
	document, err := ffi.Parse[ffi.Schedule](text, format)
	return Schedule{document}, err
}

// ReadSchedule reads a schedule from a file ending in .json.
func ReadSchedule(path string) (Schedule, error) {
	document, err := ffi.Read[ffi.Schedule](path)
	return Schedule{document}, err
}

// TimedSchedule is a schedule whose operations each have a time, the one a hardware
// configuration is compiled for.
type TimedSchedule struct{ timedDocument }

// ParseTimedSchedule reads the text of a timed schedule, control.JSON.
func ParseTimedSchedule(text string, format control.Format) (TimedSchedule, error) {
	document, err := ffi.Parse[ffi.TimedSchedule](text, format)
	return TimedSchedule{document}, err
}

// ReadTimedSchedule reads a timed schedule from a file ending in .json.
func ReadTimedSchedule(path string) (TimedSchedule, error) {
	document, err := ffi.Read[ffi.TimedSchedule](path)
	return TimedSchedule{document}, err
}
