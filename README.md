# qrace for Go

Quantum circuits as OpenQASM 3 programs: built with Qiskit's names, drawn, simulated and fitted to a device in Go,
with no Python.

```shell
go get github.com/qrace-org/qrace-go@v0.2701.0-rc.5
```

Go writes qrace's versions in its own way: `v0`, then two digits for the year and two for the release in it, then the
fix. So qrace 2027.1.0-rc.5 is `v0.2701.0-rc.5` there.

The module has four packages, or groups of them:

| Import | For |
| --- | --- |
| `github.com/qrace-org/qrace-go` | Circuits: this page and [its reference](https://qrace-org.github.io/qrace/latest/sdk/reference/go.html) |
| `…/qrace-go/control/qblox` and those beside it | [Pulses, and a simulated chip](https://qrace-org.github.io/qrace/latest/control/reference/go.html) |
| `…/qrace-go/tuner` | [Calibration](https://qrace-org.github.io/qrace/latest/tuner/reference/wrappers.html#go) |
| `…/qrace-go/cloud` | [All that a cloud can be asked](https://github.com/qrace-org/qrace/blob/main/qrace-cloud/bindings/go/README.md) |

```go
package main

import (
	"context"
	"fmt"
	"log"

	qrace "github.com/qrace-org/qrace-go"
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

It needs Go 1.24 or later with cgo and a C compiler, on Linux with glibc 2.34 or later (x86_64 or arm64) or on macOS
(arm64).

The sources are in [qrace's repository](https://github.com/qrace-org/qrace), from which each release writes this module.
Changes go there.
