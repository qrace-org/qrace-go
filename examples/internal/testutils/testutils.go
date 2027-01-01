// This code is part of qrace.
//
// (C) Copyright Chalmers Next Labs AB 2027
//
// This code is licensed under the Apache License, Version 2.0. You may
// obtain a copy of this license in the LICENSE file in the root directory
// of this source tree or at http://www.apache.org/licenses/LICENSE-2.0.
//
// Any modifications or derivative works of this code must retain this
// copyright notice, and modified files need to carry a notice indicating
// that they have been altered from the originals.

// Package testutils runs the examples, on a simulated chip if they need one.
package testutils

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qrace-org/qrace-go/control/twin"
)

// Run builds the example that the test is beside, runs it in a folder, and returns what it prints.
func Run(t *testing.T, folder string, arguments ...string) string {
	t.Helper()
	program := filepath.Join(t.TempDir(), "example")
	if output, err := exec.Command("go", "build", "-o", program, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, output)
	}
	command := exec.Command(program, arguments...)
	command.Dir = folder
	command.Stderr = os.Stderr
	output, err := command.Output()
	if err != nil {
		t.Fatalf("%v, after\n%s", err, output)
	}
	return string(output)
}

// StartTwin starts a twin of the chip in examples/data/twin for the length of a test, and returns where its instruments
// listen: a cluster, and the SPI rack "spi" with an S4g as module 4.
func StartTwin(t *testing.T) twin.Addresses {
	t.Helper()
	chip, err := twin.ReadChip("../data/twin/chip.toml")
	if err != nil {
		t.Fatal(err)
	}
	wiring, err := twin.ReadWiring("../data/twin/wiring.toml")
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
	return addresses
}

// RequireText fails the test if a text is not in what an example printed.
func RequireText(t *testing.T, output, text string) {
	t.Helper()
	if !strings.Contains(output, text) {
		t.Errorf("%q is not in\n%s", text, output)
	}
}
