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

// Compiles an OpenQASM 3 program for a cluster, runs it and counts what each bit measured.
//
//	go run ./examples/run_program 127.0.0.1:5025 \
//	    examples/data/cluster/program.qasm \
//	    examples/data/cluster/device_config.yaml \
//	    examples/data/cluster/hardware_config.json 1024
//
// The last argument is how many times the program is run; 1024 if left out.
package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"time"

	"github.com/qrace-org/qrace-go/control/qblox"
	"github.com/qrace-org/qrace-go/control/schedule"
)

const (
	timeout      = 10 * time.Second
	defaultShots = 1024
	usage        = "usage: run_program <address> <program file> <device configuration file> " +
		"<hardware configuration file> [shots]"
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
	if len(arguments) != 4 && len(arguments) != 5 {
		return errors.New(usage)
	}
	shots := uint64(defaultShots)
	if len(arguments) == 5 {
		var err error
		if shots, err = strconv.ParseUint(arguments[4], 10, 32); err != nil {
			return errors.New(usage)
		}
	}
	compiled, err := compileProgram(arguments[1], arguments[2], arguments[3], uint32(shots))
	if err != nil {
		return err
	}
	name, instructions, err := getOnlyCluster(compiled)
	if err != nil {
		return err
	}
	fmt.Printf("%d shots on %s\n", shots, name)
	results, err := runOnCluster(ctx, arguments[0], instructions)
	if err != nil {
		return err
	}
	printBitCounts(results)
	return nil
}

// compileProgram reads the three files and compiles the program.
func compileProgram(programPath, devicePath, hardwarePath string, shots uint32) (qblox.CompiledInstructions, error) {
	var none qblox.CompiledInstructions
	program, err := os.ReadFile(programPath)
	if err != nil {
		return none, err
	}
	device, err := schedule.ReadDeviceConfig(devicePath)
	if err != nil {
		return none, err
	}
	hardware, err := qblox.ReadHardwareConfig(hardwarePath)
	if err != nil {
		return none, err
	}
	return qblox.CompileProgram(string(program), device, hardware, shots)
}

// getOnlyCluster returns the name and the instructions of the one cluster the program uses.
func getOnlyCluster(compiled qblox.CompiledInstructions) (string, qblox.ClusterInstructions, error) {
	if len(compiled.Clusters) != 1 {
		var none qblox.ClusterInstructions
		return "", none, errors.New("this example runs a program that uses exactly one cluster")
	}
	name := slices.Collect(maps.Keys(compiled.Clusters))[0]
	return name, compiled.Clusters[name], nil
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

// printBitCounts prints how often each bit was measured as 0 and as 1.
func printBitCounts(results map[string]qblox.AcquisitionResult) {
	for _, label := range slices.Sorted(maps.Keys(results)) {
		result := results[label]
		if result.Protocol != qblox.ThresholdedIQIntegration {
			fmt.Printf("%s: not a bit\n", label)
			continue
		}
		// A bit is 0 or 1 in each shot; a shot nothing was acquired in is NaN.
		zeros, ones := 0, 0
		for _, value := range result.Thresholded {
			switch value {
			case 0:
				zeros++
			case 1:
				ones++
			}
		}
		missing := len(result.Thresholded) - zeros - ones
		fmt.Printf("%s: %d zeros, %d ones, %d not measured\n", label, zeros, ones, missing)
	}
}
