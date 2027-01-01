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

package qblox

import (
	"context"

	"github.com/qrace-org/qrace-go/control/internal/ffi"
	"github.com/qrace-org/qrace-go/control/internal/input"
)

// ModuleParameter is a setting of a module that is one number. The zero value is none, and is
// refused.
type ModuleParameter uint32

const (
	// OutputAttenuation is in decibels, a whole even number. RF modules only.
	OutputAttenuation = ModuleParameter(ffi.OutputAttenuation)
	// InputAttenuation is in decibels, a whole even number. RF readout modules only.
	InputAttenuation = ModuleParameter(ffi.InputAttenuation)
	// InputGain is in decibels, a whole number. Baseband readout modules only.
	InputGain = ModuleParameter(ffi.InputGain)
	// DacOffset is in volts, on a baseband module's output.
	DacOffset = ModuleParameter(ffi.DacOffset)
	// OutputAmplifierOffset is in millivolts, on one path of an RF module's output: index 0
	// and 1 are output 0.
	OutputAmplifierOffset = ModuleParameter(ffi.OutputAmplifierOffset)
	// InputOffset is in volts, on a readout module's input.
	InputOffset = ModuleParameter(ffi.InputOffset)
	// LoFrequency is in hertz, a whole number. RF modules only. A control module has
	// oscillator 0 for output 0 and 1 for output 1; a readout module has only oscillator 1.
	LoFrequency = ModuleParameter(ffi.LoFrequency)
	// LoEnabled is 1 if the local oscillator is on, else 0. RF modules only.
	LoEnabled = ModuleParameter(ffi.LoEnabled)
)

// ChannelMap is the outputs, or the inputs, a sequencer's paths are connected to: those of
// path 0 (I), then those of path 1 (Q). They are numbered as the module's converters are: on
// an RF module, output 0 is converters 0 and 1.
type ChannelMap [2][]uint32

// SetReferenceSource takes the 10 MHz reference from the cluster's own clock, or from its
// reference input.
func (c *Cluster) SetReferenceSource(ctx context.Context, isInternal bool) error {
	return c.run(ctx, func(handle *ffi.QbloxCluster) error { return handle.SetReferenceSource(isInternal) })
}

// check refuses a parameter that is none of the library's, which the library must not be given.
func (p ModuleParameter) check() error {
	if p < OutputAttenuation || p > LoEnabled {
		return input.Invalid("a module has no parameter %d", uint32(p))
	}
	return nil
}

// SetModuleParameter sets a setting of a module. The index says which output, input or
// oscillator of the module.
func (c *Cluster) SetModuleParameter(ctx context.Context, slot uint32, parameter ModuleParameter, index uint32, value float64) error {
	if err := parameter.check(); err != nil {
		return err
	}
	return c.run(ctx, func(handle *ffi.QbloxCluster) error {
		return handle.SetModuleParameter(slot, uint32(parameter), index, value)
	})
}

// GetModuleParameter reads a setting of a module.
func (c *Cluster) GetModuleParameter(ctx context.Context, slot uint32, parameter ModuleParameter, index uint32) (float64, error) {
	if err := parameter.check(); err != nil {
		return 0, err
	}
	var value float64
	err := c.run(ctx, func(handle *ffi.QbloxCluster) error {
		var err error
		value, err = handle.GetModuleParameter(slot, uint32(parameter), index)
		return err
	})
	return value, err
}

// GetSequencerConfig returns the whole configuration of a sequencer, as the cluster keeps it.
// Its attributes depend on the module and its firmware, so it is a map, as the changes to it
// are.
func (c *Cluster) GetSequencerConfig(ctx context.Context, slot, sequencer uint32) (map[string]any, error) {
	return query[map[string]any](ctx, c, func(handle *ffi.QbloxCluster) (string, error) {
		return handle.GetSequencerConfig(slot, sequencer)
	})
}

// UpdateSequencerConfig sets some values of a sequencer's configuration and leaves the rest as
// it is. Each key is a JSON pointer into the configuration, such as "/awg/0/nco/freq_hz", and
// its value is what to put there.
func (c *Cluster) UpdateSequencerConfig(ctx context.Context, slot, sequencer uint32, changes map[string]any) error {
	changesJSON, err := writeChanges(changes)
	if err != nil {
		return err
	}
	return c.run(ctx, func(handle *ffi.QbloxCluster) error {
		return handle.UpdateSequencerConfig(slot, sequencer, changesJSON)
	})
}

// GetChannelMap returns the outputs a sequencer's paths are connected to.
func (c *Cluster) GetChannelMap(ctx context.Context, slot, sequencer uint32) (ChannelMap, error) {
	return get(ctx, c, func(handle *ffi.QbloxCluster) (ChannelMap, error) {
		paths, err := handle.GetChannelMap(slot, sequencer)
		return ChannelMap(paths), err
	})
}

// SetChannelMap connects a sequencer's paths to the module's outputs; an empty map
// disconnects it.
func (c *Cluster) SetChannelMap(ctx context.Context, slot, sequencer uint32, channelMap ChannelMap) error {
	return c.run(ctx, func(handle *ffi.QbloxCluster) error {
		return handle.SetChannelMap(slot, sequencer, channelMap)
	})
}

// GetAcquisitionChannelMap returns the inputs a sequencer's acquisition paths are connected
// to. Readout modules only.
func (c *Cluster) GetAcquisitionChannelMap(ctx context.Context, slot, sequencer uint32) (ChannelMap, error) {
	return get(ctx, c, func(handle *ffi.QbloxCluster) (ChannelMap, error) {
		paths, err := handle.GetAcquisitionChannelMap(slot, sequencer)
		return ChannelMap(paths), err
	})
}

// SetAcquisitionChannelMap connects a sequencer's acquisition paths to the module's inputs.
// Readout modules only.
func (c *Cluster) SetAcquisitionChannelMap(ctx context.Context, slot, sequencer uint32, channelMap ChannelMap) error {
	return c.run(ctx, func(handle *ffi.QbloxCluster) error {
		return handle.SetAcquisitionChannelMap(slot, sequencer, channelMap)
	})
}

// GetScopeConfig returns the configuration of a readout module's scope, which records raw
// input.
func (c *Cluster) GetScopeConfig(ctx context.Context, slot uint32) (map[string]any, error) {
	return query[map[string]any](ctx, c, func(handle *ffi.QbloxCluster) (string, error) {
		return handle.GetScopeConfig(slot)
	})
}

// UpdateScopeConfig sets some values of a scope's configuration, as UpdateSequencerConfig does
// for a sequencer.
func (c *Cluster) UpdateScopeConfig(ctx context.Context, slot uint32, changes map[string]any) error {
	changesJSON, err := writeChanges(changes)
	if err != nil {
		return err
	}
	return c.run(ctx, func(handle *ffi.QbloxCluster) error { return handle.UpdateScopeConfig(slot, changesJSON) })
}

// GetIOChannelConfig returns the configuration of a channel of a QTM.
func (c *Cluster) GetIOChannelConfig(ctx context.Context, slot, channel uint32) (map[string]any, error) {
	return query[map[string]any](ctx, c, func(handle *ffi.QbloxCluster) (string, error) {
		return handle.GetIOChannelConfig(slot, channel)
	})
}

// UpdateIOChannelConfig sets some values of the configuration of a channel of a QTM and
// leaves the rest as it is. changes maps the name of a value, such as "out_mode", to what to
// set it to.
func (c *Cluster) UpdateIOChannelConfig(ctx context.Context, slot, channel uint32, changes map[string]any) error {
	changesJSON, err := writeChanges(changes)
	if err != nil {
		return err
	}
	return c.run(ctx, func(handle *ffi.QbloxCluster) error {
		return handle.UpdateIOChannelConfig(slot, channel, changesJSON)
	})
}

// GetIOChannelScopeData returns what the scope of a channel of a QTM recorded since it was
// last read: its level each nanosecond, or [kind, time] for each event, as the channel's
// "scope_mode" says.
func (c *Cluster) GetIOChannelScopeData(ctx context.Context, slot, channel uint32) ([]any, error) {
	return query[[]any](ctx, c, func(handle *ffi.QbloxCluster) (string, error) {
		return handle.GetIOChannelScopeData(slot, channel)
	})
}

// writeChanges writes changes to a configuration as JSON.
func writeChanges(changes map[string]any) (string, error) {
	// A nil map is no changes, where its JSON would be null.
	if changes == nil {
		return "{}", nil
	}
	return input.Marshal("changes", changes)
}
