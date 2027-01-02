# <img src="https://qrace-org.github.io/qrace/latest/logo.svg" width="40" align="absmiddle" alt=""> qrace for Go

[![Tests](https://github.com/qrace-org/qrace-go/actions/workflows/tests.yml/badge.svg?branch=main)](https://github.com/qrace-org/qrace-go/actions/workflows/tests.yml?query=branch%3Amain)
[![Go Reference](https://pkg.go.dev/badge/github.com/qrace-org/qrace-go.svg)](https://pkg.go.dev/github.com/qrace-org/qrace-go)
[![Release](https://img.shields.io/github/v/release/qrace-org/qrace-go)](https://github.com/qrace-org/qrace-go/releases)
[![License](https://img.shields.io/github/license/qrace-org/qrace-go)](./LICENSE)

Software for running a quantum computer, in Go: build and simulate circuits, play them on Qblox instruments or on a simulated
chip, and calibrate the chip. It needs no Python, and no quantum computer to try it.

## Install

```shell
go get github.com/qrace-org/qrace-go@v0.2701.9
```

It needs Go 1.24 or later with cgo and a C compiler, on Linux with glibc 2.34 or later (x86_64 or arm64) or on macOS
(arm64). The module holds its C libraries, so there is nothing else to install.

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"

	qrace "github.com/qrace-org/qrace-go/sdk"
)

func main() {
	circuit, err := qrace.NewQuantumCircuit(2, 2)
	if err != nil {
		log.Fatal(err)
	}
	circuit.H(0)
	circuit.CX(0, 1)
	circuit.Measure([]int{0, 1}, []int{0, 1})
	drawing, err := circuit.Draw(nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(drawing)

	options := &qrace.SimulationOptions{Shots: 1000}
	result, err := qrace.Simulate(context.Background(), circuit, options)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result.GetCounts())
}
```

## Packages

| Folder | For | Documentation |
| --- | --- | --- |
| [`sdk`](./sdk) | Circuits: built, drawn, simulated and sent to a quantum computer | [Circuits](./docs/circuits.md) |
| [`control`](./control) | Pulses: programs on Qblox instruments, or on a simulated chip | [Pulses](./docs/control.md) |
| [`tuner`](./tuner) | Calibration of qubits, readout and couplers | [Calibration](./docs/tuner.md) |

## Documentation

- [Tutorial](./docs/tutorial.md): five small quantum programs, for those who never wrote one
- [Running on a backend](./docs/running-on-a-backend.md): send a circuit to a quantum computer that others use too
- [Running on hardware](./docs/running-on-hardware.md): run a circuit on your own instruments, or on a simulated chip
- [Examples](./examples): programs to run and change
- [Changelog](./CHANGELOG.md)

What all languages have in common, such as the gates and the configuration files, is in
[the documentation of qrace](https://qrace-org.github.io/qrace/latest/).

## Examples

From a clone of this repository:

```shell
go run ./examples/bell
go run ./examples/tune_qubit
(cd examples/data/twin && go run ../../run_on_twin)
```

| Example | What it does |
| --- | --- |
| [`bell`](./examples/bell) | Entangles two qubits, and draws and simulates the circuit |
| [`run_on_twin`](./examples/run_on_twin) | Runs the same circuit on a simulated chip |
| [`tune_qubit`](./examples/tune_qubit) | Calibrates a qubit of a simulated chip |
| [`run_program`](./examples/run_program), [`run_schedule`](./examples/run_schedule), [`run_sequence`](./examples/run_sequence) | Run an OpenQASM 3 program, a schedule or a sequence on a Qblox cluster |
| [`set_spi_rack`](./examples/set_spi_rack), [`run_two_qubits`](./examples/run_two_qubits) | Set a Qblox SPI rack, by itself and for a program |

## Versions

They are those of [qrace](https://github.com/qrace-org/qrace), written as Go wants them: `v0`, then two digits for the year and two
for the release in it, then the fix. So qrace 2027.1.9 is `v0.2701.9`.

## Contributing

Issues and questions are welcome [here](https://github.com/qrace-org/qrace-go/issues).
[CONTRIBUTING.md](./CONTRIBUTING.md) says where a change to the code goes.

## License

[Apache License 2.0](./LICENSE). [NOTICE](./NOTICE) lists the software of others in the libraries, and
[CREDITS.md](./CREDITS.md) the people who made this.
