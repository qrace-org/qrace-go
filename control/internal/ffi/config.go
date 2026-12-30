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

// The library's QraceControlModuleParameter.
const (
	OutputAttenuation     uint32 = C.QRACE_CONTROL_OUTPUT_ATTENUATION
	InputAttenuation      uint32 = C.QRACE_CONTROL_INPUT_ATTENUATION
	InputGain             uint32 = C.QRACE_CONTROL_INPUT_GAIN
	DacOffset             uint32 = C.QRACE_CONTROL_DAC_OFFSET
	OutputAmplifierOffset uint32 = C.QRACE_CONTROL_OUTPUT_AMPLIFIER_OFFSET
	InputOffset           uint32 = C.QRACE_CONTROL_INPUT_OFFSET
	LoFrequency           uint32 = C.QRACE_CONTROL_LO_FREQUENCY
	LoEnabled             uint32 = C.QRACE_CONTROL_LO_ENABLED
)

func (c *QbloxCluster) SetModuleParameter(slot, parameter, index uint32, value float64) error {
	return call(func() C.QraceControlStatus {
		return C.qrace_control_qblox_set_module_parameter(
			c.handle, C.uint32_t(slot), C.enum_QraceControlModuleParameter(parameter), C.uint32_t(index), C.double(value),
		)
	})
}

func (c *QbloxCluster) GetModuleParameter(slot, parameter, index uint32) (float64, error) {
	var value C.double
	err := call(func() C.QraceControlStatus {
		return C.qrace_control_qblox_get_module_parameter(
			c.handle, C.uint32_t(slot), C.enum_QraceControlModuleParameter(parameter), C.uint32_t(index), &value,
		)
	})
	return float64(value), err
}

func (c *QbloxCluster) GetSequencerConfig(slot, sequencer uint32) (string, error) {
	return callForJSON(func(json **C.char) C.QraceControlStatus {
		return C.qrace_control_qblox_get_sequencer_config(c.handle, C.uint32_t(slot), C.uint32_t(sequencer), json)
	})
}

func (c *QbloxCluster) UpdateSequencerConfig(slot, sequencer uint32, changesJSON string) error {
	cChanges, textErr := newText("changesJSON", changesJSON)
	if textErr != nil {
		return textErr
	}
	defer C.free(unsafe.Pointer(cChanges))
	return call(func() C.QraceControlStatus {
		return C.qrace_control_qblox_update_sequencer_config(c.handle, C.uint32_t(slot), C.uint32_t(sequencer), cChanges)
	})
}

func (c *QbloxCluster) GetScopeConfig(slot uint32) (string, error) {
	return callForJSON(func(json **C.char) C.QraceControlStatus {
		return C.qrace_control_qblox_get_scope_config(c.handle, C.uint32_t(slot), json)
	})
}

func (c *QbloxCluster) UpdateScopeConfig(slot uint32, changesJSON string) error {
	cChanges, textErr := newText("changesJSON", changesJSON)
	if textErr != nil {
		return textErr
	}
	defer C.free(unsafe.Pointer(cChanges))
	return call(func() C.QraceControlStatus {
		return C.qrace_control_qblox_update_scope_config(c.handle, C.uint32_t(slot), cChanges)
	})
}

func (c *QbloxCluster) GetIOChannelConfig(slot, channel uint32) (string, error) {
	return callForJSON(func(json **C.char) C.QraceControlStatus {
		return C.qrace_control_qblox_get_io_channel_config(c.handle, C.uint32_t(slot), C.uint32_t(channel), json)
	})
}

func (c *QbloxCluster) UpdateIOChannelConfig(slot, channel uint32, changesJSON string) error {
	cChanges, textErr := newText("changesJSON", changesJSON)
	if textErr != nil {
		return textErr
	}
	defer C.free(unsafe.Pointer(cChanges))
	return call(func() C.QraceControlStatus {
		return C.qrace_control_qblox_update_io_channel_config(c.handle, C.uint32_t(slot), C.uint32_t(channel), cChanges)
	})
}

func (c *QbloxCluster) GetIOChannelScopeData(slot, channel uint32) (string, error) {
	return callForJSON(func(json **C.char) C.QraceControlStatus {
		return C.qrace_control_qblox_get_io_channel_scope_data(c.handle, C.uint32_t(slot), C.uint32_t(channel), json)
	})
}

func (c *QbloxCluster) SetChannelMap(slot, sequencer uint32, paths [2][]uint32) error {
	return setChannelMap(paths, func(channelMap *C.QraceControlChannelMap) C.QraceControlStatus {
		return C.qrace_control_qblox_set_channel_map(c.handle, C.uint32_t(slot), C.uint32_t(sequencer), channelMap)
	})
}

func (c *QbloxCluster) SetAcquisitionChannelMap(slot, sequencer uint32, paths [2][]uint32) error {
	return setChannelMap(paths, func(channelMap *C.QraceControlChannelMap) C.QraceControlStatus {
		return C.qrace_control_qblox_set_acquisition_channel_map(c.handle, C.uint32_t(slot), C.uint32_t(sequencer), channelMap)
	})
}

func setChannelMap(paths [2][]uint32, action func(channelMap *C.QraceControlChannelMap) C.QraceControlStatus) error {
	var memory arena
	defer memory.free()
	channelMap := C.QraceControlChannelMap{
		path0:        newCopy[C.uint32_t](&memory, paths[0]),
		path0_length: C.size_t(len(paths[0])),
		path1:        newCopy[C.uint32_t](&memory, paths[1]),
		path1_length: C.size_t(len(paths[1])),
	}
	return call(func() C.QraceControlStatus { return action(&channelMap) })
}

func (c *QbloxCluster) GetChannelMap(slot, sequencer uint32) ([2][]uint32, error) {
	return getChannelMap(func(channels **C.QraceControlChannels) C.QraceControlStatus {
		return C.qrace_control_qblox_get_channel_map(c.handle, C.uint32_t(slot), C.uint32_t(sequencer), channels)
	})
}

func (c *QbloxCluster) GetAcquisitionChannelMap(slot, sequencer uint32) ([2][]uint32, error) {
	return getChannelMap(func(channels **C.QraceControlChannels) C.QraceControlStatus {
		return C.qrace_control_qblox_get_acquisition_channel_map(c.handle, C.uint32_t(slot), C.uint32_t(sequencer), channels)
	})
}

// getChannelMap runs a call that writes a channel map, reads it and frees it.
func getChannelMap(action func(channels **C.QraceControlChannels) C.QraceControlStatus) ([2][]uint32, error) {
	var channels *C.QraceControlChannels
	if err := call(func() C.QraceControlStatus { return action(&channels) }); err != nil {
		return [2][]uint32{}, err
	}
	defer C.qrace_control_channels_free(channels)
	var channelMap C.QraceControlChannelMap
	if err := call(func() C.QraceControlStatus { return C.qrace_control_channels_get(channels, &channelMap) }); err != nil {
		return [2][]uint32{}, err
	}
	return [2][]uint32{
		getCopy[uint32](channelMap.path0, channelMap.path0_length),
		getCopy[uint32](channelMap.path1, channelMap.path1_length),
	}, nil
}
