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

// Package twin starts the twin of qrace-control: a chip behind an emulated cluster and SPI racks,
// which a test connects to as to real instruments.
package twin

/*
#cgo CFLAGS: -I${SRCDIR}/../internal/native/twin
#include <stdlib.h>
#include "qrace_twin.h"
*/
import "C"

import (
	"maps"
	"runtime"
	"slices"
	"strings"
	"sync"
	"unsafe"

	"github.com/qrace-org/qrace-go/control"
	"github.com/qrace-org/qrace-go/control/internal/input"
	_ "github.com/qrace-org/qrace-go/control/internal/native/twin"
)

var moduleTypes = map[ModuleType]C.QraceTwinModuleType{
	QCM: C.QRACE_TWIN_QCM, QCMRF: C.QRACE_TWIN_QCM_RF, QRM: C.QRACE_TWIN_QRM, QRMRF: C.QRACE_TWIN_QRM_RF, QTM: C.QRACE_TWIN_QTM,
}

// Options says how a twin is started. Every field may be left at its zero value.
type Options struct {
	// Cluster is the name the wiring gives the cluster; "cluster" by default.
	Cluster string
	// Port is the cluster's local port; 0 picks a free one.
	Port uint16
	// Seed is what the noise starts from, in place of the chip's NoiseSeed.
	Seed *uint64
	// Modules gives a module type by slot. Each other slot the wiring names gets the module it
	// needs.
	Modules map[uint32]ModuleType
	// IDN is the answer to *IDN?.
	IDN string
	// OtherClusters are the further clusters of a twin of several, by the names the wiring gives
	// them, besides Cluster.
	OtherClusters map[string]ClusterOptions
}

// ClusterOptions says how a further cluster of a twin is started. Every field may be left at its
// zero value.
type ClusterOptions struct {
	// Port is its local port; 0 picks a free one.
	Port uint16
	// Modules gives a module type by slot, as Options.Modules does those of Options.Cluster.
	Modules map[uint32]ModuleType
}

// Addresses are where a twin's instruments listen.
type Addresses struct {
	// Cluster is HOST:PORT, which qblox.Connect takes.
	Cluster string `json:"cluster"`
	// Racks are by name, each socket://HOST:PORT, which spirack.Connect takes.
	Racks map[string]string `json:"racks"`
	// OtherClusters are the further clusters, by name, each HOST:PORT.
	OtherClusters map[string]string `json:"other_clusters"`
}

// Twin is a running twin. Its methods are safe for use by several goroutines at once.
type Twin struct {
	mutex   sync.Mutex
	handle  *C.QraceControlTwin
	cleanup runtime.Cleanup
}

// Start starts a twin of a chip and the wiring of the instruments to it, on free local ports.
// It refuses a chip or a wiring that Validate refuses, and one that do not fit each other.
func Start(chip Chip, wiring Wiring, settings Options) (*Twin, error) {
	cChip, err := newChip(chip)
	if err != nil {
		return nil, err
	}
	defer C.qrace_twin_chip_free(cChip)
	cWiring, err := newWiring(wiring)
	if err != nil {
		return nil, err
	}
	defer C.qrace_twin_wiring_free(cWiring)
	options, err := newOptions(settings)
	if err != nil {
		return nil, err
	}
	defer options.free()

	var handle *C.QraceControlTwin
	err = call(func() C.QraceTwinStatus { return C.qrace_twin_start(cChip, cWiring, options.options, &handle) })
	if err != nil {
		return nil, err
	}
	return newTwin(handle), nil
}

// newTwin takes over a handle of the library's, which is stopped once nothing refers to the
// twin.
func newTwin(handle *C.QraceControlTwin) *Twin {
	twin := &Twin{handle: handle}
	// The cleanup is given the handle, not the twin: what refers to the twin keeps it alive.
	twin.cleanup = runtime.AddCleanup(twin, func(handle *C.QraceControlTwin) { C.qrace_twin_stop(handle) }, handle)
	return twin
}

// cOptions are options in C memory, as the library takes them.
type cOptions struct {
	cMemory
	options *C.QraceTwinOptions
}

func newOptions(settings Options) (*cOptions, error) {
	made := &cOptions{}
	if err := made.fill(settings); err != nil {
		made.free()
		return nil, err
	}
	return made, nil
}

func (o *cOptions) fill(settings Options) error {
	o.options = (*C.QraceTwinOptions)(o.allocate(C.sizeof_QraceTwinOptions))
	o.options.port = C.uint16_t(settings.Port)
	o.options.seed = o.uint64(settings.Seed)
	var err error
	o.options.modules, o.options.module_count, err = o.modules(settings.Modules)
	if err != nil {
		return err
	}
	o.options.other_clusters, o.options.other_cluster_count, err = o.otherClusters(settings.OtherClusters)
	if err != nil {
		return err
	}
	if o.options.cluster, err = o.optionalText("cluster", settings.Cluster); err != nil {
		return err
	}
	o.options.idn, err = o.optionalText("idn", settings.IDN)
	return err
}

// otherClusters lays out the further clusters, in the order of their names; null if there are
// none.
func (o *cOptions) otherClusters(given map[string]ClusterOptions) (*C.QraceTwinCluster, C.size_t, error) {
	if len(given) == 0 {
		return nil, 0, nil
	}
	others := newArray[C.QraceTwinCluster](&o.cMemory, len(given))
	for index, name := range slices.Sorted(maps.Keys(given)) {
		other := &others[index]
		var err error
		if other.name, err = o.text("cluster", name); err != nil {
			return nil, 0, err
		}
		other.port = C.uint16_t(given[name].Port)
		other.modules, other.module_count, err = o.modules(given[name].Modules)
		if err != nil {
			return nil, 0, err
		}
	}
	return unsafe.SliceData(others), C.size_t(len(others)), nil
}

// optionalText copies a string for C; null if it is empty.
func (o *cOptions) optionalText(name, value string) (*C.char, error) {
	if value == "" {
		return nil, nil
	}
	return o.text(name, value)
}

// modules lays out module types by slot, in the order of the slots; null if there are none.
func (o *cOptions) modules(given map[uint32]ModuleType) (*C.QraceTwinModule, C.size_t, error) {
	if len(given) == 0 {
		return nil, 0, nil
	}
	modules := newArray[C.QraceTwinModule](&o.cMemory, len(given))
	for index, slot := range slices.Sorted(maps.Keys(given)) {
		name := given[slot]
		moduleType, ok := moduleTypes[name]
		if !ok {
			return nil, 0, input.Invalid("the module %q of slot %d is not one of qcm, qcm-rf, qrm, qrm-rf and qtm", name, slot)
		}
		modules[index] = C.QraceTwinModule{slot: C.uint32_t(slot), module_type: uint32(moduleType)}
	}
	return unsafe.SliceData(modules), C.size_t(len(modules)), nil
}

// Addresses returns where its instruments listen.
func (t *Twin) Addresses() (Addresses, error) {
	if t == nil {
		return Addresses{}, input.Invalid("the twin was never started")
	}
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if t.handle == nil {
		return Addresses{}, input.Invalid("the twin is stopped")
	}
	var addresses C.QraceTwinAddresses
	if err := call(func() C.QraceTwinStatus { return C.qrace_twin_get_addresses(t.handle, &addresses) }); err != nil {
		return Addresses{}, err
	}
	return getAddresses(&addresses), nil
}

// getAddresses copies the library's addresses into Go.
func getAddresses(addresses *C.QraceTwinAddresses) Addresses {
	copied := Addresses{
		Cluster:       C.GoString(addresses.cluster),
		Racks:         map[string]string{},
		OtherClusters: map[string]string{},
	}
	for _, rack := range unsafe.Slice(addresses.racks, addresses.rack_count) {
		copied.Racks[C.GoString(rack.name)] = C.GoString(rack.address)
	}
	for _, cluster := range unsafe.Slice(addresses.other_clusters, addresses.other_cluster_count) {
		copied.OtherClusters[C.GoString(cluster.name)] = C.GoString(cluster.address)
	}
	return copied
}

// Stop stops its instruments. Stopping twice, or a nil twin, does nothing. A twin that is not
// stopped is stopped once nothing refers to it.
func (t *Twin) Stop() {
	if t == nil {
		return
	}
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if t.handle != nil {
		t.cleanup.Stop()
		C.qrace_twin_stop(t.handle)
		t.handle = nil
	}
}

// call runs a function of the C ABI and turns its failure into a *control.Error.
func call(action func() C.QraceTwinStatus) error {
	// The message of a failure is kept per thread, and a goroutine may change threads
	// between two calls into C.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	status := action()
	if status == C.QRACE_TWIN_OK {
		return nil
	}
	kind := control.Internal
	switch status {
	case C.QRACE_TWIN_INVALID_INPUT:
		kind = control.InvalidInput
	case C.QRACE_TWIN_LISTEN_ERROR:
		kind = control.Connection
	}
	return &control.Error{Kind: kind, Message: C.GoString(C.qrace_twin_last_error_message())}
}

// newText copies text for C, refusing a zero byte, where C would end it early.
func newText(name, text string) (*C.char, error) {
	if strings.ContainsRune(text, 0) {
		return nil, input.Invalid("'%s' holds a zero byte", name)
	}
	return C.CString(text), nil
}
