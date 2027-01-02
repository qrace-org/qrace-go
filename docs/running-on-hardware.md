<!-- Made from qrace-sdk/docs/src/running-on-hardware.md of qrace by its releases: change it there. -->

# Running on hardware

This page is for a program on the computer that has the instruments. A quantum computer behind a server is sent
[a job](running-on-a-backend.md).

A circuit is an OpenQASM 3 program, and [qrace-control](https://github.com/qrace-org/qrace/tree/v2027.1.9/qrace-control) runs one on a
Qblox cluster, or on its [twin](https://qrace-org.github.io/qrace/latest/control/reference/twin.html),
which simulates the chip and the instruments on this computer. Four steps take a circuit there and back.

In Go, where [qrace-control][qrace-control-go] is in the same module:

```go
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
```

[qrace-control-go]: control.md

The counts have the keys that [a simulation](https://qrace-org.github.io/qrace/latest/sdk/reference/simulator.html#counts) has, so the two are compared as they are.

[The example chip](../examples/data/twin) has two qubits, with its wiring, its device configuration and its hardware
configuration. On its twin, a Bell pair of 500 shots gives `00` and `11`, but for a few shots, in about a second.

- **Qubits are reset first.** A cluster repeats a program without resetting anything. `transpile` starts a circuit
  with a `reset` of the qubits it uses, unless [told not to](https://qrace-org.github.io/qrace/latest/sdk/reference/transpiler.html#options). Each needs its
  `reset.duration` in the device configuration.
- **Readout needs a threshold.** A measurement is a 0 or a 1 by `measure.acq_rotation` and `measure.acq_threshold`
  of the device configuration.
- **A cluster has limits a simulation has not.** qrace-control's reference says which programs it
  [does not run](https://qrace-org.github.io/qrace/latest/control/reference/openqasm.html).
