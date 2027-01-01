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

// Runs a circuit of two qubits on the twin of a chip, as docs/running-on-hardware.md explains. It reads the files of the
// chip from the folder that it is run in, as examples/data/twin is.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"time"

	"github.com/qrace-org/qrace-go/control/qblox"
	"github.com/qrace-org/qrace-go/control/schedule"
	"github.com/qrace-org/qrace-go/control/twin"
	qrace "github.com/qrace-org/qrace-go/sdk"
)

const (
	shots   = 500
	timeout = 10 * time.Second
)

func main() {
	circuit, err := qrace.NewQuantumCircuit(2, 2)
	if err != nil {
		log.Fatal(err)
	}
	circuit.H(0)
	circuit.CX(0, 1)
	circuit.Measure([]int{0, 1}, []int{0, 1})

	// 1. Fit the circuit to the device.
	fitted, err := fit(circuit)
	if err != nil {
		log.Fatal(err)
	}

	// 2. Compile its program for the cluster.
	instructions, err := compile(fitted)
	if err != nil {
		log.Fatal(err)
	}

	// 3. Run it. With a cluster, leave out the twin and connect to the address of the cluster.
	running, err := startTwin()
	if err != nil {
		log.Fatal(err)
	}
	defer running.Stop()
	addresses, err := running.Addresses()
	if err != nil {
		log.Fatal(err)
	}
	results, err := run(context.Background(), addresses.Cluster, instructions)
	if err != nil {
		log.Fatal(err)
	}

	// 4. Count what each bit was measured as, shot by shot.
	measured := map[string][]float64{}
	for bit, result := range results {
		if result.Protocol == qblox.ThresholdedIQIntegration {
			measured[bit] = result.Thresholded
		}
	}
	counts, err := qrace.GetCountsOfShots(fitted, measured)
	if err != nil {
		log.Fatal(err)
	}
	for _, value := range slices.Sorted(maps.Keys(counts)) {
		fmt.Printf("%s: %d\n", value, counts[value])
	}
}

func fit(circuit *qrace.QuantumCircuit) (*qrace.QuantumCircuit, error) {
	device, err := os.ReadFile("device.json")
	if err != nil {
		return nil, err
	}
	target, err := qrace.TargetFromDeviceConfig(string(device))
	if err != nil {
		return nil, err
	}
	fitted, err := qrace.Transpile(context.Background(), circuit, target, nil)
	if err != nil {
		return nil, err
	}
	return fitted.Circuit, nil
}

func compile(circuit *qrace.QuantumCircuit) (instructions qblox.ClusterInstructions, err error) {
	program, err := circuit.ToQASM()
	if err != nil {
		return instructions, err
	}
	device, err := schedule.ReadDeviceConfig("device.json")
	if err != nil {
		return instructions, err
	}
	hardware, err := qblox.ReadHardwareConfig("hardware.json")
	if err != nil {
		return instructions, err
	}
	compiled, err := qblox.CompileProgram(program, device, hardware, shots)
	return compiled.Clusters["cluster"], err
}

func startTwin() (*twin.Twin, error) {
	chip, chipErr := twin.ReadChip("chip.toml")
	wiring, wiringErr := twin.ReadWiring("wiring.toml")
	if err := errors.Join(chipErr, wiringErr); err != nil {
		return nil, err
	}
	return twin.Start(chip, wiring, twin.Options{})
}

func run(
	ctx context.Context, address string, instructions qblox.ClusterInstructions,
) (map[string]qblox.AcquisitionResult, error) {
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
