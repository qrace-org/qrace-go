<!-- Made from qrace-sdk/docs/src/reference/go.md of qrace by its releases: change it there. -->

# Circuits

The package builds, draws and simulates circuits in Go, and fits them to a device. Its names are Qiskit's in Go's
casing: `measure_all` is `MeasureAll`.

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

The program with a seed is the example [`bell`](../examples/bell/main.go).

## Install

It needs Go 1.24 or later with cgo and a C compiler, on Linux with glibc 2.34 or later (x86_64 or arm64), as RHEL 9
has, or on macOS (arm64).

`go get` fetches it, with [control](control.md) and
[tuner](tuner.md), which are packages of the same module:

```bash
go mod init program
go get github.com/qrace-org/qrace-go@v0.2701.9
```

Go writes qrace's versions in its own way: `v0`, then two digits for the year and two for the release in it, then the
fix. So qrace 2027.1.9 is `v0.2701.9` there.

## Where a program finds the library

A program looks for the library in the folder that the package was in when the program was built, so it runs where it
was built with nothing to set. `go mod vendor` copies the library too.

To take a program to another computer, put the library beside it. It is in the folder of the module, which
`go list -m -f '{{.Dir}}' github.com/qrace-org/qrace-go` prints: the file in `sdk/internal/native` whose name ends in
the system, as `libqrace_ffi_linux_amd64.so`. Those of the other packages are in `tuner/internal/native`,
`control/internal/native/control` and `control/internal/native/twin`. On macOS, the program has to be built to look there:

```shell
go build -ldflags '-extldflags=-Wl,-rpath,@executable_path'
```

## Circuits

[Circuits](https://qrace-org.github.io/qrace/latest/sdk/reference/circuit.html) says what each method does. In Go they are:

| | |
|---|---|
| `NewQuantumCircuit(numQubits, numClbits)` | |
| `QuantumCircuitFromQASM(text)`, `QuantumCircuitFromQASMFile(path)` | The circuit a program is |
| `H`, `X`, `Y`, `Z`, `S`, `Sdg`, `T`, `Tdg`, `SX`, `ID`, `P`, `RX`, `RY`, `RZ`, `U`, `CX`, `CY`, `CZ`, `CH`, `CP`, `CRX`, `CRY`, `CRZ`, `CU`, `Swap`, `CCX`, `CSwap` | The gates, with [Qiskit's order of arguments](https://qrace-org.github.io/qrace/latest/sdk/reference/circuit.html#gates): `RZ(phi, qubit)` |
| `Append(name, angles, qubits)` | A gate by its name. The angles are `nil` for a gate without any |
| `Measure(qubits, clbits)` | A list of qubits into a list of bits. Go has one method a name, so one qubit is a list too |
| `MeasureAll()`, `Reset(qubit)` | |
| `Barrier(0, 1)`, `Barrier()` | On these qubits, or on all of them |
| `Delay(duration, qubits, "ns")` | A list of qubits, or `nil` for all, and `"ns"`, `"us"`, `"ms"` or `"s"` |
| `AddQuantumRegister(2, "a")`, `AddClassicalRegister(2, "b")` | |
| `NumQubits()`, `NumClbits()`, `QRegs()`, `CRegs()`, `Parameters()` | |
| `Copy()` | A circuit that changes apart from this one |
| `AppendExpressions("rx", []string{"2 * theta"}, []int{0})` | A gate whose angles are the text of expressions with [parameters in it](https://qrace-org.github.io/qrace/latest/sdk/reference/circuit.html#parameters) |
| `AssignParameters(values)` | A new circuit, with the values of a map |
| `Compose(other, qubits, clbits)`, `Inverse()`, `Control(numCtrlQubits)`, `Power(exponent)` | A new circuit, [made of others](https://qrace-org.github.io/qrace/latest/sdk/reference/circuit.html#circuits-of-circuits). The lists may be `nil` |
| `Depth()`, `Size()`, `ToQASM()` | |
| `CountOps()` | A map of names and numbers |
| `Instructions()` | [What the circuit does](https://qrace-org.github.io/qrace/latest/sdk/reference/evaluation.html#instructions), each gate, measurement and wait: its `Name`, `Params`, `Qubits` and `Clbits`, and for an `if_else` a `Condition`, an `IfBlock` and an `ElseBlock` |
| `Draw(nil)`, `Draw(&DrawOptions{Fold: 100})` | The circuit as [text](https://qrace-org.github.io/qrace/latest/sdk/reference/drawing.html). A `Fold` of -1 is none |
| `DrawSVG(&SVGOptions{Fold: 20, Width: 600, Scale: 2, Theme: ThemeDark})` | The circuit as SVG. Each option may be left out. [A notebook](https://qrace-org.github.io/qrace/latest/sdk/reference/drawing.html#in-a-notebook) shows a circuit so |
| `DrawLaTeX(&LaTeXOptions{Fold: 20})` | The circuit as [LaTeX](https://qrace-org.github.io/qrace/latest/sdk/reference/drawing.html#as-latex), for a paper |

### A gate that fails

What adds to a circuit returns no error, so that a circuit is written as it is in Qiskit. Once one of these methods has
failed, the circuit is of no more use: `Err()` gives the failure, and so does everything that takes the circuit and
returns an error, as `Draw` and `Simulate` do. So a circuit that lacks a gate never runs, though nobody asked:

```go
package main

import (
	"fmt"
	"log"

	qrace "github.com/qrace-org/qrace-go/sdk"
)

func main() {
	circuit, err := qrace.NewQuantumCircuit(2, 0)
	if err != nil {
		log.Fatal(err)
	}
	circuit.H(0)
	circuit.CX(0, 2)
	circuit.H(1)

	fmt.Println(circuit.Err()) // invalid input: there is no qubit 2: the circuit has 2
}
```

### Parameters

```go
package main

import (
	"fmt"
	"log"
	"math"

	qrace "github.com/qrace-org/qrace-go/sdk"
)

func main() {
	circuit, err := qrace.QuantumCircuitFromQASM("input float theta; qubit q; rx(theta) q;")
	if err != nil {
		log.Fatal(err)
	}
	assigned, err := circuit.AssignParameters(map[string]float64{"theta": math.Pi / 2})
	if err != nil {
		log.Fatal(err)
	}
	program, err := assigned.ToQASM()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(program)
}
```

`FormatQASM(text)` formats a program, and `ConvertQASM2(text)` writes an OpenQASM 2 program as OpenQASM 3.

## Simulating

```go
package main

import (
	"context"
	"fmt"
	"log"

	qrace "github.com/qrace-org/qrace-go/sdk"
)

func main() {
	circuit, err := qrace.NewQuantumCircuit(2, 0)
	if err != nil {
		log.Fatal(err)
	}
	circuit.H(0)
	circuit.CX(0, 1)
	circuit.MeasureAll()

	seed := uint64(7)
	result, err := qrace.Simulate(context.Background(), circuit, &qrace.SimulationOptions{
		Shots: 1000,
		Seed:  &seed,
		Noise: &qrace.NoiseModel{
			Depolarizing: 0.001,
			Relaxation:   &qrace.Relaxation{T1: 50e-6, T2: 70e-6, GateSeconds: 20e-9},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result.GetCounts()["00"])
}
```

| Option | |
|---|---|
| `Shots` | How many times the circuit is run: 1024 if it is 0 |
| `Seed` | What the random numbers start from. `result.Seed` is the one a run had |
| `MaxQubits` | The most qubits a circuit may use, unless its gates are Clifford gates alone: 28 if it is 0 |
| `Noise` | A [noise model](https://qrace-org.github.io/qrace/latest/sdk/reference/simulator.html#noise): `BitFlip`, `PhaseFlip`, `Depolarizing`, `DepolarizingTwoQubit`, `DepolarizingPair`, `Readout0As1`, `Readout1As0`, `Relaxation`, `Local` |
| `Noise.Local` | The [noise of some gates or qubits](https://qrace-org.github.io/qrace/latest/sdk/reference/simulator.html#noise-of-some-gates-or-qubits): a slice of `qrace.LocalNoise{Gate: "cx", Qubits: []int{0, 1}, Noise: noise}` |

Options are the last argument everywhere, and `nil` for none. Counts are a `map[string]int`, which `fmt` prints in the
order of its keys. `DrawHistogramSVG(counts, &HistogramOptions{Scale: 2, Theme: ThemeDark})` draws them as an
[SVG chart](https://qrace-org.github.io/qrace/latest/sdk/reference/drawing.html#a-histogram-of-counts): those of a simulation, or any other.
`DrawHistogramOfRunsSVG([]NamedCounts{{"ideal", ideal}, {"noisy", noisy}}, options)` compares up to 4 runs. With
`ShouldShowProbabilities`, either has probabilities in place of counts.

### In a program that does other work

`Simulate`, `GetStatevector`, `GetExpectationValue`, `EstimateExpectationValue`, `GetGradient`, `Transpile` and the
methods `Evolve`, `SampleCounts` and `Measure` of a state may take long, and take a `context.Context` first. Once it is
done they return its error, and what was started goes on unseen until it is done, as the library cannot be stopped. As
many run at once as `GOMAXPROCS` was when the program started, and the rest wait for their turn, so a program may ask
for hundreds. A call that was left keeps its turn until it is done, so a program that tries again after a timeout may
wait for the calls it left:

```go
package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	qrace "github.com/qrace-org/qrace-go/sdk"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	var group sync.WaitGroup
	for numQubits := 1; numQubits <= 3; numQubits++ {
		group.Add(1)
		go func() {
			defer group.Done()
			circuit, err := qrace.QFT(numQubits)
			if err != nil {
				log.Fatal(err)
			}
			circuit.MeasureAll()
			result, err := qrace.Simulate(ctx, circuit, nil)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Println(result.GetCounts())
		}()
	}
	group.Wait()
}
```

Several goroutines may use one `Statevector`, `SparsePauliOp` or `Target` at the same time, and one `QuantumCircuit`
while none adds to it.

The ready-made circuits, the drawings and the methods of a state take no context, though a large one takes seconds.

## States and observables

```go
package main

import (
	"context"
	"fmt"
	"log"

	qrace "github.com/qrace-org/qrace-go/sdk"
)

func main() {
	circuit, err := qrace.NewQuantumCircuit(2, 0)
	if err != nil {
		log.Fatal(err)
	}
	circuit.H(0)
	circuit.CX(0, 1)
	state, err := qrace.GetStatevector(context.Background(), circuit)
	if err != nil {
		log.Fatal(err)
	}
	defer state.Close()
	probabilities, err := state.ProbabilitiesDict()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(probabilities)

	observable, err := qrace.NewSparsePauliOp([]string{"ZZ", "XX"}, []float64{1, 0.5})
	if err != nil {
		log.Fatal(err)
	}
	value, err := state.ExpectationValue(observable)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(value)
}
```

| | |
|---|---|
| `GetStatevector(ctx, circuit)` | The [state](https://qrace-org.github.io/qrace/latest/sdk/reference/observables.html#from-a-state) a circuit that measures nothing leaves |
| `StatevectorFromLabel(label)` | A [state](https://qrace-org.github.io/qrace/latest/sdk/reference/observables.html#from-a-label) with a letter a qubit, such as `+0` |
| `state.Evolve(ctx, circuit)` | The state that a circuit on as many qubits leaves of this one, which stays as it is |
| `state.SampleCounts(ctx, shots, seed)` | The counts of measuring every qubit of that many copies of the state |
| `value, after, err := state.Measure(ctx, qubits, seed)` | What some qubits are measured as, or every one if none is named, and the state after that |
| `state.Probabilities()` | A `[]float64` |
| `state.Amplitudes()`, `state.Amplitude(index)` | A `[]complex128`, which takes as much memory again as the state, and one of them |
| `state.ProbabilitiesDict()` | A map of the values that can be measured, for 20 qubits at most |
| `GetExpectationValue(ctx, circuit, observable)` | What an observable is expected to measure of a circuit, with no state asked for: also of a [Clifford circuit](https://qrace-org.github.io/qrace/latest/sdk/reference/observables.html#from-a-circuit) on up to 10,000 qubits |
| `EstimateExpectationValue(ctx, circuit, observable, options)` | What it is expected to measure [on noisy qubits](https://qrace-org.github.io/qrace/latest/sdk/reference/observables.html#on-noisy-qubits), or after what the circuit measures: the mean over the shots |
| `state.ExpectationValue(observable)`, `GetExpectationValueOfCounts(counts, observable)` | What an observable is expected to measure |

A state of 20 qubits takes 16 MiB, and one of 28 takes 4 GiB. Go's garbage collector does not see them, so it may leave
a state that nothing uses for minutes: `Close()` frees it at once.

### Gradients

`GetGradient` gives how fast the value of an observable grows with each parameter, for an optimizer that goes downhill:

```go
package main

import (
	"context"
	"fmt"
	"log"

	qrace "github.com/qrace-org/qrace-go/sdk"
)

func main() {
	energy, err := qrace.NewSparsePauliOp([]string{"ZZ", "XI", "IX"}, []float64{1, 0.5, 0.5})
	if err != nil {
		log.Fatal(err)
	}
	ansatz, err := qrace.RealAmplitudes(2, qrace.EntanglementLinear, 1)
	if err != nil {
		log.Fatal(err)
	}

	angles := map[string]float64{}
	for _, name := range ansatz.Parameters() {
		angles[name] = 0.1
	}
	for range 200 {
		gradient, err := qrace.GetGradient(context.Background(), ansatz, angles, energy)
		if err != nil {
			log.Fatal(err)
		}
		for index, name := range ansatz.Parameters() {
			angles[name] -= 0.2 * gradient[index]
		}
	}

	circuit, err := ansatz.AssignParameters(angles)
	if err != nil {
		log.Fatal(err)
	}
	value, err := qrace.GetExpectationValue(context.Background(), circuit, energy)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(value)
}
```

It is a `[]float64` with a number a parameter, in the order of `circuit.Parameters()`. Every parameter is given a value.
[Gradients](https://qrace-org.github.io/qrace/latest/sdk/reference/observables.html#gradients) says which circuits have one.

## Ready-made circuits

[Ready-made circuits](https://qrace-org.github.io/qrace/latest/sdk/reference/algorithms.html) says what each is for. In Go each is a function that gives a `*QuantumCircuit`:

```go
package main

import (
	"context"
	"fmt"
	"log"

	qrace "github.com/qrace-org/qrace-go/sdk"
)

func main() {
	search, err := makeSearch("10110")
	if err != nil {
		log.Fatal(err)
	}
	state, err := qrace.GetStatevector(context.Background(), search)
	if err != nil {
		log.Fatal(err)
	}
	defer state.Close()
	probabilities, err := state.ProbabilitiesDict()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(probabilities["10110"])
}

// makeSearch makes a circuit that finds one value among all those of its qubits.
func makeSearch(marked string) (*qrace.QuantumCircuit, error) {
	numQubits := len(marked)
	oracle, err := qrace.GroverOracle([]string{marked})
	if err != nil {
		return nil, err
	}
	step, err := qrace.GroverOperator(oracle, nil)
	if err != nil {
		return nil, err
	}
	numSteps, err := qrace.OptimalNumIterations(1, numQubits)
	if err != nil {
		return nil, err
	}
	steps, err := step.Power(numSteps)
	if err != nil {
		return nil, err
	}
	start, err := qrace.NewQuantumCircuit(numQubits, 0)
	if err != nil {
		return nil, err
	}
	for qubit := range numQubits {
		start.H(qubit)
	}
	return start.Compose(steps, nil, nil)
}
```

| | |
|---|---|
| `QFT(numQubits)`, `PhaseEstimation(numEvaluationQubits, unitary)` | |
| `GroverOracle(markedStates)`, `GroverOperator(oracle, statePreparation)` | The values are texts, as keys of counts. The search starts from every value alike if `statePreparation` is `nil` |
| `OptimalNumIterations(numSolutions, numQubits)` | An `int` |
| `RealAmplitudes(numQubits, entanglement, reps)`, `EfficientSU2(numQubits, entanglement, reps)` | `EntanglementReverseLinear`, `EntanglementLinear`, `EntanglementCircular` or `EntanglementFull`. Both are to be given: Qiskit's defaults are the first, and 3 `reps` |
| `QAOAAnsatz(costOperator, reps)` | The cost is a `*SparsePauliOp` |
| `Adder(numStateQubits)`, `Multiplier(numStateQubits)` | |
| `PrepareState(amplitudes)` | A `[]complex128`, such as what `state.Amplitudes()` gives |

## Fitting a circuit to a device

```go
package main

import (
	"context"
	"fmt"
	"log"

	qrace "github.com/qrace-org/qrace-go/sdk"
)

func main() {
	circuit, err := qrace.NewQuantumCircuit(3, 0)
	if err != nil {
		log.Fatal(err)
	}
	circuit.H(0)
	circuit.CX(0, 1)
	circuit.CX(0, 2)
	circuit.MeasureAll()

	target, err := qrace.NewTarget(3, [][2]int{{0, 1}, {1, 2}}, []string{"rx", "ry", "rz", "cz"})
	if err != nil {
		log.Fatal(err)
	}
	level := 3
	options := &qrace.TranspileOptions{OptimizationLevel: &level}
	fitted, err := qrace.Transpile(context.Background(), circuit, target, options)
	if err != nil {
		log.Fatal(err)
	}
	program, err := fitted.Circuit.ToQASM()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(program)
	fmt.Println(fitted.FinalLayout)
}
```

[Fitting a circuit to a device](https://qrace-org.github.io/qrace/latest/sdk/reference/transpiler.html) says what is done, and what is refused. In Go it is:

| | |
|---|---|
| `NewTarget(numQubits, couplingMap, basisGates)` | A device of qubits numbered from 0 |
| `TargetFromDeviceConfig(text)` | The one a device configuration of qrace-control describes, in JSON or YAML |
| `target.Qubits()`, `target.CouplingMap()` | The numbers of its qubits, and the pairs of them a gate can be on |
| `Transpile(ctx, circuit, target, options)` | The `Circuit`, on hardware qubits, its `InitialLayout` and its `FinalLayout` |

The options are `OptimizationLevel`, from 0 to 3 and 2 if it is `nil`, `InitialLayout`, a list of the target's qubits,
and `ShouldResetQubits`, which is true if it is `nil`.

qrace-control [runs the fitted circuit](running-on-hardware.md) and gives, for each bit, a 0 or a 1 for every
measurement into it, shot by shot. `GetCountsOfShots` counts them under the keys a simulation has:

```go
package main

import (
	"fmt"
	"log"

	qrace "github.com/qrace-org/qrace-go/sdk"
)

func main() {
	circuit, err := qrace.QuantumCircuitFromQASM("bit[2] c; c[0] = measure $0; c[1] = measure $1;")
	if err != nil {
		log.Fatal(err)
	}
	measured := map[string][]float64{"c[0]": {0, 1, 1}, "c[1]": {0, 0, 1}}
	counts, err := qrace.GetCountsOfShots(circuit, measured)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(counts)
}
```

The circuit is the one that ran, that of `Transpile`.

## Running on a backend

A [backend](https://qrace-org.github.io/qrace/latest/sdk/reference/provider.html) is a quantum computer that takes circuits as jobs, through a server at any address:

```go
ctx := context.Background()
provider, err := qrace.NewProvider("http://localhost:8012/api/v1", "my-token")
if err != nil {
	log.Fatal(err)
}
backend, err := provider.GetBackend(ctx, "sim_2q")
if err != nil {
	log.Fatal(err)
}
target, err := backend.Target(ctx)
if err != nil {
	log.Fatal(err)
}
fitted, err := qrace.Transpile(ctx, circuit, target, nil)
if err != nil {
	log.Fatal(err)
}
job, err := backend.Run(ctx, []*qrace.QuantumCircuit{fitted.Circuit}, &qrace.RunOptions{Shots: 1000})
if err != nil {
	log.Fatal(err)
}
result, err := job.Result(ctx)
if err != nil {
	log.Fatal(err)
}
counts, err := result.GetCounts()
if err != nil {
	log.Fatal(err)
}
fmt.Println(counts)
```

| | |
|---|---|
| `NewProvider(url, token)` | The cloud, and a token from its page Tokens |
| `NewProviderWithKey(url, client, keyFile)` | [A runner itself](https://qrace-org.github.io/qrace/latest/sdk/reference/provider.html#straight-to-a-runner), with a private key it knows the public one of |
| `provider.ForUser(user)` | The same runner for one of your own users |
| `provider.Backends(ctx)`, `provider.GetBackend(ctx, name)` | The backends it knows, or the one of a name |
| `provider.Job(ctx, jobID)` | A job that was sent before |
| `provider.Projects(ctx)`, `provider.Requests(ctx)` | Each `Project` [with the time left](https://qrace-org.github.io/qrace/latest/sdk/reference/provider.html#projects-and-their-time), and each `Request`, with the answer |
| `provider.CreateTimeRequest(ctx, projectID, qpuSeconds, reason)` | Asks for more time, and gives the request's id |
| `backend.Name`, `Version`, `Description`, `NumQubits`, `IsOnline`, `IsSimulator` | What the server said of it |
| `backend.Target(ctx)` | Its gates and couplings, asked of the server |
| `backend.Run(ctx, circuits, options)` | Sends circuits as one `Job`, 1024 shots each unless the `RunOptions` say otherwise, [measured](https://qrace-org.github.io/qrace/latest/sdk/reference/provider.html#shots-points-and-signals) as their `MeasLevel` and `MeasReturn` say. The `ProjectID` is [the project](https://qrace-org.github.io/qrace/latest/sdk/reference/provider.html#projects-and-their-time) whose time it takes |
| `backend.BookingRules(ctx)` | A `BookingRules`: [what a booking may be](https://qrace-org.github.io/qrace/latest/sdk/reference/provider.html#bookings) |
| `backend.Bookings(ctx)`, `backend.MyBookings(ctx)` | The bookings that have not ended, or your own, each a `Booking` |
| `backend.CreateBooking(ctx, startsAt, endsAt)`, `backend.ChangeBooking(ctx, bookingID, startsAt, endsAt)`, `backend.CancelBooking(ctx, bookingID)` | Books the backend and gives the booking's id, moves the booking, or cancels it. The times are `time.Time`s |
| `job.JobID()`, `job.Status(ctx)` | Its id, and how far it is: a `JobStatus`, which `IsFinal()` once it has ended |
| `job.Wait(ctx, options)` | The `JobStatus` once it has ended, or the `Timeout` of the `WaitOptions` is over |
| `job.Result(ctx)` | Waits for its end, and gives a `JobResult` |
| `job.Data(ctx)`, `job.SaveData(ctx, path)` | Waits for its end, and gives [all that it measured](https://qrace-org.github.io/qrace/latest/sdk/reference/provider.html#the-data-of-a-job) as `JobData`, or saves it |
| `job.Cancel(ctx)` | Asks the backend to cancel it |
| `result.Shots`, `result.GetCounts(circuit...)` | How many times each circuit was run, and what one of them measured: the first unless named |
| `result.GetMemory(circuit...)` | The bits of each shot, in the order they were run |
| `result.GetPoints(circuit...)` | At measurement levels 1 and 0, the points of each measured bit, as `complex128` numbers |
| `ReadJobData(path)` | The data of a job that `SaveData` saved |
| `data.Measurements` | Each `Measurement`: its `Circuit`, `Qubit`, `Clbit`, `Points()`, and the `Frequency` and `Start` of a signal |

A context that is done ends the call, which returns its error. The job goes on, and what was sent by then, such as a new
job, may have reached the server.

## Errors

What the library refuses is an `*Error`:

```go
package main

import (
	"errors"
	"fmt"

	qrace "github.com/qrace-org/qrace-go/sdk"
)

func main() {
	_, err := qrace.QuantumCircuitFromQASM("qubit q;\nh q")
	var refused *qrace.Error
	if errors.As(err, &refused) && refused.Kind == qrace.InvalidInput {
		fmt.Printf("%d:%d: %s\n", refused.Line, refused.Column, refused.Message)
	}
}
```

`Line` and `Column` are where in a program the mistake is, from 1, and 0 if it is in none. `Kind` is `InvalidInput`,
`Unsupported`, `ConnectionError`, of a connection that failed, `Timeout`, of a server that did not answer in time,
`BackendError`, a failure that the server or the backend reports, such as a failed job, or `Internal`, a fault of
qrace's own.

An argument that is a mistake in the program that calls, such as a number of shots below 0, is an `*Error` of the kind
`InvalidInput` too, whose message names it. A call that is left because its context is done returns the error of the
context: `context.Canceled` or `context.DeadlineExceeded`.
