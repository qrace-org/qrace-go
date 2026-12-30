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

import (
	"encoding/json"
	"fmt"
	"unsafe"
)

// toRun copies what the library gives of a node's run, while it holds it.
func toRun(node string, run *C.QraceTunerRun) (*Run, error) {
	result := &Run{Node: node, Fits: map[string]Fits{}, Failures: map[string]*Error{}}
	if err := addOutcomes(result, run); err != nil {
		return nil, err
	}
	var dataset *C.QraceTunerDataset
	if err := call(func() C.QraceTunerStatus { return C.qrace_tuner_run_get_dataset(run, &dataset) }); err != nil {
		return nil, err
	}
	defer C.qrace_tuner_dataset_free(dataset)
	var err error
	result.Dataset, err = toDataset(dataset)
	return result, err
}

// addOutcomes adds to result each element's fits, or why it is not calibrated.
func addOutcomes(result *Run, run *C.QraceTunerRun) error {
	var count C.size_t
	if err := call(func() C.QraceTunerStatus { return C.qrace_tuner_run_get_count(run, &count) }); err != nil {
		return err
	}
	for i := C.size_t(0); i < count; i++ {
		var outcome C.QraceTunerOutcome
		if err := call(func() C.QraceTunerStatus { return C.qrace_tuner_run_get(run, i, &outcome) }); err != nil {
			return err
		}
		element := C.GoString(outcome.element)
		if outcome.status != C.QRACE_TUNER_OK {
			result.Failures[element] = toError(outcome.status, C.GoString(outcome.message))
			continue
		}
		fits, err := toFitsAt(run, i)
		if err != nil {
			return err
		}
		result.Fits[element] = fits
	}
	return nil
}

// toFitsAt copies the fits of the element at index of a run.
func toFitsAt(run *C.QraceTunerRun, index C.size_t) (Fits, error) {
	var fits *C.QraceTunerFits
	if err := call(func() C.QraceTunerStatus { return C.qrace_tuner_run_get_fits(run, index, &fits) }); err != nil {
		return nil, err
	}
	defer C.qrace_tuner_fits_free(fits)
	return toFits(fits)
}

// toFits copies the fits the library holds.
func toFits(fits *C.QraceTunerFits) (Fits, error) {
	var count C.size_t
	if err := call(func() C.QraceTunerStatus { return C.qrace_tuner_fits_get_count(fits, &count) }); err != nil {
		return nil, err
	}
	result := make(Fits, int(count))
	for i := C.size_t(0); i < count; i++ {
		var fit C.QraceTunerFit
		if err := call(func() C.QraceTunerStatus { return C.qrace_tuner_fits_get(fits, i, &fit) }); err != nil {
			return nil, err
		}
		found := Fit{Value: float64(fit.value)}
		if fit.has_error {
			standard := float64(fit.error)
			found.Error = &standard
		}
		result[C.GoString(fit.name)] = found
	}
	return result, nil
}

// toDataset copies the dataset the library holds.
func toDataset(dataset *C.QraceTunerDataset) (*Dataset, error) {
	var text *C.char
	if err := call(func() C.QraceTunerStatus { return C.qrace_tuner_dataset_get_attributes(dataset, &text) }); err != nil {
		return nil, err
	}
	attributes, err := toAttributes(text)
	if err != nil {
		return nil, err
	}
	axes, err := toAxes(dataset)
	if err != nil {
		return nil, err
	}
	variables, err := toVariables(dataset, axes)
	if err != nil {
		return nil, err
	}
	return &Dataset{Axes: axes, Variables: variables, Attributes: attributes}, nil
}

// toAxes copies a dataset's axes, by name.
func toAxes(dataset *C.QraceTunerDataset) (map[string]Axis, error) {
	var count C.size_t
	if err := call(func() C.QraceTunerStatus { return C.qrace_tuner_dataset_get_axis_count(dataset, &count) }); err != nil {
		return nil, err
	}
	axes := make(map[string]Axis, int(count))
	for i := C.size_t(0); i < count; i++ {
		var axis C.QraceTunerAxis
		if err := call(func() C.QraceTunerStatus { return C.qrace_tuner_dataset_get_axis(dataset, i, &axis) }); err != nil {
			return nil, err
		}
		attributes, err := toAttributes(axis.attributes)
		if err != nil {
			return nil, err
		}
		axes[C.GoString(axis.name)] = Axis{Values: toFloats(axis.values, axis.length), Attributes: attributes}
	}
	return axes, nil
}

// toVariables copies a dataset's variables, by name, shaped by the lengths of its axes.
func toVariables(dataset *C.QraceTunerDataset, axes map[string]Axis) (map[string]Variable, error) {
	var count C.size_t
	if err := call(func() C.QraceTunerStatus { return C.qrace_tuner_dataset_get_variable_count(dataset, &count) }); err != nil {
		return nil, err
	}
	variables := make(map[string]Variable, int(count))
	for i := C.size_t(0); i < count; i++ {
		var variable C.QraceTunerVariable
		if err := call(func() C.QraceTunerStatus { return C.qrace_tuner_dataset_get_variable(dataset, i, &variable) }); err != nil {
			return nil, err
		}
		copied, err := toVariable(&variable, axes)
		if err != nil {
			return nil, err
		}
		variables[C.GoString(variable.name)] = copied
	}
	return variables, nil
}

// toVariable copies one variable, as real or complex values.
func toVariable(variable *C.QraceTunerVariable, axes map[string]Axis) (Variable, error) {
	result := Variable{Axes: toStrings(variable.axes, variable.axis_count)}
	result.Shape = make([]int, len(result.Axes))
	for i, axis := range result.Axes {
		result.Shape[i] = len(axes[axis].Values)
	}
	realParts := toFloats(variable.real, variable.length)
	if variable.imaginary == nil {
		result.Real = realParts
	} else {
		result.Complex = toComplex(realParts, toFloats(variable.imaginary, variable.length))
	}
	var err error
	result.Attributes, err = toAttributes(variable.attributes)
	return result, err
}

// toComplex pairs real and imaginary parts.
func toComplex(realParts, imaginaryParts []float64) []complex128 {
	values := make([]complex128, len(realParts))
	for i := range realParts {
		values[i] = complex(realParts[i], imaginaryParts[i])
	}
	return values
}

// toFloats copies numbers the library holds.
func toFloats(values *C.double, length C.size_t) []float64 {
	if length == 0 {
		return []float64{}
	}
	copied := make([]float64, int(length))
	for i, value := range unsafe.Slice(values, int(length)) {
		copied[i] = float64(value)
	}
	return copied
}

// toStrings copies strings the library holds.
func toStrings(texts **C.char, count C.size_t) []string {
	if count == 0 {
		return []string{}
	}
	copied := make([]string, int(count))
	for i, text := range unsafe.Slice(texts, int(count)) {
		copied[i] = C.GoString(text)
	}
	return copied
}

// toAttributes reads attributes, which the library writes as a JSON object.
func toAttributes(text *C.char) (map[string]any, error) {
	attributes := map[string]any{}
	if err := json.Unmarshal([]byte(C.GoString(text)), &attributes); err != nil {
		return nil, &Error{Kind: Internal, Message: fmt.Sprintf("internal error: attributes are not valid: %v", err)}
	}
	return attributes, nil
}
