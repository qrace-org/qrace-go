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

// Runs a sequence file on one sequencer of a cluster and prints what it acquired.
//
//	go run ./examples/run_sequence 127.0.0.1:5025 4 0 examples/data/cluster/sequence.json
package main

import (
	"context"
	"fmt"
	"maps"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/qrace-org/qrace-go/control/qblox"
)

const (
	timeout = 10 * time.Second
	usage   = "usage: run_sequence <address> <slot> <sequencer> <sequence file>"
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
	if len(arguments) != 4 {
		return fmt.Errorf("invalid input: %s", usage)
	}
	slot, err := parseNumber(arguments[1])
	if err != nil {
		return err
	}
	sequencer, err := parseNumber(arguments[2])
	if err != nil {
		return err
	}
	sequence, err := qblox.ReadSequence(arguments[3])
	if err != nil {
		return err
	}

	cluster, err := qblox.Connect(ctx, arguments[0], timeout)
	if err != nil {
		return err
	}
	defer cluster.Close()
	modules, err := printCluster(cluster)
	if err != nil {
		return err
	}
	status, err := runSequence(ctx, cluster, slot, sequencer, sequence)
	if err != nil {
		return err
	}
	printStatus(slot, sequencer, status)
	if modules[slot].Model != "cluster_qrm" {
		return nil
	}
	return printAcquisitions(ctx, cluster, slot, sequencer)
}

// printCluster prints what the cluster is and holds, and returns its modules by slot.
func printCluster(cluster *qblox.Cluster) (map[uint32]qblox.Module, error) {
	identity, err := cluster.GetIdentity()
	if err != nil {
		return nil, err
	}
	modules, err := cluster.GetModules()
	if err != nil {
		return nil, err
	}
	fmt.Printf("Connected to %s %s (firmware %s)\n", identity.Manufacturer, identity.Model, identity.FirmwareVersion)
	for _, slot := range slices.Sorted(maps.Keys(modules)) {
		fmt.Printf("  slot %d: %s\n", slot, modules[slot].Model)
	}
	return modules, nil
}

// runSequence runs a sequence on one sequencer, and returns its status once it has stopped.
func runSequence(
	ctx context.Context,
	cluster *qblox.Cluster, slot, sequencer uint32, sequence qblox.Sequence,
) (qblox.SequencerStatus, error) {
	var none qblox.SequencerStatus
	if err := cluster.UploadSequence(ctx, slot, sequencer, sequence); err != nil {
		return none, err
	}
	if err := cluster.ArmSequencer(ctx, slot, sequencer); err != nil {
		return none, err
	}
	if err := cluster.StartSequencer(ctx, slot, sequencer); err != nil {
		return none, err
	}
	return cluster.WaitForSequencer(ctx, slot, sequencer, timeout)
}

// printStatus prints a sequencer's state and flags.
func printStatus(slot, sequencer uint32, status qblox.SequencerStatus) {
	flags := slices.Concat(status.InfoFlags, status.WarnFlags, status.ErrFlags)
	fmt.Printf("Sequencer %d in slot %d: %s (%s), flags: %s\n",
		sequencer, slot, status.State, status.Status, strings.Join(flags, ", "))
}

// printAcquisitions prints the integrated bins of what a sequencer acquired.
func printAcquisitions(ctx context.Context, cluster *qblox.Cluster, slot, sequencer uint32) error {
	acquisitions, err := cluster.GetAcquisitions(ctx, slot, sequencer)
	if err != nil {
		return err
	}
	for name, acquisition := range acquisitions {
		bins := acquisition.Acquisition.Bins
		fmt.Printf("%s (index %d): %d bins\n", name, acquisition.Index, len(bins.AvgCnt))
		fmt.Printf("  integration path0: %v\n", bins.Integration.Path0)
		fmt.Printf("  integration path1: %v\n", bins.Integration.Path1)
		fmt.Printf("  avg_cnt: %v\n", bins.AvgCnt)
	}
	return nil
}

func parseNumber(text string) (uint32, error) {
	number, err := strconv.ParseUint(text, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid input: '%s' is not a number; %s", text, usage)
	}
	return uint32(number), nil
}
