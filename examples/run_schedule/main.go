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

// Compiles a schedule for a cluster, runs it and prints what each acquisition measured.
//
//	go run ./examples/run_schedule 127.0.0.1:5025 \
//	    examples/data/cluster/schedule.json \
//	    examples/data/cluster/hardware_config.json
//
// The schedule is a timed schedule. With a device configuration as a last argument it is a
// schedule of gates:
//
//	go run ./examples/run_schedule 127.0.0.1:5025 \
//	    examples/data/cluster/gates.json \
//	    examples/data/cluster/hardware_config.json \
//	    examples/data/cluster/device_config.yaml
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/signal"
	"slices"
	"strings"
	"time"

	"github.com/qrace-org/qrace-go/control/qblox"
	"github.com/qrace-org/qrace-go/control/schedule"
)

const (
	timeout = 10 * time.Second
	usage   = "usage: run_schedule <address> <schedule file> <hardware configuration file> " +
		"[device configuration file]"
)

func main() {
	// Ctrl-C stops what the instruments do.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, arguments []string) error {
	if len(arguments) != 3 && len(arguments) != 4 {
		return errors.New(usage)
	}
	var timed schedule.TimedSchedule
	var err error
	if len(arguments) == 4 {
		if timed, err = compileGates(arguments[1], arguments[3]); err != nil {
			return err
		}
		if err := printOperations(timed); err != nil {
			return err
		}
	} else if timed, err = schedule.ReadTimedSchedule(arguments[1]); err != nil {
		return err
	}
	name, instructions, err := compileForCluster(timed, arguments[2])
	if err != nil {
		return err
	}
	if err := printSequencers(name, instructions); err != nil {
		return err
	}
	results, err := runOnCluster(ctx, arguments[0], instructions)
	if err != nil {
		return err
	}
	printValues(results)
	return nil
}

// compileGates compiles a schedule of gates for a device.
func compileGates(schedulePath, devicePath string) (schedule.TimedSchedule, error) {
	var none schedule.TimedSchedule
	gates, err := schedule.ReadSchedule(schedulePath)
	if err != nil {
		return none, err
	}
	device, err := schedule.ReadDeviceConfig(devicePath)
	if err != nil {
		return none, err
	}
	return schedule.CompileToDevice(gates, device)
}

// compileForCluster returns the name and the instructions of the one cluster the schedule
// uses.
func compileForCluster(timed schedule.TimedSchedule, configPath string) (string, qblox.ClusterInstructions, error) {
	var none qblox.ClusterInstructions
	config, err := qblox.ReadHardwareConfig(configPath)
	if err != nil {
		return "", none, err
	}
	compiled, err := qblox.Compile(timed, config)
	if err != nil {
		return "", none, err
	}
	if len(compiled.Clusters) != 1 {
		return "", none, errors.New("this example runs a schedule that uses exactly one cluster")
	}
	name := slices.Collect(maps.Keys(compiled.Clusters))[0]
	return name, compiled.Clusters[name], nil
}

// printSequencers prints where each sequencer plays, and how long its program is.
func printSequencers(name string, instructions qblox.ClusterInstructions) error {
	view, err := instructions.View()
	if err != nil {
		return err
	}
	for _, slot := range slices.Sorted(maps.Keys(view.Modules)) {
		sequencers := view.Modules[slot].Sequencers
		for _, index := range slices.Sorted(maps.Keys(sequencers)) {
			sequencer := sequencers[index]
			fmt.Printf("%s, slot %d, sequencer %d: %s on %s, %d lines of Q1ASM\n",
				name, slot, index, sequencer.Settings.Port, sequencer.Settings.Clock,
				len(strings.Split(strings.TrimRight(sequencer.Sequence.Program, "\n"), "\n")))
		}
	}
	return nil
}

// runOnCluster runs the instructions, and returns what each label measured.
func runOnCluster(ctx context.Context, address string, instructions qblox.ClusterInstructions) (map[string]qblox.AcquisitionResult, error) {
	cluster, err := qblox.Connect(ctx, address, timeout)
	if err != nil {
		return nil, err
	}
	defer cluster.Close()
	if err := cluster.Prepare(ctx, instructions); err != nil {
		return nil, err
	}
	if err := cluster.Start(ctx, instructions); err != nil {
		return nil, err
	}
	if err := cluster.WaitDone(ctx, instructions, timeout); err != nil {
		return nil, err
	}
	return cluster.GetResults(ctx, instructions)
}

// printValues prints what each label measured.
func printValues(results map[string]qblox.AcquisitionResult) {
	// A value nothing was acquired for is NaN.
	for _, label := range slices.Sorted(maps.Keys(results)) {
		if results[label].Protocol == qblox.ThresholdedIQIntegration {
			fmt.Printf("%s: %v\n", label, results[label].Thresholded)
		} else {
			fmt.Printf("%s: %v\n", label, results[label].IQ)
		}
	}
}

// printOperations prints each operation of a timed schedule with its time.
func printOperations(timed schedule.TimedSchedule) error {
	var fields struct {
		Operations []map[string]any `json:"operations"`
	}
	text, err := timed.JSON()
	if err != nil {
		return err
	}
	if err := json.Unmarshal([]byte(text), &fields); err != nil {
		return err
	}
	for _, operation := range fields.Operations {
		seconds, _ := operation["time"].(float64)
		delete(operation, "time")
		rest, err := json.Marshal(operation)
		if err != nil {
			return err
		}
		fmt.Printf("%12.1f ns  %s\n", seconds*1e9, rest)
	}
	return nil
}
