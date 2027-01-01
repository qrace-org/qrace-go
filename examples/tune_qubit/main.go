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

// Command tune_qubit tunes a qubit of a chip on qrace-control's twin, and prints what each node found.
//
//	go run ./examples/tune_qubit [CHIP_FOLDER] [QUBIT] [TARGET]
//
// The chip folder holds the twin's chip.toml and wiring.toml, and the session's
// device_config.toml, node_config.toml and hardware.json, as the test chips do. By default it
// tunes q06 of the two-transmon test chip to ramsey_correction.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sort"

	"github.com/qrace-org/qrace-go/control/qblox"
	"github.com/qrace-org/qrace-go/control/twin"
	"github.com/qrace-org/qrace-go/tuner"
)

const (
	cluster     = "cluster0"
	defaultChip = "examples/data/two_transmons"
)

// main tunes what the command line names, or the default.
func main() {
	arguments := append(os.Args[1:], "", "", "")
	folder := orDefault(arguments[0], defaultChip)
	qubit := orDefault(arguments[1], "q06")
	target := orDefault(arguments[2], "ramsey_correction")
	// Ctrl-C stops the tune.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, folder, qubit, target); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run tunes a qubit of the chip in folder on a twin of it, and prints what was found.
func run(ctx context.Context, folder, qubit, target string) error {
	chip, wiring, err := readTwinFiles(folder)
	if err != nil {
		return err
	}
	config, err := readConfig(folder, qubit)
	if err != nil {
		return err
	}
	started, err := twin.Start(chip, wiring, twin.Options{Cluster: cluster})
	if err != nil {
		return err
	}
	defer started.Stop()
	addresses, err := started.Addresses()
	if err != nil {
		return err
	}
	config.Clusters = map[string]string{cluster: addresses.Cluster}
	return tune(ctx, config, target)
}

// readTwinFiles reads the twin's chip and wiring from the chip folder.
func readTwinFiles(folder string) (twin.Chip, twin.Wiring, error) {
	chip, err := twin.ReadChip(filepath.Join(folder, "chip.toml"))
	if err != nil {
		return twin.Chip{}, twin.Wiring{}, err
	}
	wiring, err := twin.ReadWiring(filepath.Join(folder, "wiring.toml"))
	if err != nil {
		return twin.Chip{}, twin.Wiring{}, err
	}
	return chip, wiring, nil
}

// readConfig reads the session's configuration of a qubit from the chip folder, without the
// cluster's address.
func readConfig(folder, qubit string) (tuner.Config, error) {
	var none tuner.Config
	deviceConfig, err := tuner.ReadDeviceConfig(filepath.Join(folder, "device_config.toml"))
	if err != nil {
		return none, err
	}
	nodeConfig, err := tuner.ReadNodeConfig(filepath.Join(folder, "node_config.toml"))
	if err != nil {
		return none, err
	}
	hardwareConfig, err := qblox.ReadHardwareConfig(filepath.Join(folder, "hardware.json"))
	if err != nil {
		return none, err
	}
	return tuner.Config{
		Qubits:         []string{qubit},
		DeviceConfig:   deviceConfig,
		NodeConfig:     nodeConfig,
		HardwareConfig: hardwareConfig,
	}, nil
}

// tune tunes target in a session, and prints each node's fits and the device file.
func tune(ctx context.Context, config tuner.Config, target string) error {
	session, err := tuner.Open(ctx, config)
	if err != nil {
		return err
	}
	defer session.Close()

	if _, err := session.Tune(ctx, target, report); err != nil {
		return err
	}
	deviceFile, err := session.DeviceFile()
	if err != nil {
		return err
	}
	fmt.Print(deviceFile)
	return nil
}

// report prints a node as it starts, and what it found as it ends.
func report(event tuner.Progress) {
	if event.Event == tuner.Started {
		fmt.Printf("%s: %v\n", event.Node, event.Elements)
		return
	}
	for _, element := range event.Elements {
		fits, ok := event.Run.Fits[element]
		if !ok {
			fmt.Printf("  %s: not calibrated, %v\n", element, event.Run.Failures[element])
			continue
		}
		printFits(element, fits)
	}
}

// printFits prints an element's fits on a line, in the order of their names.
func printFits(element string, fits tuner.Fits) {
	names := make([]string, 0, len(fits))
	for name := range fits {
		names = append(names, name)
	}
	sort.Strings(names)
	fmt.Printf("  %s:", element)
	for _, name := range names {
		fmt.Printf(" %s = %.6g", name, fits[name].Value)
	}
	fmt.Println()
}

// orDefault is value, or otherwise if it is empty.
func orDefault(value, otherwise string) string {
	if value == "" {
		return otherwise
	}
	return value
}
