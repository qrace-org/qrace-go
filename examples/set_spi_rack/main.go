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

// Sets a current or a voltage on an SPI rack and reads it back.
//
//	go run ./examples/set_spi_rack /dev/ttys004 2 S4g 0 1.5e-3
//
// The arguments are the serial port, the address of the module, its type, the DAC and the
// value: amperes for an S4g, volts for a D5a.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"time"

	"github.com/qrace-org/qrace-go/control/spirack"
)

const (
	timeout = time.Second
	usage   = "usage: set_spi_rack <port> <module address> <S4g or D5a> <dac> <value>"
)

func main() {
	// Ctrl-C stops what the instruments do.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, arguments []string) error {
	if len(arguments) != 5 {
		return errors.New(usage)
	}
	module, moduleErr := strconv.ParseUint(arguments[1], 10, 8)
	dac, dacErr := strconv.ParseUint(arguments[3], 10, 8)
	value, valueErr := strconv.ParseFloat(arguments[4], 64)
	if moduleErr != nil || dacErr != nil || valueErr != nil {
		return errors.New(usage)
	}
	address, channel := uint8(module), uint8(dac)

	rack, err := spirack.Connect(ctx, arguments[0], timeout)
	if err != nil {
		return err
	}
	defer rack.Close()
	if err := printRack(ctx, rack); err != nil {
		return err
	}
	if err := rack.AddSpiModule(ctx, address, spirack.ModuleType(arguments[2])); err != nil {
		return err
	}
	isCurrent := strings.EqualFold(arguments[2], string(spirack.S4g))
	unit := "V"
	if isCurrent {
		unit = "A"
	}
	if err := printSpan(ctx, rack, address, channel, unit); err != nil {
		return err
	}
	before, after, err := setAndReadBack(ctx, rack, address, channel, value, isCurrent)
	if err != nil {
		return err
	}
	fmt.Printf("dac %d of module %d: %v %s -> %v %s\n", channel, address, before, unit, after, unit)
	return nil
}

// printRack prints the firmware and the temperature of the rack.
func printRack(ctx context.Context, rack *spirack.SpiRack) error {
	version, err := rack.GetFirmwareVersion(ctx)
	if err != nil {
		return err
	}
	temperature, err := rack.GetTemperature(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("firmware %s, %v °C\n", version, temperature)
	return nil
}

// printSpan prints the range and the step size of a DAC.
func printSpan(ctx context.Context, rack *spirack.SpiRack, address, channel uint8, unit string) error {
	span, err := rack.GetSpan(ctx, address, channel)
	if err != nil {
		return err
	}
	stepsize, err := rack.GetStepsize(ctx, address, channel)
	if err != nil {
		return err
	}
	fmt.Printf("span %s, in steps of %v %s\n", span, stepsize, unit)
	return nil
}

// setAndReadBack sets the current or the voltage of a DAC, and returns what it read before and
// after.
func setAndReadBack(
	ctx context.Context,
	rack *spirack.SpiRack, address, channel uint8, value float64, isCurrent bool,
) (float64, float64, error) {
	get, set := rack.GetVoltage, rack.SetVoltage
	if isCurrent {
		get, set = rack.GetCurrent, rack.SetCurrent
	}
	before, err := get(ctx, address, channel)
	if err != nil {
		return 0, 0, err
	}
	if err := set(ctx, address, channel, value); err != nil {
		return 0, 0, err
	}
	after, err := get(ctx, address, channel)
	return before, after, err
}
