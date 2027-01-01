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

// Package qblox talks to Qblox clusters: upload sequences, run them, fetch what they acquired.
package qblox

import (
	"context"
	"time"

	"github.com/qrace-org/qrace-go/control/internal/ffi"
	"github.com/qrace-org/qrace-go/control/internal/input"
	"github.com/qrace-org/qrace-go/control/internal/turn"
)

// Cluster is an open connection to a cluster. It is safe for use by several goroutines; calls
// run one at a time.
//
// Once the context of a call is done, the call returns its error instead of waiting for its turn, and
// WaitDone and WaitForSequencer stop the run. Any other call that has begun is done first, which takes the
// timeout of Connect at most.
type Cluster struct {
	turn       turn.Turn
	handle     *ffi.QbloxCluster
	runControl *ffi.RunControl
}

// Connect connects to the cluster at address: a host, or a host:port (the port defaults to
// 5025). The timeout bounds the connection attempt and every later exchange with the cluster.
//
// It fails with control.Unsupported if the instrument is not a Qblox cluster qrace-control can
// drive, and with the error of ctx if that is done first. Close the cluster when done.
func Connect(ctx context.Context, address string, timeout time.Duration) (*Cluster, error) {
	return turn.Connect(ctx, func() (*Cluster, error) { return connect(address, timeout) })
}

func connect(address string, timeout time.Duration) (*Cluster, error) {
	handle, err := ffi.QbloxConnect(address, turn.ToMilliseconds(timeout))
	if err != nil {
		return nil, err
	}
	runControl, err := handle.GetRunControl()
	if err != nil {
		handle.Close()
		return nil, err
	}
	return &Cluster{turn: turn.New(), handle: handle, runControl: runControl}, nil
}

// Close closes the connection. Closing twice does nothing; any other call after it fails.
func (c *Cluster) Close() {
	// It fails only once its context is done, and this one never is.
	_ = c.turn.Take(context.Background())
	defer c.turn.Give()
	if c.handle != nil {
		c.handle.Close()
		c.runControl.Free()
		c.handle = nil
	}
}

// GetIdentity returns what the cluster said it is when it was connected to.
func (c *Cluster) GetIdentity() (Identity, error) {
	identity, err := get(context.Background(), c, (*ffi.QbloxCluster).GetIdentity)
	if err != nil {
		return Identity{}, err
	}
	return Identity{
		Manufacturer:    identity.Manufacturer,
		Model:           identity.Model,
		Serial:          identity.Serial,
		FirmwareVersion: identity.FirmwareVersion,
		ScpiVersion:     ScpiVersion{Major: identity.ScpiMajor, Minor: identity.ScpiMinor},
	}, nil
}

// GetModules returns the modules that were in the cluster when it was connected to, by slot.
func (c *Cluster) GetModules() (map[uint32]Module, error) {
	listed, err := get(context.Background(), c, (*ffi.QbloxCluster).GetModules)
	if err != nil {
		return nil, err
	}
	modules := make(map[uint32]Module, len(listed))
	for _, module := range listed {
		modules[module.Slot] = Module{Slot: module.Slot, Model: module.Model, IsRF: module.IsRF}
	}
	return modules, nil
}

// CheckErrorQueue empties the cluster's error queue, failing with control.Instrument if it
// held anything.
func (c *Cluster) CheckErrorQueue(ctx context.Context) error {
	return c.run(ctx, func(handle *ffi.QbloxCluster) error { return handle.CheckErrorQueue() })
}

// UploadSequence replaces the sequence of a sequencer: its program, waveforms, weights and
// acquisitions. It fails with control.InvalidInput for the zero Sequence.
func (c *Cluster) UploadSequence(ctx context.Context, slot, sequencer uint32, sequence Sequence) error {
	return c.run(ctx, func(handle *ffi.QbloxCluster) error {
		return handle.UploadSequence(slot, sequencer, sequence.handle)
	})
}

// ArmSequencer readies a sequencer to start. What it acquired before is kept until
// DeleteAcquisitionData.
func (c *Cluster) ArmSequencer(ctx context.Context, slot, sequencer uint32) error {
	return c.run(ctx, func(handle *ffi.QbloxCluster) error { return handle.ArmSequencer(slot, sequencer) })
}

// StartSequencer starts an armed sequencer.
func (c *Cluster) StartSequencer(ctx context.Context, slot, sequencer uint32) error {
	return c.run(ctx, func(handle *ffi.QbloxCluster) error { return handle.StartSequencer(slot, sequencer) })
}

// StopSequencer stops a sequencer.
func (c *Cluster) StopSequencer(ctx context.Context, slot, sequencer uint32) error {
	return c.run(ctx, func(handle *ffi.QbloxCluster) error { return handle.StopSequencer(slot, sequencer) })
}

// StartAllSequencers starts every armed sequencer of every module together.
func (c *Cluster) StartAllSequencers(ctx context.Context) error {
	return c.run(ctx, func(handle *ffi.QbloxCluster) error { return handle.StartAllSequencers() })
}

// StopAllSequencers stops every sequencer of every module, armed ones included.
func (c *Cluster) StopAllSequencers(ctx context.Context) error {
	return c.run(ctx, func(handle *ffi.QbloxCluster) error { return handle.StopAllSequencers() })
}

// DeleteAcquisitionData clears what a sequencer acquired, keeping its acquisitions.
func (c *Cluster) DeleteAcquisitionData(ctx context.Context, slot, sequencer uint32) error {
	return c.run(ctx, func(handle *ffi.QbloxCluster) error { return handle.DeleteAcquisitionData(slot, sequencer) })
}

// StoreScopeAcquisition moves the trace the module's scope recorded into an acquisition of a
// sequencer, where GetAcquisitions finds it.
func (c *Cluster) StoreScopeAcquisition(ctx context.Context, slot, sequencer uint32, name string) error {
	return c.run(ctx, func(handle *ffi.QbloxCluster) error {
		return handle.StoreScopeAcquisition(slot, sequencer, name)
	})
}

// GetSequencerStatus returns a sequencer's status, state and flags.
func (c *Cluster) GetSequencerStatus(ctx context.Context, slot, sequencer uint32) (SequencerStatus, error) {
	status, err := get(ctx, c, func(handle *ffi.QbloxCluster) (ffi.SequencerStatus, error) {
		return handle.GetSequencerStatus(slot, sequencer)
	})
	return newStatus(status), err
}

// WaitForSequencer waits until a sequencer is no longer running, and returns its status then.
// It fails with control.Timeout if the sequencer is still running after timeout. If ctx is done first, it
// stops every sequencer of the cluster and returns the error of ctx.
func (c *Cluster) WaitForSequencer(
	ctx context.Context, slot, sequencer uint32, timeout time.Duration,
) (SequencerStatus, error) {
	var status ffi.SequencerStatus
	err := c.run(ctx, func(handle *ffi.QbloxCluster) error {
		return turn.StopWhenDone(ctx, c.runControl.Stop, func() error {
			var err error
			status, err = handle.WaitForSequencer(slot, sequencer, turn.ToMilliseconds(timeout))
			return err
		})
	})
	return newStatus(status), err
}

// newStatus is a status as the library gave it.
func newStatus(status ffi.SequencerStatus) SequencerStatus {
	return SequencerStatus{
		Status:    SequencerStatuses(status.Status),
		State:     SequencerStates(status.State),
		ExitCode:  status.ExitCode,
		InfoFlags: status.InfoFlags,
		WarnFlags: status.WarnFlags,
		ErrFlags:  status.ErrFlags,
		Log:       status.Log,
	}
}

// GetAcquisitions fetches everything a sequencer acquired, by acquisition name.
func (c *Cluster) GetAcquisitions(ctx context.Context, slot, sequencer uint32) (map[string]Acquisition, error) {
	entries, err := get(ctx, c, func(handle *ffi.QbloxCluster) ([]ffi.Acquisition, error) {
		return handle.GetAcquisitions(slot, sequencer)
	})
	if err != nil {
		return nil, err
	}
	acquisitions := make(map[string]Acquisition, len(entries))
	for _, entry := range entries {
		acquisitions[entry.Name] = newAcquisition(entry)
	}
	return acquisitions, nil
}

// newAcquisition is an acquisition as the library gave it.
func newAcquisition(entry ffi.Acquisition) Acquisition {
	return Acquisition{
		Index: entry.Index,
		Acquisition: AcquisitionData{
			Scope: Scope{Path0: newScopePath(entry.ScopePath0), Path1: newScopePath(entry.ScopePath1)},
			Bins: Bins{
				Integration: Integration{Path0: entry.IntegrationPath0, Path1: entry.IntegrationPath1},
				Threshold:   entry.Threshold,
				AvgCnt:      entry.AvgCnt,
			},
		},
	}
}

// newScopePath is one path of a scope as the library gave it.
func newScopePath(path ffi.ScopePath) ScopePath {
	return ScopePath{Data: path.Data, IsOutOfRange: path.IsOutOfRange, AvgCnt: path.AvgCnt}
}

// Prepare sets the cluster up to run instructions: its settings, and each sequencer's program,
// waveforms, weights and acquisitions. It fails with control.InvalidInput if the cluster does
// not have the modules the instructions were compiled for.
func (c *Cluster) Prepare(ctx context.Context, instructions ClusterInstructions) error {
	return c.runInstructions(ctx, instructions, func(handle *ffi.QbloxCluster, document ffi.Document[ffi.ClusterInstructions]) error {
		return handle.Prepare(document)
	})
}

// Start starts the sequencers of prepared instructions together: Arm, then StartAllSequencers.
func (c *Cluster) Start(ctx context.Context, instructions ClusterInstructions) error {
	return c.runInstructions(ctx, instructions, func(handle *ffi.QbloxCluster, document ffi.Document[ffi.ClusterInstructions]) error {
		return handle.Start(document)
	})
}

// Arm arms the sequencers of prepared instructions, to be started by StartAllSequencers.
// Anything still running on the cluster is stopped first, and what the sequencers acquired
// before is cleared. Clusters joined by SYNQ play together when each is armed before any is
// started.
func (c *Cluster) Arm(ctx context.Context, instructions ClusterInstructions) error {
	return c.runInstructions(ctx, instructions, func(handle *ffi.QbloxCluster, document ffi.Document[ffi.ClusterInstructions]) error {
		return handle.Arm(document)
	})
}

// WaitDone waits until every sequencer of the instructions has stopped. It fails with
// control.Timeout if one is still running after timeout, and with control.Instrument if one
// stopped on an error. If ctx is done first, it stops every sequencer of the cluster and returns the
// error of ctx.
func (c *Cluster) WaitDone(ctx context.Context, instructions ClusterInstructions, timeout time.Duration) error {
	return c.runInstructions(ctx, instructions, func(handle *ffi.QbloxCluster, document ffi.Document[ffi.ClusterInstructions]) error {
		return turn.StopWhenDone(ctx, c.runControl.Stop, func() error {
			return handle.WaitDone(document, turn.ToMilliseconds(timeout))
		})
	})
}

// GetResults fetches what a run of the instructions measured, by acquisition label. Call it
// after WaitDone.
func (c *Cluster) GetResults(ctx context.Context, instructions ClusterInstructions) (map[string]AcquisitionResult, error) {
	var measured []ffi.Result
	err := c.runInstructions(ctx, instructions, func(handle *ffi.QbloxCluster, document ffi.Document[ffi.ClusterInstructions]) error {
		var err error
		measured, err = handle.GetResults(document)
		return err
	})
	if err != nil {
		return nil, err
	}
	results := make(map[string]AcquisitionResult, len(measured))
	for _, result := range measured {
		results[result.Label] = newResult(result)
	}
	return results, nil
}

// runInstructions runs a call that takes the library's instructions.
func (c *Cluster) runInstructions(
	ctx context.Context,
	instructions ClusterInstructions,
	action func(handle *ffi.QbloxCluster, document ffi.Document[ffi.ClusterInstructions]) error,
) error {
	return c.run(ctx, func(handle *ffi.QbloxCluster) error { return action(handle, instructions.document()) })
}

func (c *Cluster) run(ctx context.Context, action func(handle *ffi.QbloxCluster) error) error {
	if err := c.turn.Take(ctx); err != nil {
		return err
	}
	defer c.turn.Give()
	if c.handle == nil {
		return closedError()
	}
	return action(c.handle)
}

// get runs a call of the cluster that returns a value.
func get[T any](ctx context.Context, c *Cluster, action func(handle *ffi.QbloxCluster) (T, error)) (T, error) {
	var result T
	err := c.run(ctx, func(handle *ffi.QbloxCluster) error {
		var err error
		result, err = action(handle)
		return err
	})
	return result, err
}

// query runs a call that returns JSON and reads the JSON into a T. It is for what has no fixed
// shape: the configurations a cluster keeps, and the scope of a channel of a QTM.
func query[T any](ctx context.Context, c *Cluster, action func(handle *ffi.QbloxCluster) (string, error)) (T, error) {
	text, err := get(ctx, c, action)
	if err != nil {
		var none T
		return none, err
	}
	return input.Decode[T]([]byte(text))
}

func closedError() error {
	return input.Invalid("the cluster is closed")
}
