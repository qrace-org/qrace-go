<!-- Made from qrace-tuner/docs/src/reference/go.md of qrace by its releases: change it there. -->

# Calibration

The package calibrates the qubits and couplers of a chip, on real instruments or on their [digital twin][twin], and does what
[the session](https://qrace-org.github.io/qrace/latest/tuner/reference/session.html) does in Rust. It calls the [C ABI](https://qrace-org.github.io/qrace/latest/tuner/reference/c-abi.html) with cgo.

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/qrace-org/qrace-go/control/qblox"
	"github.com/qrace-org/qrace-go/control/twin"
	"github.com/qrace-org/qrace-go/tuner"
)

func main() {
	chip := must(twin.ReadChip("chip.toml"))
	wiring := must(twin.ReadWiring("wiring.toml"))
	started := must(twin.Start(chip, wiring, twin.Options{Cluster: "cluster0"}))
	defer started.Stop()
	addresses := must(started.Addresses())

	ctx := context.Background()
	session := must(tuner.Open(ctx, tuner.Config{
		Qubits:         []string{"q06"},
		DeviceConfig:   must(tuner.ReadDeviceConfig("device_config.toml")),
		NodeConfig:     must(tuner.ReadNodeConfig("node_config.toml")),
		HardwareConfig: must(qblox.ReadHardwareConfig("hardware.json")),
		Clusters:       map[string]string{"cluster0": addresses.Cluster},
	}))
	defer session.Close()
	runs := must(session.Tune(ctx, "rabi_oscillations", func(event tuner.Progress) {
		fmt.Println(event.Event, event.Node, event.Elements)
	}))
	rabi := runs[len(runs)-1]
	fmt.Println(rabi.Fits["q06"]["amp180"].Value)
	fmt.Println(must(session.DeviceFile())) // the calibrated gates, for control
}

// must gives a value, and ends the program if there is an error in place of it.
func must[T any](value T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return value
}
```

The files are in [`two_transmons`](../examples/data/two_transmons). With real instruments, leave the twin out
and give the session the address of each cluster: `{"cluster0": "192.168.0.2"}`.

## Install

The package is `github.com/qrace-org/qrace-go/tuner`, in [the module of all components][install]. The hardware configuration, the
formats of files and the twin are those of `control/qblox`, `control` and `control/twin` in the same module.

## The API

A coupler takes `Config.Couplers`, `SPIConfig` and `SPIPort`, the twin's being `addresses.Racks["spi"]`.

| Name | Is |
| --- | --- |
| `DeviceConfig`, `NodeConfig`, `SPIConfig`, `Limits`, `DeviceState` | The documents, held by the library, which checked them as they were made: `ParseX(text, format)` and `ReadX(path)` by its extension. They cannot change; `JSON()` and `MarshalJSON` write them, and `DeviceState.CalibrationSeed()` the seed file that qrace-runner starts from. A zero value is none, which `Open` refuses where one is needed. |
| `(DeviceState).Transmons()`, `Couplers()`, `Statuses()` | Each qubit's and coupler's values, and each element's `Status` by node, `Calibrated` or `NotCalibrated`. |
| `Open(ctx, Config)` | Opens a session. `Config`'s fields are those of [the session's configuration](https://qrace-org.github.io/qrace/latest/tuner/reference/c-abi.html#the-sessions-configuration); `Timeout` is a `time.Duration`, and `Limits` are [how far the session may go](https://qrace-org.github.io/qrace/latest/tuner/reference/session.html#limits). |
| `(*Session).Tune(ctx, target, onProgress)` | Runs `target` and the nodes before it: each node's `*Run`, in the order they ran. On failure, those that ended before it. |
| `(*Session).RunNode(ctx, node)` | Runs one node for every element. |
| `(*Session).RunNodes(ctx, nodes, onProgress)` | Runs `nodes` in that order, for every element, whatever they depend on; one that fails a node is not run for the nodes after it. Returns as `Tune`. |
| `(*Session).DeviceState()`, `DeviceFile()` | The device state, which a later session's `Config.Start` takes, and the device file. |
| `(*Session).Close()` | Closes it, once a call in hand returns. |
| `Run` | `Node`, `Dataset`, `Fits` of each calibrated element, and `Failures`, an `*Error` for each other one. |
| `Progress` | `Event`, `Started` or `Finished`, `Node`, `Elements`, and the `Run`, with its dataset, once finished. |
| `Dataset` | `Axes` and `Variables` by name, and `Attributes`. A `Variable` has its `Axes`, their `Shape`, and its values in C order: `Real`, or `Complex` for I and Q. |
| `ReadDataset(path)`, `Analyse(node, path, element)` | A recorded dataset, and one element's fits of it. |
| `*Error` | Returned by every failing call; `errors.Is(err, &tuner.Error{Kind: tuner.AnalysisFailed})` tests its kind. |

Once its context is done, a tune ends before its next node, and a coupler's node before its next current. The call
returns the error of the context, and the runs that ended before it.

A session's calls run one at a time; `onProgress` runs on the goroutine that called `Tune`. A panic in it
stops the tune after the node in hand, and goes on once `Tune` has stopped. A call to the session from
`onProgress` returns an `*Error` of kind `InvalidInput`; `Close` from it closes the session as `Tune`
returns. A nil `*Session` is closed. Datasets and fits are copied out of the library's arrays as they are,
NaN and the infinities included.

A program finds the library `libqrace_tuner_ffi` in the module. The SDK's page says
[how to take a program to another computer][library].

[install]: circuits.md#install
[twin]: https://qrace-org.github.io/qrace/latest/control/reference/twin.html
[library]: circuits.md#where-a-program-finds-the-library
