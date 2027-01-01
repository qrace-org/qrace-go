<!-- Made from qrace-sdk/docs/src/running-on-a-backend.md of qrace by its releases: change it there. -->

# Running on a backend

A quantum computer that others use too is run through a server: you send it a circuit as a job, the job waits for its
turn, and you ask for what it measured. The server can be anywhere, also on this computer.

```text
 your program ──► qrace ──► qrace-cloud: who may use what
                               │
                               └──► qrace-runner: compiles the job with qrace-control ──► instruments, or their twin
```

You need the URL of the server, a token and the name of a backend. The server is a
[qrace-cloud](https://qrace-org.github.io/qrace-cloud/latest/): make the token on its page Tokens, for the project whose time
your jobs take. If you have none, [its tutorial](https://qrace-org.github.io/qrace-cloud/latest/tutorial.html) starts one on
your computer, with a simulated chip. A runner without a cloud takes [a key](https://qrace-org.github.io/qrace/latest/sdk/reference/provider.html#straight-to-a-runner)
in place of a token.

Each program below
[fits](https://qrace-org.github.io/qrace/latest/sdk/reference/transpiler.html) a Bell pair to the backend, runs it 1000 times and prints the counts: mostly `00` and
`11`, and a few others as a real device has noise.

In Go:

```go
package main

import (
	"context"
	"fmt"
	"log"

	qrace "github.com/qrace-org/qrace-go/sdk"
)

func main() {
	ctx := context.Background()
	circuit := must(qrace.NewQuantumCircuit(2, 2))
	circuit.H(0)
	circuit.CX(0, 1)
	circuit.Measure([]int{0, 1}, []int{0, 1})

	provider := must(qrace.NewProvider("http://localhost:8012/api/v1", "my-token"))
	backend := must(provider.GetBackend(ctx, "sim_2q"))
	fitted := must(qrace.Transpile(ctx, circuit, must(backend.Target(ctx)), nil))

	options := &qrace.RunOptions{Shots: 1000}
	job := must(backend.Run(ctx, []*qrace.QuantumCircuit{fitted.Circuit}, options))
	fmt.Println(must(must(job.Result(ctx)).GetCounts()))
}

func must[Value any](value Value, err error) Value {
	if err != nil {
		log.Fatal(err)
	}
	return value
}
```

A job may wait for hours. Its id finds it again from another program, on another day: `provider.job(job_id)`.
[The reference](https://qrace-org.github.io/qrace/latest/sdk/reference/provider.html) has the rest: what a job says of itself, and what can go wrong.
