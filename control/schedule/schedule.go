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

// Package schedule compiles schedules of gates and pulse-level operations to timed schedules.
package schedule

import (
	"github.com/qrace-org/qrace-go/control/internal/ffi"
)

// CompileToDevice compiles a schedule of gates and pulse-level operations to a timed
// schedule, which qblox.Compile takes.
//
// It fails with control.InvalidInput if the schedule cannot be compiled with the device
// configuration, or if either is the zero value, and with control.Unsupported if it needs
// what qrace-control does not do yet.
func CompileToDevice(schedule Schedule, deviceConfig DeviceConfig) (TimedSchedule, error) {
	timed, err := ffi.CompileToDevice(schedule.Document(), deviceConfig.Document())
	return TimedSchedule{timed}, err
}
