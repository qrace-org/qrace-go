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

package tuner

/*
#include "qrace_tuner.h"
*/
import "C"

import "context"

// Event is whether a node of a tune is starting or has ended.
type Event int

// The events of a tune.
const (
	Started Event = iota
	Finished
)

// String names the event, as in "started".
func (e Event) String() string {
	if e == Started {
		return "started"
	}
	return "finished"
}

// Progress is a node of a tune starting (Started) for its elements, or ending (Finished), when Run
// holds its fits, failures and dataset.
type Progress struct {
	Event    Event
	Node     string
	Elements []string
	Run      *Run
}

// runTune goes through a tune from event to event, tells onProgress of each, if it is not nil, and gives the run of
// each node that ended. Once ctx is done, no further node starts.
func runTune(ctx context.Context, tune *C.QraceTunerTune, onProgress func(Progress)) ([]*Run, error) {
	var runs []*Run
	for {
		if ctx.Err() != nil {
			return runs, ctx.Err()
		}
		var hasEvent C.bool
		err := call(func() C.QraceTunerStatus { return C.qrace_tuner_tune_advance(tune, &hasEvent) })
		if err != nil || !bool(hasEvent) {
			return runs, err
		}
		progress, err := toProgress(tune)
		if err != nil {
			return runs, err
		}
		if progress.Run != nil {
			runs = append(runs, progress.Run)
		}
		if onProgress != nil {
			onProgress(progress)
		}
	}
}

// toProgress copies the event a tune is at.
func toProgress(tune *C.QraceTunerTune) (Progress, error) {
	var event C.QraceTunerEvent
	if err := call(func() C.QraceTunerStatus { return C.qrace_tuner_tune_get_event(tune, &event) }); err != nil {
		return Progress{}, err
	}
	progress := Progress{Node: C.GoString(event.node), Elements: toStrings(event.elements, event.element_count)}
	if event.kind == C.QRACE_TUNER_STARTED {
		return progress, nil
	}
	var run *C.QraceTunerRun
	if err := call(func() C.QraceTunerStatus { return C.qrace_tuner_tune_get_run(tune, &run) }); err != nil {
		return Progress{}, err
	}
	defer C.qrace_tuner_run_free(run)
	var err error
	progress.Event = Finished
	progress.Run, err = toRun(progress.Node, run)
	return progress, err
}
