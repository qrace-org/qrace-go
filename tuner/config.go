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
	"runtime"
	"time"

	"github.com/qrace-org/qrace-go/control/qblox"
)

// Config is how a session is opened. Its configurations are read and checked where they are made;
// Open checks the rest.
type Config struct {
	// Qubits to tune, numbered from 0 in this order in the device file.
	Qubits []string
	// Couplers to tune; with couplers, SPIConfig and SPIPort are needed.
	Couplers []string
	// DeviceConfig is tergite-tuner's device_config.toml.
	DeviceConfig DeviceConfig
	// NodeConfig is its node_config.toml; the zero value is none.
	NodeConfig NodeConfig
	// HardwareConfig is qblox-scheduler's hardware configuration, as the control library reads it.
	HardwareConfig qblox.HardwareConfig
	// Clusters are each cluster's address, by its name in the hardware configuration.
	Clusters map[string]string
	// SPIConfig is tergite-tuner's spi_config.toml; the zero value is none. It is given with
	// SPIPort.
	SPIConfig SPIConfig
	// SPIPort is the SPI rack's port: a serial port, or socket://HOST:PORT.
	SPIPort string
	// Start is an earlier session's device state; the zero value is none.
	Start DeviceState
	// Output is the run's folder; nothing is written without one.
	Output string
	// Timeout is how long a cluster may take to answer, and to run a program; 60 s if 0.
	Timeout time.Duration
	// DependsOn are the nodes each named node runs after, in place of its own.
	DependsOn map[string][]string
	// Limits are how far the session may go; the zero value is none, which holds nothing back.
	Limits Limits
}

// newConfig makes the configuration as the library takes it, which the caller frees. It holds copies of the
// documents and the texts.
func newConfig(config Config) (*C.QraceTunerSessionConfig, error) {
	memory := &cMemory{}
	defer memory.free()
	// The documents' handles stay the caller's, whose finalizers may not free them before this is done.
	defer runtime.KeepAlive(config)
	qubits, count, err := memory.copyTexts(config.Qubits, "a qubit")
	if err != nil {
		return nil, err
	}
	if config.HardwareConfig == (qblox.HardwareConfig{}) {
		return nil, invalid("there is no HardwareConfig: read one with qblox.ReadHardwareConfig")
	}
	// The two libraries share no memory, so what one checked reaches the other as JSON.
	hardwareConfig, err := newDocument(hardwareConfigKind, config.HardwareConfig)
	if err != nil {
		return nil, err
	}
	defer runtime.KeepAlive(hardwareConfig.handle)
	device := (*C.QraceTunerDeviceConfig)(config.DeviceConfig.pointer())
	hardware := (*C.QraceTunerHardwareConfig)(hardwareConfig.pointer())
	var made *C.QraceTunerSessionConfig
	err = call(func() C.QraceTunerStatus {
		return C.qrace_tuner_session_config_new(qubits, count, device, hardware, &made)
	})
	if err != nil {
		return nil, err
	}
	setters := []func(*C.QraceTunerSessionConfig, *cMemory, Config) error{
		setNodeConfig, setCouplers, setSPI, setStart, setOutput, setTimeout, addClusters, addDependencies,
		setLimits,
	}
	for _, set := range setters {
		if err := set(made, memory, config); err != nil {
			C.qrace_tuner_session_config_free(made)
			return nil, err
		}
	}
	return made, nil
}

// setNodeConfig gives the session how its nodes are run, if the program says so.
func setNodeConfig(made *C.QraceTunerSessionConfig, _ *cMemory, config Config) error {
	nodes := (*C.QraceTunerNodeConfig)(config.NodeConfig.pointer())
	if nodes == nil {
		return nil
	}
	return call(func() C.QraceTunerStatus { return C.qrace_tuner_session_config_set_node_config(made, nodes) })
}

// setLimits gives the session how far it may go, if the program says so.
func setLimits(made *C.QraceTunerSessionConfig, _ *cMemory, config Config) error {
	limits := (*C.QraceTunerLimits)(config.Limits.pointer())
	if limits == nil {
		return nil
	}
	return call(func() C.QraceTunerStatus { return C.qrace_tuner_session_config_set_limits(made, limits) })
}

// setCouplers gives the session the couplers to tune.
func setCouplers(made *C.QraceTunerSessionConfig, memory *cMemory, config Config) error {
	couplers, count, err := memory.copyTexts(config.Couplers, "a coupler")
	if err != nil {
		return err
	}
	return call(func() C.QraceTunerStatus {
		return C.qrace_tuner_session_config_set_couplers(made, couplers, count)
	})
}

// setSPI gives the session its SPI rack, if it has one.
func setSPI(made *C.QraceTunerSessionConfig, memory *cMemory, config Config) error {
	spi := (*C.QraceTunerSpiConfig)(config.SPIConfig.pointer())
	port, err := memory.copyOptionalText(config.SPIPort, "the SPI port")
	if err != nil || (spi == nil && port == nil) {
		return err
	}
	if spi == nil || port == nil {
		return invalid("an SPI configuration needs the port of its rack, and a port its configuration")
	}
	return call(func() C.QraceTunerStatus { return C.qrace_tuner_session_config_set_spi(made, spi, port) })
}

// setStart gives the session what an earlier one found, if the program has it.
func setStart(made *C.QraceTunerSessionConfig, _ *cMemory, config Config) error {
	start := (*C.QraceTunerDeviceState)(config.Start.pointer())
	if start == nil {
		return nil
	}
	return call(func() C.QraceTunerStatus { return C.qrace_tuner_session_config_set_start(made, start) })
}

// setOutput gives the session the folder to write to, if there is one.
func setOutput(made *C.QraceTunerSessionConfig, memory *cMemory, config Config) error {
	output, err := memory.copyOptionalText(config.Output, "the output")
	if err != nil || output == nil {
		return err
	}
	return call(func() C.QraceTunerStatus { return C.qrace_tuner_session_config_set_output(made, output) })
}

// setTimeout gives the session how long a cluster may take to answer, if the program says so.
func setTimeout(made *C.QraceTunerSessionConfig, _ *cMemory, config Config) error {
	if config.Timeout == 0 {
		return nil
	}
	if config.Timeout < time.Millisecond {
		return invalid("the timeout is %v, not from 1 ms", config.Timeout)
	}
	timeout := C.uint64_t(config.Timeout.Milliseconds())
	return call(func() C.QraceTunerStatus { return C.qrace_tuner_session_config_set_timeout(made, timeout) })
}

// addClusters gives the session each cluster's name and address.
func addClusters(made *C.QraceTunerSessionConfig, memory *cMemory, config Config) error {
	for name, address := range config.Clusters {
		cName, err := memory.copyText(name, "a cluster's name")
		if err != nil {
			return err
		}
		cAddress, err := memory.copyText(address, "a cluster's address")
		if err != nil {
			return err
		}
		err = call(func() C.QraceTunerStatus {
			return C.qrace_tuner_session_config_add_cluster(made, cName, cAddress)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// addDependencies gives the session the nodes that each node runs after, where the program says so.
func addDependencies(made *C.QraceTunerSessionConfig, memory *cMemory, config Config) error {
	for node, nodes := range config.DependsOn {
		cNode, err := memory.copyText(node, "a node")
		if err != nil {
			return err
		}
		names, count, err := memory.copyTexts(nodes, "a node")
		if err != nil {
			return err
		}
		err = call(func() C.QraceTunerStatus {
			return C.qrace_tuner_session_config_add_dependency(made, cNode, names, count)
		})
		if err != nil {
			return err
		}
	}
	return nil
}
