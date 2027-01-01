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

// Package examples tests the examples, as a user runs them, and the programs of the documentation.
package examples

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/qrace-org/qrace-go/control/twin"
)

var program = regexp.MustCompile("(?ms)^```go\n(package main\n.*?)^```$")

func TestBell(t *testing.T) {
	expected, err := os.ReadFile("bell/bell.txt")
	if err != nil {
		t.Fatal(err)
	}
	if output := run(t, "..", "./examples/bell"); output != string(expected) {
		t.Errorf("it prints\n%s", output)
	}
}

func TestRunOnTwin(t *testing.T) {
	requireText(t, run(t, "data/twin", "../../run_on_twin"), "\n11: ")
}

func TestRunProgram(t *testing.T) {
	address := startTwin(t)
	requireText(t, run(t, "data/twin", "../../run_program", address, "bell.qasm", "device.json", "hardware.json", "200"),
		"200 shots on cluster\n")
}

func TestTuneQubit(t *testing.T) {
	folder := "examples/data/two_transmons"
	requireText(t, run(t, "..", "./examples/tune_qubit", folder, "q06", "rabi_oscillations"), "amp180")
}

func TestDocumentationCompiles(t *testing.T) {
	pages, err := filepath.Glob("../docs/*.md")
	if err != nil || len(pages) == 0 {
		t.Fatal("there is no page in docs", err)
	}
	for _, page := range append(pages, "../README.md") {
		t.Run(filepath.Base(page), func(t *testing.T) {
			text, err := os.ReadFile(page)
			if err != nil {
				t.Fatal(err)
			}
			for _, found := range program.FindAllSubmatch(text, -1) {
				compile(t, found[1])
			}
		})
	}
}

// startTwin starts the twin of the chip in data/twin, and returns the address of its cluster.
func startTwin(t *testing.T) string {
	t.Helper()
	chip, err := twin.ReadChip("data/twin/chip.toml")
	if err != nil {
		t.Fatal(err)
	}
	wiring, err := twin.ReadWiring("data/twin/wiring.toml")
	if err != nil {
		t.Fatal(err)
	}
	started, err := twin.Start(chip, wiring, twin.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(started.Stop)
	addresses, err := started.Addresses()
	if err != nil {
		t.Fatal(err)
	}
	return addresses.Cluster
}

// run runs an example in a folder, and returns what it prints.
func run(t *testing.T, folder string, example ...string) string {
	t.Helper()
	command := exec.Command("go", append([]string{"run"}, example...)...)
	command.Dir = folder
	command.Stderr = os.Stderr
	output, err := command.Output()
	if err != nil {
		t.Fatal(err)
	}
	return string(output)
}

// compile checks a program of the documentation, with the packages of this module.
func compile(t *testing.T, code []byte) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "main.go")
	if err := os.WriteFile(file, code, 0o600); err != nil {
		t.Fatal(err)
	}
	if output, err := exec.Command("go", "vet", file).CombinedOutput(); err != nil {
		t.Errorf("%v: %s\n%s", err, output, code)
	}
}

func requireText(t *testing.T, output, text string) {
	t.Helper()
	if !strings.Contains(output, text) {
		t.Errorf("%q is not in\n%s", text, output)
	}
}
