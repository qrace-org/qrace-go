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

// Sets the flux bias of each qubit on an SPI rack, then runs an OpenQASM 3 program on a
// cluster and counts what each bit measured.
//
//	go run ./examples/run_two_qubits 127.0.0.1:5025 /dev/ttys004 2 \
//	    examples/data/cluster/two_qubits.qasm \
//	    examples/data/cluster/two_qubits_device_config.json \
//	    examples/data/cluster/two_qubits_hardware_config.json 1.5e-3 -0.5e-3
//
// The arguments are the address of the cluster, the serial port of the rack, the address of
// its S4g module, the three files, and a current in amperes for each DAC of the module from 0
// up: the bias of the flux line of each qubit.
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
	"github.com/qrace-org/qrace-go/control/spirack"
)

const (
	clusterTimeout = 10 * time.Second
	rackTimeout    = time.Second
	shots          = 1024
	s4gDacCount    = 4
	usage          = "usage: run_two_qubits <cluster address> <rack port> <S4g address> " +
		"<program file> <device configuration file> <hardware configuration file> <current>..."
)

// A flux bias goes to its value at 10 mA a second, in steps of 0.1 mA.
var ramp = spirack.Ramp{Rate: 10e-3, MaxStep: 0.1e-3}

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
	if len(arguments) < 7 || len(arguments) > 6+s4gDacCount {
		return errors.New(usage)
	}
	address, port := arguments[0], arguments[1]
	module, err := strconv.ParseUint(arguments[2], 10, 8)
	if err != nil {
		return errors.New(usage)
	}
	currents := make([]float64, 0, s4gDacCount)
	for _, text := range arguments[6:] {
		current, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return errors.New(usage)
		}
		currents = append(currents, current)
	}
	// Compile first: a program that cannot run changes no bias.
	name, instructions, err := compileForCluster(arguments[3], arguments[4], arguments[5])
	if err != nil {
		return err
	}

	// Reach the cluster next: one that is not there changes no bias either.
	cluster, err := qblox.Connect(ctx, address, clusterTimeout)
	if err != nil {
		return err
	}
	defer cluster.Close()
	if err := setBiases(ctx, port, uint8(module), currents); err != nil {
		return err
	}

	fmt.Printf("%d shots on %s\n", shots, name)
	results, err := runOnCluster(ctx, cluster, instructions)
	if err != nil {
		return err
	}
	printBitCounts(results)
	return nil
}

// compileForCluster returns the name and the instructions of the one cluster the program uses.
func compileForCluster(programPath, devicePath, hardwarePath string) (string, qblox.ClusterInstructions, error) {
	var none qblox.ClusterInstructions
	program, err := os.ReadFile(programPath)
	if err != nil {
		return "", none, err
	}
	device, err := schedule.ReadDeviceConfig(devicePath)
	if err != nil {
		return "", none, err
	}
	hardware, err := qblox.ReadHardwareConfig(hardwarePath)
	if err != nil {
		return "", none, err
	}
	compiled, err := qblox.CompileProgram(string(program), device, hardware, shots)
	if err != nil {
		return "", none, err
	}
	if len(compiled.Clusters) != 1 {
		return "", none, errors.New("this example runs a program that uses exactly one cluster")
	}
	name := slices.Collect(maps.Keys(compiled.Clusters))[0]
	return name, compiled.Clusters[name], nil
}

// runOnCluster runs the instructions, and returns what each label measured.
func runOnCluster(
	ctx context.Context,
	cluster *qblox.Cluster, instructions qblox.ClusterInstructions,
) (map[string]qblox.AcquisitionResult, error) {
	if err := cluster.Prepare(ctx, instructions); err != nil {
		return nil, err
	}
	if err := cluster.Start(ctx, instructions); err != nil {
		return nil, err
	}
	if err := cluster.WaitDone(ctx, instructions, clusterTimeout); err != nil {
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

// setBiases ramps each DAC of an S4g to its current and prints what it reads back. If one
// cannot be set, those before it are ramped back to what they were.
func setBiases(ctx context.Context, port string, module uint8, currents []float64) error {
	rack, err := spirack.Connect(ctx, port, rackTimeout)
	if err != nil {
		return err
	}
	defer rack.Close()
	if err := rack.AddSpiModule(ctx, module, spirack.S4g); err != nil {
		return err
	}
	previous := make([]float64, 0, len(currents))
	for index, current := range currents {
		dac := uint8(index)
		if err := rack.SetRamp(module, dac, &ramp); err != nil {
			return err
		}
		bias, err := rack.GetCurrent(ctx, module, dac)
		if err != nil {
			return err
		}
		previous = append(previous, bias)
		if err := rack.SetCurrent(ctx, module, dac, current); err != nil {
			// Also after Ctrl-C, which has ended the context.
			if restoreErr := restoreBiases(context.WithoutCancel(ctx), rack, module, previous); restoreErr != nil {
				return restoreErr
			}
			return err
		}
	}
	for index := range currents {
		bias, err := rack.GetCurrent(ctx, module, uint8(index))
		if err != nil {
			return err
		}
		fmt.Printf("flux bias %d: %v A\n", index, bias)
	}
	return nil
}

// restoreBiases ramps each DAC from 0 up back to its bias.
func restoreBiases(ctx context.Context, rack *spirack.SpiRack, module uint8, biases []float64) error {
	for index, bias := range biases {
		if err := rack.SetCurrent(ctx, module, uint8(index), bias); err != nil {
			return err
		}
	}
	return nil
}
