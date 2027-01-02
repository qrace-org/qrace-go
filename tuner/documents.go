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
#include <stdlib.h>
#include "qrace_tuner.h"
*/
import "C"

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"github.com/qrace-org/qrace-go/control"
)

// kind is a type of document the library reads.
type kind int

const (
	deviceConfigKind kind = iota
	nodeConfigKind
	spiConfigKind
	hardwareConfigKind
	limitsKind
	deviceStateKind
)

// names are what the Go types that hold each kind are called.
var names = [...]string{"DeviceConfig", "NodeConfig", "SPIConfig", "HardwareConfig", "Limits", "DeviceState"}

// cFormats are the formats as the library names them.
var cFormats = map[control.Format]C.QraceControlFormat{
	control.JSON: C.QRACE_CONTROL_FORMAT_JSON, control.YAML: C.QRACE_CONTROL_FORMAT_YAML, control.TOML: C.QRACE_CONTROL_FORMAT_TOML,
}

// extensionFormats are the formats of files by their extensions.
var extensionFormats = map[string]control.Format{
	".json": control.JSON, ".yaml": control.YAML, ".yml": control.YAML, ".toml": control.TOML,
}

// document is a document the library has read and checked, which cannot change. Its zero value
// holds none. Copies share the library's handle, which is freed once no copy is left.
type document struct{ handle *handle }

// handle is a document the library holds, shared by the copies of the Go value.
type handle struct {
	pointer unsafe.Pointer
	kind    kind
}

// parse has the library read and check the text of a document.
func parse(k kind, text string, format control.Format) (document, error) {
	cFormat, ok := cFormats[format]
	if !ok {
		return document{}, invalid("the format is %d, and must be control.JSON, YAML or TOML", int(format))
	}
	cText, err := toCString(text, "the "+names[k])
	if err != nil {
		return document{}, err
	}
	defer C.free(unsafe.Pointer(cText))
	var pointer unsafe.Pointer
	if err := call(func() C.QraceTunerStatus { return readText(k, cText, cFormat, &pointer) }); err != nil {
		return document{}, err
	}
	return hold(k, pointer), nil
}

// hold holds a handle the library made, and frees it once nothing refers to it.
func hold(k kind, pointer unsafe.Pointer) document {
	h := &handle{pointer: pointer, kind: k}
	runtime.AddCleanup(h, free, handle{pointer: pointer, kind: k})
	return document{h}
}

// readFile has the library read and check a file of a document, of the format its extension
// names: .json, .yaml, .yml or .toml.
func readFile(k kind, path string) (document, error) {
	format, ok := extensionFormats[strings.ToLower(filepath.Ext(path))]
	if !ok {
		return document{}, invalid("%s: %q is none of .json, .yaml, .yml and .toml", path, filepath.Ext(path))
	}
	text, err := os.ReadFile(path)
	if err != nil {
		return document{}, &Error{Kind: IO, Message: fmt.Sprintf("io error: %v", err)}
	}
	return parse(k, string(text), format)
}

// newDocument has the library read and check a value that marshals to the JSON of a document.
func newDocument(k kind, value json.Marshaler) (document, error) {
	text, err := json.Marshal(value)
	if err != nil {
		return document{}, invalid("the %s cannot be written as JSON: %v", names[k], err)
	}
	return parse(k, string(text), control.JSON)
}

// JSON is the document as the library writes it.
func (d document) JSON() (string, error) {
	return d.write(toJSON)
}

// write gives the text that a writer of the library makes of the document.
func (d document) write(writer func(*handle, **C.char) C.QraceTunerStatus) (string, error) {
	if d.handle == nil {
		return "", invalid("the zero value holds no document: make one with Parse or Read")
	}
	defer runtime.KeepAlive(d.handle)
	var text *C.char
	if err := call(func() C.QraceTunerStatus { return writer(d.handle, &text) }); err != nil {
		return "", err
	}
	return takeString(text), nil
}

// MarshalJSON writes the document; the zero value is an error.
func (d document) MarshalJSON() ([]byte, error) {
	text, err := d.JSON()
	return []byte(text), err
}

// pointer is the library's pointer, or nil for the zero value, which the library takes as none.
// The caller keeps d alive until the library is done with it.
func (d document) pointer() unsafe.Pointer {
	if d.handle == nil {
		return nil
	}
	return d.handle.pointer
}

// readText calls the library's reader for the kind of document.
func readText(k kind, text *C.char, format C.QraceControlFormat, output *unsafe.Pointer) C.QraceTunerStatus {
	switch k {
	case deviceConfigKind:
		return C.qrace_tuner_device_config_read(text, format, (**C.QraceTunerDeviceConfig)(unsafe.Pointer(output)))
	case nodeConfigKind:
		return C.qrace_tuner_node_config_read(text, format, (**C.QraceTunerNodeConfig)(unsafe.Pointer(output)))
	case spiConfigKind:
		return C.qrace_tuner_spi_config_read(text, format, (**C.QraceTunerSpiConfig)(unsafe.Pointer(output)))
	case hardwareConfigKind:
		return C.qrace_tuner_hardware_config_read(text, format, (**C.QraceTunerHardwareConfig)(unsafe.Pointer(output)))
	case limitsKind:
		return C.qrace_tuner_limits_read(text, format, (**C.QraceTunerLimits)(unsafe.Pointer(output)))
	default:
		return C.qrace_tuner_device_state_read(text, format, (**C.QraceTunerDeviceState)(unsafe.Pointer(output)))
	}
}

// toJSON calls the library's JSON writer for the kind of document.
func toJSON(h *handle, json **C.char) C.QraceTunerStatus {
	switch h.kind {
	case deviceConfigKind:
		return C.qrace_tuner_device_config_to_json((*C.QraceTunerDeviceConfig)(h.pointer), json)
	case nodeConfigKind:
		return C.qrace_tuner_node_config_to_json((*C.QraceTunerNodeConfig)(h.pointer), json)
	case spiConfigKind:
		return C.qrace_tuner_spi_config_to_json((*C.QraceTunerSpiConfig)(h.pointer), json)
	case hardwareConfigKind:
		return C.qrace_tuner_hardware_config_to_json((*C.QraceTunerHardwareConfig)(h.pointer), json)
	case limitsKind:
		return C.qrace_tuner_limits_to_json((*C.QraceTunerLimits)(h.pointer), json)
	default:
		return C.qrace_tuner_device_state_to_json((*C.QraceTunerDeviceState)(h.pointer), json)
	}
}

// free calls the library's free for the kind of document.
func free(h handle) {
	switch h.kind {
	case deviceConfigKind:
		C.qrace_tuner_device_config_free((*C.QraceTunerDeviceConfig)(h.pointer))
	case nodeConfigKind:
		C.qrace_tuner_node_config_free((*C.QraceTunerNodeConfig)(h.pointer))
	case spiConfigKind:
		C.qrace_tuner_spi_config_free((*C.QraceTunerSpiConfig)(h.pointer))
	case hardwareConfigKind:
		C.qrace_tuner_hardware_config_free((*C.QraceTunerHardwareConfig)(h.pointer))
	case limitsKind:
		C.qrace_tuner_limits_free((*C.QraceTunerLimits)(h.pointer))
	default:
		C.qrace_tuner_device_state_free((*C.QraceTunerDeviceState)(h.pointer))
	}
}

// DeviceConfig is tergite-tuner's device_config.toml: what is known of each resonator, qubit and
// coupler before tuning. The library reads and checks it where it is made: anything wrong in it
// is an InvalidInput. It cannot change. The zero value holds none, and Open refuses it.
type DeviceConfig struct{ document }

// ParseDeviceConfig reads the text of a device configuration, TOML or JSON.
func ParseDeviceConfig(text string, format control.Format) (DeviceConfig, error) {
	parsed, err := parse(deviceConfigKind, text, format)
	return DeviceConfig{parsed}, err
}

// ReadDeviceConfig reads a device configuration from a file ending in .toml or .json.
func ReadDeviceConfig(path string) (DeviceConfig, error) {
	parsed, err := readFile(deviceConfigKind, path)
	return DeviceConfig{parsed}, err
}

// NodeConfig is tergite-tuner's node_config.toml: values laid over the device state while a node
// runs, by node, then by element or "all". It is checked and held as DeviceConfig is; the zero
// value is none, which a session may be opened with.
type NodeConfig struct{ document }

// ParseNodeConfig reads the text of a node configuration, TOML or JSON.
func ParseNodeConfig(text string, format control.Format) (NodeConfig, error) {
	parsed, err := parse(nodeConfigKind, text, format)
	return NodeConfig{parsed}, err
}

// ReadNodeConfig reads a node configuration from a file ending in .toml or .json.
func ReadNodeConfig(path string) (NodeConfig, error) {
	parsed, err := readFile(nodeConfigKind, path)
	return NodeConfig{parsed}, err
}

// SPIConfig is tergite-tuner's spi_config.toml: the DAC of an SPI rack that biases each coupler,
// and how its current may change. It is checked and held as DeviceConfig is; the zero value is
// none.
type SPIConfig struct{ document }

// ParseSPIConfig reads the text of an SPI configuration, TOML or JSON.
func ParseSPIConfig(text string, format control.Format) (SPIConfig, error) {
	parsed, err := parse(spiConfigKind, text, format)
	return SPIConfig{parsed}, err
}

// ReadSPIConfig reads an SPI configuration from a file ending in .toml or .json.
func ReadSPIConfig(path string) (SPIConfig, error) {
	parsed, err := readFile(spiConfigKind, path)
	return SPIConfig{parsed}, err
}

// Limits are how far a session may go: what is beyond one fails its node before it is played or
// set. They are checked and held as DeviceConfig is; the zero value is none.
type Limits struct{ document }

// ParseLimits reads the text of limits, TOML or JSON.
func ParseLimits(text string, format control.Format) (Limits, error) {
	parsed, err := parse(limitsKind, text, format)
	return Limits{parsed}, err
}

// ReadLimits reads limits from a file ending in .toml or .json.
func ReadLimits(path string) (Limits, error) {
	parsed, err := readFile(limitsKind, path)
	return Limits{parsed}, err
}

// Status is whether an element is calibrated for a node.
type Status string

// The statuses of an element for a node.
const (
	Calibrated    Status = "calibrated"
	NotCalibrated Status = "not_calibrated"
)

// DeviceState is the device state, as tergite-tuner's results.json: each element's values, and
// its status for each node. A session gives it, and a later one may start from it. It is checked
// and held as DeviceConfig is; the zero value is none.
type DeviceState struct {
	document
	values stateValues
}

// stateValues are what of a device state is read from its JSON.
type stateValues struct {
	Transmons map[string]map[string]any    `json:"transmons"`
	Couplers  map[string]map[string]any    `json:"couplers"`
	Statuses  map[string]map[string]Status `json:"cs"`
}

// ParseDeviceState reads the text of a device state, JSON or TOML.
func ParseDeviceState(text string, format control.Format) (DeviceState, error) {
	return newState(parse(deviceStateKind, text, format))
}

// ReadDeviceState reads a device state from a file ending in .json or .toml, such as the
// results.json of a session's output.
func ReadDeviceState(path string) (DeviceState, error) {
	return newState(readFile(deviceStateKind, path))
}

// CalibrationSeed is the state as the text of a calibration seed file, calibration.seed.toml, which
// qrace-runner starts from.
func (s DeviceState) CalibrationSeed() (string, error) {
	return s.write(func(h *handle, text **C.char) C.QraceTunerStatus {
		return C.qrace_tuner_device_state_to_calibration_seed((*C.QraceTunerDeviceState)(h.pointer), text)
	})
}

// newState holds a device state the library made, with its values as the library writes them.
// It takes what parse returns, so it passes err on.
func newState(parsed document, err error) (DeviceState, error) {
	if err != nil {
		return DeviceState{}, err
	}
	text, err := parsed.JSON()
	if err != nil {
		return DeviceState{}, err
	}
	state := DeviceState{document: parsed}
	if err := json.Unmarshal([]byte(text), &state.values); err != nil {
		return DeviceState{}, &Error{Kind: Internal, Message: fmt.Sprintf("internal error: the device state is not valid: %v", err)}
	}
	return state, nil
}

// Transmons are each qubit's values, nested by the segments of their names.
func (s DeviceState) Transmons() map[string]map[string]any { return s.values.Transmons }

// Couplers are each coupler's values, nested as Transmons' are.
func (s DeviceState) Couplers() map[string]map[string]any { return s.values.Couplers }

// Statuses are each element's status by node.
func (s DeviceState) Statuses() map[string]map[string]Status { return s.values.Statuses }
