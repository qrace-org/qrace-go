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
	"unsafe"
)

// QbloxCluster is an open handle. It is not safe for use by several goroutines at once.
type QbloxCluster struct {
	handle *C.QraceControlQbloxCluster
}

func QbloxConnect(address string, timeoutMs uint32) (*QbloxCluster, error) {
	cAddress, textErr := newText("address", address)
	if textErr != nil {
		return nil, textErr
	}
	defer C.free(unsafe.Pointer(cAddress))
	cluster := &QbloxCluster{}
	err := call(func() C.QraceControlStatus {
		return C.qrace_control_qblox_connect(cAddress, C.uint32_t(timeoutMs), &cluster.handle)
	})
	if err != nil {
		return nil, err
	}
	return cluster, nil
}

// Close frees the handle. Closing twice does nothing.
func (c *QbloxCluster) Close() {
	C.qrace_control_qblox_close(c.handle)
	c.handle = nil
}

// Identity is a cluster's answer to *IDN?. Serial and FirmwareVersion are empty if it did not
// report them.
type Identity struct {
	Manufacturer, Model, Serial, FirmwareVersion string
	ScpiMajor, ScpiMinor                         uint32
}

func (c *QbloxCluster) GetIdentity() (Identity, error) {
	var identity C.QraceControlIdentity
	if err := call(func() C.QraceControlStatus { return C.qrace_control_qblox_get_identity(c.handle, &identity) }); err != nil {
		return Identity{}, err
	}
	return Identity{
		Manufacturer:    C.GoString(identity.manufacturer),
		Model:           C.GoString(identity.model),
		Serial:          getString(identity.serial),
		FirmwareVersion: getString(identity.firmware_version),
		ScpiMajor:       uint32(identity.scpi_major),
		ScpiMinor:       uint32(identity.scpi_minor),
	}, nil
}

// Module is a module in one of a cluster's slots.
type Module struct {
	Slot  uint32
	Model string
	IsRF  bool
}

func (c *QbloxCluster) GetModules() ([]Module, error) {
	var count C.size_t
	if err := call(func() C.QraceControlStatus { return C.qrace_control_qblox_get_module_count(c.handle, &count) }); err != nil {
		return nil, err
	}
	modules := make([]Module, count)
	for index := range modules {
		var module C.QraceControlModule
		err := call(func() C.QraceControlStatus {
			return C.qrace_control_qblox_get_module(c.handle, C.size_t(index), &module)
		})
		if err != nil {
			return nil, err
		}
		modules[index] = Module{Slot: uint32(module.slot), Model: C.GoString(module.model), IsRF: bool(module.is_rf)}
	}
	return modules, nil
}

func (c *QbloxCluster) CheckErrorQueue() error {
	return call(func() C.QraceControlStatus { return C.qrace_control_qblox_check_error_queue(c.handle) })
}

func (c *QbloxCluster) SetReferenceSource(isInternal bool) error {
	return call(func() C.QraceControlStatus {
		return C.qrace_control_qblox_set_reference_source(c.handle, C.bool(isInternal))
	})
}

func (c *QbloxCluster) ArmSequencer(slot, sequencer uint32) error {
	return call(func() C.QraceControlStatus {
		return C.qrace_control_qblox_arm_sequencer(c.handle, C.uint32_t(slot), C.uint32_t(sequencer))
	})
}

func (c *QbloxCluster) StartSequencer(slot, sequencer uint32) error {
	return call(func() C.QraceControlStatus {
		return C.qrace_control_qblox_start_sequencer(c.handle, C.uint32_t(slot), C.uint32_t(sequencer))
	})
}

func (c *QbloxCluster) StopSequencer(slot, sequencer uint32) error {
	return call(func() C.QraceControlStatus {
		return C.qrace_control_qblox_stop_sequencer(c.handle, C.uint32_t(slot), C.uint32_t(sequencer))
	})
}

func (c *QbloxCluster) StartAllSequencers() error {
	return call(func() C.QraceControlStatus { return C.qrace_control_qblox_start_all_sequencers(c.handle) })
}

func (c *QbloxCluster) StopAllSequencers() error {
	return call(func() C.QraceControlStatus { return C.qrace_control_qblox_stop_all_sequencers(c.handle) })
}

// statuses and states are the names of the library's enums, as a cluster writes them.
var (
	statuses = map[C.QraceControlSequencerStatuses]string{
		C.QRACE_CONTROL_SEQUENCER_STATUS_OKAY:    "OKAY",
		C.QRACE_CONTROL_SEQUENCER_STATUS_WARNING: "WARNING",
		C.QRACE_CONTROL_SEQUENCER_STATUS_ERROR:   "ERROR",
	}
	states = map[C.QraceControlSequencerStates]string{
		C.QRACE_CONTROL_SEQUENCER_STATE_IDLE:       "IDLE",
		C.QRACE_CONTROL_SEQUENCER_STATE_ARMED:      "ARMED",
		C.QRACE_CONTROL_SEQUENCER_STATE_RUNNING:    "RUNNING",
		C.QRACE_CONTROL_SEQUENCER_STATE_Q1_STOPPED: "Q1_STOPPED",
		C.QRACE_CONTROL_SEQUENCER_STATE_STOPPED:    "STOPPED",
	}
)

// SequencerStatus is a sequencer's status, copied out of the library.
type SequencerStatus struct {
	Status, State                  string
	ExitCode                       int32
	InfoFlags, WarnFlags, ErrFlags []string
	Log                            string
}

func (c *QbloxCluster) GetSequencerStatus(slot, sequencer uint32) (SequencerStatus, error) {
	return getStatus(func(report **C.QraceControlSequencerReport) C.QraceControlStatus {
		return C.qrace_control_qblox_get_sequencer_status(c.handle, C.uint32_t(slot), C.uint32_t(sequencer), report)
	})
}

func (c *QbloxCluster) WaitForSequencer(slot, sequencer, timeoutMs uint32) (SequencerStatus, error) {
	return getStatus(func(report **C.QraceControlSequencerReport) C.QraceControlStatus {
		return C.qrace_control_qblox_wait_for_sequencer(
			c.handle, C.uint32_t(slot), C.uint32_t(sequencer), C.uint32_t(timeoutMs), report)
	})
}

func (c *QbloxCluster) Prepare(instructions Document[ClusterInstructions]) error {
	return c.runInstructions(instructions, func(cluster *C.QraceControlQbloxCluster, i *C.QraceControlClusterInstructions) C.QraceControlStatus {
		return C.qrace_control_qblox_prepare(cluster, i)
	})
}

func (c *QbloxCluster) Start(instructions Document[ClusterInstructions]) error {
	return c.runInstructions(instructions, func(cluster *C.QraceControlQbloxCluster, i *C.QraceControlClusterInstructions) C.QraceControlStatus {
		return C.qrace_control_qblox_start(cluster, i)
	})
}

func (c *QbloxCluster) Arm(instructions Document[ClusterInstructions]) error {
	return c.runInstructions(instructions, func(cluster *C.QraceControlQbloxCluster, i *C.QraceControlClusterInstructions) C.QraceControlStatus {
		return C.qrace_control_qblox_arm(cluster, i)
	})
}

func (c *QbloxCluster) WaitDone(instructions Document[ClusterInstructions], timeoutMs uint32) error {
	return c.runInstructions(instructions, func(cluster *C.QraceControlQbloxCluster, i *C.QraceControlClusterInstructions) C.QraceControlStatus {
		return C.qrace_control_qblox_wait_done(cluster, i, C.uint32_t(timeoutMs))
	})
}

// GetRunControl is called while nothing else uses the cluster.
func (c *QbloxCluster) GetRunControl() (*RunControl, error) {
	control := &RunControl{}
	err := call(func() C.QraceControlStatus {
		return C.qrace_control_qblox_get_run_control(c.handle, &control.handle)
	})
	if err != nil {
		return nil, err
	}
	return control, nil
}

// RunControl stops the run of a cluster. It is safe for use by several goroutines at once, but for
// Free, which nothing else may run beside.
type RunControl struct {
	handle *C.QraceControlRunControl
}

func (c *RunControl) Stop() error {
	return call(func() C.QraceControlStatus { return C.qrace_control_run_control_stop(c.handle) })
}

// Free frees the handle. Freeing twice does nothing.
func (c *RunControl) Free() {
	C.qrace_control_run_control_free(c.handle)
	c.handle = nil
}

// getStatus runs a call that writes a sequencer's report, reads it and frees it.
func getStatus(action func(report **C.QraceControlSequencerReport) C.QraceControlStatus) (SequencerStatus, error) {
	var report *C.QraceControlSequencerReport
	if err := call(func() C.QraceControlStatus { return action(&report) }); err != nil {
		return SequencerStatus{}, err
	}
	defer C.qrace_control_sequencer_report_free(report)
	var status C.QraceControlSequencerStatus
	if err := call(func() C.QraceControlStatus { return C.qrace_control_sequencer_report_get(report, &status) }); err != nil {
		return SequencerStatus{}, err
	}
	return SequencerStatus{
		Status:    statuses[C.QraceControlSequencerStatuses(status.status)],
		State:     states[C.QraceControlSequencerStates(status.state)],
		ExitCode:  int32(status.exit_code),
		InfoFlags: getStrings(status.info_flags, status.info_flag_count),
		WarnFlags: getStrings(status.warn_flags, status.warn_flag_count),
		ErrFlags:  getStrings(status.err_flags, status.err_flag_count),
		Log:       C.GoString(status.log),
	}, nil
}

// runInstructions runs a call of the cluster that takes a cluster's instructions.
func (c *QbloxCluster) runInstructions(
	instructions Document[ClusterInstructions],
	action func(cluster *C.QraceControlQbloxCluster, instructions *C.QraceControlClusterInstructions) C.QraceControlStatus,
) error {
	h, err := instructions.get()
	if err != nil {
		return err
	}
	defer runtime.KeepAlive(h)
	return call(func() C.QraceControlStatus { return action(c.handle, (*C.QraceControlClusterInstructions)(h.pointer)) })
}
