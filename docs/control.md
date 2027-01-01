<!-- Made from qrace-control/docs/src/reference/go.md of qrace by its releases: change it there. -->

# Pulses

The Go packages compile OpenQASM 3 programs and schedules for a Qblox cluster and run them, run sequences written by hand,
set SPI racks and start [the twin](https://qrace-org.github.io/qrace/latest/control/reference/twin.html). They call the [C ABI](https://qrace-org.github.io/qrace/latest/control/reference/c-abi.html) with cgo. This runs a sequence on one
sequencer:

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/qrace-org/qrace-go/control/qblox"
)

func main() {
	ctx := context.Background()
	cluster, err := qblox.Connect(ctx, "192.168.0.2", 10*time.Second)
	if err != nil {
		log.Fatal(err)
	}
	defer cluster.Close()

	index := uint32(0)
	sequence, err := qblox.NewSequence(
		"play 0, 0, 4\nstop",
		map[string]qblox.Waveform{"block": {Data: []float64{0.5, 0.5, 0.5, 0.5}, Index: &index}},
		nil, // weights
		nil, // acquisitions
	)
	if err != nil {
		log.Fatal(err)
	}
	if err := cluster.UploadSequence(ctx, 2, 0, sequence); err != nil { // slot 2, sequencer 0
		log.Fatal(err)
	}
	if err := cluster.ArmSequencer(ctx, 2, 0); err != nil {
		log.Fatal(err)
	}
	if err := cluster.StartSequencer(ctx, 2, 0); err != nil {
		log.Fatal(err)
	}
	status, err := cluster.WaitForSequencer(ctx, 2, 0, 10*time.Second)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(status.State)
}
```

## Install

```sh
go get github.com/qrace-org/qrace-go@v0.2701.4
```

It needs Go 1.24 or later and a C compiler, on Linux (x86_64 or arm64) with glibc 2.34 or later, or on macOS 13 or later
on Apple silicon.

All components are packages of that module, which holds their libraries. The SDK's page says
[what its versions mean](circuits.md#install).

The example [`run_sequence`](../examples/run_sequence/main.go) runs a sequence file on a cluster.

## The API

Package `qblox` has the calls of the [Rust API](https://qrace-org.github.io/qrace/latest/control/reference/qblox-cluster.html#the-api) as methods of
`*qblox.Cluster`: `Connect`, `Close`, `GetIdentity`, `GetModules`, `UploadSequence`,
`ArmSequencer`, `StartSequencer`, `StopSequencer`, `StartAllSequencers`, `StopAllSequencers`,
`GetSequencerStatus`, `WaitForSequencer`, `GetAcquisitions`, `DeleteAcquisitionData`,
`StoreScopeAcquisition`, `CheckErrorQueue`, `Prepare`, `Start`, `WaitDone` and `GetResults`, and the settings:
`SetReferenceSource`, `SetModuleParameter`, `GetModuleParameter`, `GetSequencerConfig`,
`UpdateSequencerConfig`, `GetChannelMap`, `SetChannelMap`, `GetAcquisitionChannelMap`,
`SetAcquisitionChannelMap`, `GetScopeConfig`, `UpdateScopeConfig`, and for a channel of a
[QTM](https://qrace-org.github.io/qrace/latest/control/reference/qblox-compiler.html#the-qtm) `GetIOChannelConfig`, `UpdateIOChannelConfig` and
`GetIOChannelScopeData`. `qblox.Compile` is a function.
`Connect` and every method that asks something of the cluster take a `context.Context` first, and return its
error once it is done. `WaitDone` and `WaitForSequencer` [stop the run](https://qrace-org.github.io/qrace/latest/control/reference/qblox-compiler.html#stopping-a-run) then.
Any other call that has begun is done first, which takes the timeout of `Connect` at most.
`calibrate_lo` and `calibrate_sidebands` are of Rust alone: `Prepare` calibrates the mixers that the
[hardware configuration](https://qrace-org.github.io/qrace/latest/control/reference/qblox-compiler.html#automatic-mixer-calibration) asks for.

```go
err := cluster.SetModuleParameter(ctx, 4, qblox.InputGain, 0, 6)
err = cluster.UpdateSequencerConfig(ctx, 2, 0, map[string]any{"/awg/0/nco/freq_hz": 50e6})
err = cluster.SetChannelMap(ctx, 2, 0, qblox.ChannelMap{{0}, {1}})
```

| Type | Fields |
| --- | --- |
| `Identity` | `Manufacturer`, `Model`, `Serial`, `FirmwareVersion`, `ScpiVersion` (`Major`, `Minor`) |
| `Module` | `Slot`, `Model`, `IsRF`; `GetModules` returns them by slot |
| `Sequence` | Made by `NewSequence(program, waveforms, weights, acquisitions)`, which checks it; the zero value is refused. `ReadSequence(path)` and `ParseSequence(text, control.JSON)` read a sequence file of `qblox-instruments` as the library does: a misspelled key and a name given twice are refused |
| `SequenceView` | `Program`, `Waveforms`, `Weights`, `Acquisitions`: what compiled instructions hold, and the layout of a sequence file |
| `Waveform` | `Data`, `Index` |
| `AcquisitionSpec` | `NumBins`, `Index` |
| `SequencerStatus` | `Status`, `State`, `ExitCode`, `InfoFlags`, `WarnFlags`, `ErrFlags`, `Log` |
| `ModuleParameter` | An enum: `OutputAttenuation`, `InputAttenuation`, `InputGain`, `DacOffset`, `OutputAmplifierOffset`, `InputOffset`, `LoFrequency`, `LoEnabled` |
| `ChannelMap` | Two lists of channels: those of path 0, then those of path 1 |
| `Acquisition` | `Index`, `Acquisition.Scope.Path0` and `.Path1` (`Data`, `IsOutOfRange`, `AvgCnt`), `Acquisition.Bins` (`Integration.Path0` and `.Path1`, `Threshold`, `AvgCnt`) |

- `SequencerStatus.Status` is a `qblox.SequencerStatuses` (`StatusOkay`, `StatusWarning`, `StatusError`) and `.State` a `qblox.SequencerStates` (`StateIdle`, `StateArmed`, `StateRunning`, `StateQ1Stopped`, `StateStopped`).
- In an acquisition, a bin nothing was acquired into is NaN.
- The statuses, identity, modules, acquisitions, channel maps and results cross from the library as values and arrays. Only `GetSequencerConfig`, `GetScopeConfig`, `GetIOChannelConfig`, their `Update...` methods, `GetIOChannelScopeData` and `qasm.Parse` cross as JSON: they have no fixed shape.
- `Waveform.Index` and `AcquisitionSpec.Index` are pointers; nil lets the cluster pick.

## Run a program

`qblox.CompileProgram(program, deviceConfig, hardwareConfig, repetitions)` compiles an
[OpenQASM 3](https://qrace-org.github.io/qrace/latest/control/reference/openqasm.html) program (text, as it is written) for the clusters of a hardware
configuration. The configurations are a `schedule.DeviceConfig` and a `qblox.HardwareConfig`; see
[Configurations and schedules](#configurations-and-schedules).

```go
device, err := schedule.ReadDeviceConfig("device.yaml")
if err != nil {
	return err
}
hardware, err := qblox.ReadHardwareConfig("hardware.yaml")
if err != nil {
	return err
}
compiled, err := qblox.CompileProgram(string(program), device, hardware, 1024)
if err != nil {
	return err
}
instructions := compiled.Clusters["cluster0"] // by cluster name
// Prepare, Start and WaitDone as below.
results, err := cluster.GetResults(ctx, instructions)
bits := results["c"].Thresholded // 0 or 1 for every repetition
```

For a register, `bit[2] c;`, the results are `c[0]` and `c[1]`, and `qblox.JoinBits(results, "c")`
is one `uint64` for each repetition, with `c[0]` as its lowest bit: see
[the bits of a register](https://qrace-org.github.io/qrace/latest/control/reference/qblox-compiler.html#the-bits-of-a-register).

`qblox.ComputeOutputs(program, results, 1024, qasm.Options{})` is a map by name of an `Output` for
each [`output`](https://qrace-org.github.io/qrace/latest/control/reference/openqasm.html#outputs) of the program: `Type`, `Width`, `Shape`, and its values,
repetition by repetition, in `Bools`, `Ints` or `Floats`.

`qblox.CompileProgramWith` and `qasm.ConvertToScheduleWith` also take a `qasm.Options`: the values
of the program's [inputs](https://qrace-org.github.io/qrace/latest/control/reference/openqasm.html#inputs), the text of the
[files it includes](https://qrace-org.github.io/qrace/latest/control/reference/openqasm.html#included-files) and the length of
[`dt`](https://qrace-org.github.io/qrace/latest/control/reference/openqasm.html#the-unit-dt).

```go
options := qasm.Options{
	Inputs:   map[string]qasm.Input{"theta": qasm.Float(0.5), "count": qasm.Int(3)},
	Includes: map[string]string{"mygates.inc": string(gates)},
	TimeStep: 1e-9, // how long 1dt is, in seconds; 0 for none
}
compiled, err := qblox.CompileProgramWith(string(program), device, hardware, 1024, options)
```

An input is made with `qasm.Bool`, `qasm.Int` or `qasm.Float` (a duration is a number of seconds),
and an array with `qasm.Bools`, `qasm.Ints` or `qasm.Floats`, given its values with the last
dimension varying fastest, and its dimensions if it has more than one:
`"places": qasm.Ints([]int64{0, 1, 3, 2}, 2, 2)`. The zero `qasm.Input` holds none, and is refused.

In the package `github.com/qrace-org/qrace-go/control/qasm`, `qasm.Parse(program)`
returns the [syntax tree](https://qrace-org.github.io/qrace/latest/control/reference/openqasm.html#the-syntax-tree), as JSON text, and
`qasm.ConvertToSchedule(program)` the [`schedule.Schedule`](https://qrace-org.github.io/qrace/latest/control/reference/schedule.html) the program is, to be run
once: `Repetitions` of the options, or `schedule.WithRepetitions(n)`, says how many times it is
run otherwise.

The example [`run_program`](../examples/run_program/main.go) runs a program file and counts what each bit
measured, and [`run_two_qubits`](../examples/run_two_qubits/main.go) first sets the flux biases on an SPI rack.

## Set an SPI rack

The package `github.com/qrace-org/qrace-go/control/spirack` sets and reads the currents
and voltages of a [Qblox SPI rack](https://qrace-org.github.io/qrace/latest/control/reference/spi-rack.html).

```go
rack, err := spirack.Connect(ctx, "/dev/ttyACM0", time.Second)
if err != nil {
	return err
}
defer rack.Close()
if err := rack.AddSpiModule(ctx, 2, spirack.S4g); err != nil { // the module at address 2 is an S4g
	return err
}
if err := rack.SetCurrent(ctx, 2, 0, 1.5e-3); err != nil { // module 2, dac 0, in amperes
	return err
}
current, err := rack.GetCurrent(ctx, 2, 0)
```

Its methods are those of the Rust `SpiRack`. A module's type is a `spirack.ModuleType`, `S4g` or
`D5a`, a span a `spirack.Span`, such as `spirack.RangeMaxBi`, and a ramp a `*spirack.Ramp`, nil for none. A `SpiRack` is safe for use by
several goroutines, whose calls are made one at a time: a ramp makes the others wait, `Close`
among them. `Connect` takes the serial port of the rack, or the `socket://host:port` of an
[emulated one](https://qrace-org.github.io/qrace/latest/control/reference/spi-rack.html#the-emulator).
Each call that reaches the rack takes a `context.Context` first. Once it is done, a call that ramps
[stops the ramp](https://qrace-org.github.io/qrace/latest/control/reference/spi-rack.html#stopping-a-ramp) and returns the error of the context, and the DAC stays at the step
it is on. `rack.IsRamping()` says whether a ramp is under way, without waiting for it:

```go
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
defer stop()
err := rack.SetCurrent(ctx, 2, 0, 10e-3)
if errors.Is(err, context.Canceled) {
	// Stopped part of the way: read where with rack.GetCurrent and a context of its own.
}
```

The example [`set_spi_rack`](../examples/set_spi_rack/main.go) sets one DAC and reads it back.

## Configurations and schedules

A hardware configuration, a device configuration, a schedule and a timed schedule are types of their
own, not strings: `qblox.HardwareConfig`, `schedule.DeviceConfig`, `schedule.Schedule` and
`schedule.TimedSchedule`. Each is read by `Parse...(text, format)`, with `format` one of
`control.JSON`, `control.YAML` and `control.TOML` (JSON, or JSON and YAML for the two
configurations) or `Read...(path)` (by the file's extension: `.json`, and `.yaml` or `.yml` for the
configurations). `schedule.NewDeviceConfig(name, schedule.ALAP)` makes a device configuration of no
qubits, as a converted program's needs, and a `schedule.Builder` builds a schedule in code. The library reads and checks it once, there, and holds it: an attribute it does not have,
one of the wrong type or one out of its range is a `control.InvalidInput`, so none that is wrong
exists to be compiled, and compiling does not read it again. It cannot change, `JSON()` gives its
JSON, and it is written and read with `encoding/json`, read being checked too. The library's copy is
freed once nothing refers to it. Its zero value is not a document, and is refused where one is
wanted. They are the formats of
qblox-scheduler, which has hundreds of attributes, so each holds what it read and is not a struct for
every attribute. What stays loose is the instrument's own open-ended JSON: the sequencer, scope and
IO channel configurations and their changes, which are `map[string]any`, and the syntax tree of
`qasm.Parse`.

## Build a schedule

A schedule is built in code with a `schedule.Builder` and the operation structs of the `schedule`
package, which are qblox-scheduler's: the gates (`X`, `Rxy`, `CZ`, `Measure`, `Reset`, ...), the
pulse-level operations (`SquarePulse`, `DRAGPulse`, `NumericalPulse`, `SetClockFrequency`,
`ThresholdedIQIntegration`, `Timetag`, ...), `LoopOperation` and `ConditionalOperation`. The library
checks each when it is added, or when `schedule.NewOperation` makes an `Operation` of it to add to
several schedules, and the schedule when it is built: a value an operation cannot have is an
`control.InvalidInput`. Text that is optional is none when it is empty, a pointer that is nil is
qblox-scheduler's default, and an enum that is 0 is its default; text that is required, such as a
port, is refused when it is empty, so that a field left out is never taken for a value.

```go
builder, err := schedule.NewBuilder("ramsey", 1024)
if err != nil {
	return err
}
steps := []struct {
	spec      schedule.Spec
	placement schedule.Placement
}{
	{schedule.Reset{Qubits: []string{"q0"}}, schedule.Placement{}},
	{schedule.H{Qubits: []string{"q0"}}, schedule.Placement{Label: "h"}},
	{schedule.SquarePulse{Amplitude: 0.25, Duration: 20e-9, Port: "q0:mw"},
		schedule.Placement{RelTime: 40e-9, RefOp: "h", RefPt: schedule.End}},
	{schedule.LoopOperation{Body: schedule.X{Qubit: "q0"}, Repetitions: 4}, schedule.Placement{}},
	{schedule.Measure{Qubits: []string{"q0"}, AcqLabel: "m0"}, schedule.Placement{}},
}
for _, step := range steps {
	if err := builder.AddAt(step.spec, step.placement); err != nil {
		return err
	}
}
ramsey, err := builder.Build() // a schedule.Schedule
```

`Add(spec)` places an operation where the one before it ends, and `AddAt(spec, placement)` where a
`Placement` says; a label another operation has is refused there. `SetClock` and `SetDuration` set
the schedule's clocks and length. An operation may also be a `Schedule`, done as one, and the body of
a loop or a conditional operation is any of them. `Build` checks that each label an operation is
placed against is one an operation has; the builder can be added to and built again, and is safe for
use by several goroutines.

## Compile a schedule

`qblox.Compile(timed, hardwareConfig)` compiles a [timed schedule](https://qrace-org.github.io/qrace/latest/control/reference/timed-schedule.html), a
`schedule.TimedSchedule`, for the clusters of a
[hardware configuration](https://qrace-org.github.io/qrace/latest/control/reference/qblox-compiler.html#hardware-configuration), a `qblox.HardwareConfig`.

```go
timed, err := schedule.ReadTimedSchedule("schedule.json")
if err != nil {
	return err
}
hardwareConfig, err := qblox.ReadHardwareConfig("hardware.yaml")
if err != nil {
	return err
}
compiled, err := qblox.Compile(timed, hardwareConfig)
if err != nil {
	return err
}
instructions := compiled.Clusters["cluster0"] // by cluster name
// compiled.Generic is what to set the local oscillators outside the clusters to, if any.

if err := cluster.Prepare(ctx, instructions); err != nil { // settings, programs, waveforms
	return err
}
if err := cluster.Start(ctx, instructions); err != nil { // all sequencers together
	return err
}
if err := cluster.WaitDone(ctx, instructions, 10*time.Second); err != nil {
	return err
}
results, err := cluster.GetResults(ctx, instructions) // by acquisition label
```

A `ClusterInstructions` is held by the library, as a configuration is, and the run calls pass it
to the library as it is: nothing is written or read on the way. `View()` shows what it holds as
the types below, read from the library once, the first time it is asked for, and shared by every
copy: to change instructions, change a view and make new ones of it with
`qblox.NewClusterInstructions(view)`, which the library checks. `ParseClusterInstructions(text,
control.JSON)` and `ReadClusterInstructions(path)` read them back. Results come from the library
as arrays, not as JSON.

| Type | Fields |
| --- | --- |
| `ClusterView` | `Repetitions`, `Settings.ReferenceSource`, `Modules` by slot |
| `ModuleInstructions` | `InstrumentType`, `Settings`, `Sequencers` by index |
| `ModuleSettings` | `OffsetCh0PathI` and the other three, `In0Gain`, `In1Gain`, `Lo0Freq`, `Lo1Freq`, `Out0Att`, `Out1Att`, `In0Att`, `Out0LoFreqCalTypeDefault`, `Out1LoFreqCalTypeDefault` |
| `SequencerInstructions` | `Settings`, `Sequence`, `AcqHardwareMapping` |
| `SequencerSettings` | `Port`, `Clock`, `ChannelName`, `ModulationFreq`, `IntegrationLengthAcq` and the rest of [the settings](https://qrace-org.github.io/qrace/latest/control/reference/qblox-compiler.html#compiled-instructions); `Timetag` (`*TimetagSettings`) on a QTM |
| `TimetagSettings` | `AnalogThreshold`, `TimeSource`, `TimeRef`, `TimeRefChannel`, `ScopeTraceType`, `TraceAcqDuration` and the addresses and thresholds a count is played on with |
| `AcquisitionMapping` | `AcqLabel`, `Protocol`, `QbloxAcqIndex`, `BinMode`, `QbloxAcqBin`, `BinsPerRepetition`, `CountThreshold` |
| `AcquisitionResult` | `Protocol`, `BinMode`, `Repetitions`, `IQ` (`[]complex128`), `Thresholded` (`[]float64`), `Counts` (`[]float64`), `Distribution` (`*CountDistribution`), `Times` (`[]float64`), `TimeTraces` (`[][]float64`): see [Results](https://qrace-org.github.io/qrace/latest/control/reference/qblox-compiler.html#results) |
| `CountDistribution` | `Counts`, `Occurrences` (`[]uint32`) |

A result has one of the six: `Thresholded` for a thresholded acquisition, `Counts` for a
`TriggerCount`, `Distribution` if `BinMode` is `qblox.BinModeDistribution`, `Times` for a
`Timetag`, `TimeTraces` for a `TimetagTrace`, and `IQ` for any other; the rest are nil. The
protocols are the constants `qblox.SSBIntegrationComplex`,
`qblox.NumericalSeparatedWeightedIntegration`, `qblox.ThresholdedIQIntegration`, `qblox.Trace`,
`qblox.TriggerCount`, `qblox.ThresholdedTriggerCount`, `qblox.Timetag` and `qblox.TimetagTrace`.

A setting that is a nil pointer is left as it is on the instrument. The types are written and
read as JSON with `encoding/json`, in the layout the other languages use; reading refuses an
attribute they do not have. A field that takes one of a few names is a type with a constant for
each, named as in qrace-control: `ReferenceSource` (`ReferenceInternal`, `ReferenceExternal`),
`ModuleType` (`ModuleQCM`, `ModuleQRM`, `ModuleQCMRF`, `ModuleQRMRF`, `ModuleQRC`, `ModuleQTM`,
`ModuleQSM`), `LoCalibration`, `SidebandCalibration`, `AcquisitionProtocol`, `BinMode`
(`BinModeAverage`, `BinModeAppend`, `BinModeDistribution`), `TriggerCondition`, `TimeSource`,
`TimeRef` and `ScopeTraceType`. `NewClusterInstructions` refuses a view that holds a value that is
none of the constants.

`schedule.CompileToDevice(schedule, deviceConfig)`, in the package
`github.com/qrace-org/qrace-go/control/schedule`, compiles a [`Schedule`](https://qrace-org.github.io/qrace/latest/control/reference/schedule.html) of
gates to a `TimedSchedule` with a [`DeviceConfig`](https://qrace-org.github.io/qrace/latest/control/reference/device-configuration.html), which `qblox.Compile`
takes.

```go
gates, err := schedule.ReadSchedule("gates.json")
if err != nil {
	return err
}
device, err := schedule.ReadDeviceConfig("device.yaml")
if err != nil {
	return err
}
timed, err := schedule.CompileToDevice(gates, device)
if err != nil {
	return err
}
compiled, err := qblox.Compile(timed, hardware)
```

The example [`run_schedule`](../examples/run_schedule/main.go) compiles and runs a schedule file and
prints what it measured. With a device configuration as its last argument, the schedule is one of gates.

## Start a twin

Package `twin` starts a [digital twin](https://qrace-org.github.io/qrace/latest/control/reference/twin.html) of the instruments, the wiring and the chip, for tests:

```go
import "github.com/qrace-org/qrace-go/control/twin"

chip, err := twin.ReadChip("chip.toml") // or ParseChip(text, control.TOML), or a twin.Chip of its own
if err != nil {
	return err
}
wiring, err := twin.ReadWiring("wiring.toml")
if err != nil {
	return err
}
seed := uint64(7)
started, err := twin.Start(chip, wiring, twin.Options{Seed: &seed})
if err != nil {
	return err
}
defer started.Stop()
addresses, err := started.Addresses() // addresses.Cluster, addresses.Racks["spi"]
```

`twin.Chip` and `twin.Wiring` are structs of the attributes of the [twin](https://qrace-org.github.io/qrace/latest/control/reference/twin.html)'s chip and
wiring, with `Transmon`, `Resonator`, `Coupler`, `Connector`, `Feedline`, `FluxLine` and `BiasLine`
in them. `ReadChip`, `ParseChip`, `ReadWiring` and `ParseWiring` check what they read, and refuse an
attribute that the structs do not have; `Validate` checks a struct that was made in code, and `Start`
does so too. A field left at 0 where 0 means it was not given is refused, not taken as 0: a
resonator's `DispersiveShift`, a coupler's `Anharmonicity`, `Couplings` and `FluxPerAmplitude`,
and a connector's `Slot` and `Component`. `Options` has `Cluster`, `Port`, `Seed`, `Modules` (a `twin.ModuleType` by slot) and
`IDN`, each optional. A twin that is refused is an error of the kind `InvalidInput`, and
one whose instrument cannot listen, as on a port in use, of the kind `Connection`. A twin that is not
stopped is stopped once nothing refers to it.

## Errors

Every failure is a `*control.Error` with a `Kind` and a `Message`, and with the `Line` and
the `Column` of a program it is at, from 1, or 0. They are in the package `control`:

```go
import "github.com/qrace-org/qrace-go/control"

var controlError *control.Error
if errors.As(err, &controlError) && controlError.Kind == control.Timeout {
	// ...
}
// Or, to match on the kind alone:
if errors.Is(err, &control.Error{Kind: control.Timeout}) {
	// ...
}
```

The kinds are `Connection`, `Timeout`, `Protocol`, `Instrument`, `Unsupported`, `InvalidInput`,
`Internal` and `Stopped`. A refusal of a program may also have a
[`Detail`](https://qrace-org.github.io/qrace/latest/control/reference/errors.html). Goroutines may share a `Cluster`; their calls run one at a time.
