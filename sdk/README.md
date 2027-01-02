# qrace-sdk for Go

Quantum circuits as OpenQASM 3 programs: built with Qiskit's names, drawn, simulated and fitted to a device in Go,
with no Python.

> It is in the module of all components: `go get github.com/qrace-org/qrace-go@v0.2701.6`.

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

[The reference](https://qrace-org.github.io/qrace/latest/sdk/reference/go.html) has the rest.
