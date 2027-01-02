/*
 * This code is part of qrace.
 *
 * (C) Copyright Chalmers Next Labs AB 2026
 *
 * This code is licensed under the Apache License, Version 2.0. You may
 * obtain a copy of this license in the LICENSE file in the root directory
 * of this source tree or at http://www.apache.org/licenses/LICENSE-2.0.
 *
 * Any modifications or derivative works of this code must retain this
 * copyright notice, and modified files need to carry a notice indicating
 * that they have been altered from the originals.
 */

/* Generated from the Rust source by cbindgen. Do not edit: see CONTRIBUTING.md. */

#ifndef QRACE_TUNER_H
#define QRACE_TUNER_H

#include <stdarg.h>
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <stdlib.h>

#ifndef QRACE_CONTROL_FORMAT_DEFINED
#define QRACE_CONTROL_FORMAT_DEFINED
/* How the text of a document is written. Defined alike in qrace_control.h and qrace_twin.h. */
typedef enum QraceControlFormat {
  QRACE_CONTROL_FORMAT_JSON = 0,
  QRACE_CONTROL_FORMAT_YAML = 1,
  QRACE_CONTROL_FORMAT_TOML = 2,
} QraceControlFormat;
#endif

// What a function did: `QRACE_TUNER_OK`, or why it failed, which `qrace_tuner_last_error_message` says.
enum QraceTunerStatus
#if defined(__cplusplus) || __STDC_VERSION__ >= 202311L
  : int32_t
#endif // defined(__cplusplus) || __STDC_VERSION__ >= 202311L
 {
  QRACE_TUNER_OK = 0,
  // An instrument could not be reached, or the connection broke.
  QRACE_TUNER_CONNECTION_ERROR = 1,
  // An instrument did not answer in time.
  QRACE_TUNER_TIMEOUT = 2,
  // An instrument answered with something its protocol does not allow.
  QRACE_TUNER_PROTOCOL_ERROR = 3,
  // An instrument reported an error of its own.
  QRACE_TUNER_INSTRUMENT_ERROR = 4,
  // An instrument, or something asked of it, is not supported.
  QRACE_TUNER_UNSUPPORTED = 5,
  // The caller passed a value that cannot be used.
  QRACE_TUNER_INVALID_INPUT = 6,
  // A fault in qrace-tuner itself.
  QRACE_TUNER_INTERNAL_ERROR = 7,
  // The caller stopped what was being done before it was done.
  QRACE_TUNER_STOPPED = 8,
  // A file could not be read or written.
  QRACE_TUNER_IO_ERROR = 9,
  // An analysis could not find what it looks for.
  QRACE_TUNER_ANALYSIS_FAILED = 10,
};
#ifndef __cplusplus
#if __STDC_VERSION__ >= 202311L
typedef enum QraceTunerStatus QraceTunerStatus;
#else
typedef int32_t QraceTunerStatus;
#endif // __STDC_VERSION__ >= 202311L
#endif // __cplusplus

// Whether a node of a tune is starting or has ended.
typedef enum QraceTunerEventKind {
  QRACE_TUNER_STARTED = 0,
  QRACE_TUNER_FINISHED = 1,
} QraceTunerEventKind;

#if defined(QRACE_TUNER_TWIN)
// The type of a module of a twin's cluster.
typedef enum QraceTunerModuleType {
#if defined(QRACE_TUNER_TWIN)
  QRACE_TUNER_QCM = 0,
#endif
#if defined(QRACE_TUNER_TWIN)
  QRACE_TUNER_QCM_RF = 1,
#endif
#if defined(QRACE_TUNER_TWIN)
  QRACE_TUNER_QRM = 2,
#endif
#if defined(QRACE_TUNER_TWIN)
  QRACE_TUNER_QRM_RF = 3,
#endif
#if defined(QRACE_TUNER_TWIN)
  QRACE_TUNER_QTM = 4,
#endif
} QraceTunerModuleType;
#endif

// What a node measured: its axes and variables by name, and what it was run with.
typedef struct QraceTunerDataset QraceTunerDataset;

// tergite-tuner's `device_config.toml`, checked.
typedef struct QraceTunerDeviceConfig QraceTunerDeviceConfig;

// The device state, as tergite-tuner's `results.json`: each element's values, and its status per node.
typedef struct QraceTunerDeviceState QraceTunerDeviceState;

// The values an analysis found of one element, by name.
typedef struct QraceTunerFits QraceTunerFits;

// A qblox-scheduler hardware configuration, checked as qrace-control checks it.
typedef struct QraceTunerHardwareConfig QraceTunerHardwareConfig;

// How far a session may go, checked.
typedef struct QraceTunerLimits QraceTunerLimits;

// tergite-tuner's `node_config.toml`, checked.
typedef struct QraceTunerNodeConfig QraceTunerNodeConfig;

// What a node found of each element, and what it measured, from `qrace_tuner_run_node` or a tune.
typedef struct QraceTunerRun QraceTunerRun;

// A calibration session: the device state, and the clusters it opened.
typedef struct QraceTunerSession QraceTunerSession;

// What a session is opened with: the qubits, the configurations, and where the instruments are. It is set up
// by one thread at a time.
typedef struct QraceTunerSessionConfig QraceTunerSessionConfig;

// tergite-tuner's `spi_config.toml`, checked.
typedef struct QraceTunerSpiConfig QraceTunerSpiConfig;

// A tune of a session, or nodes of it run in order, as it goes from event to event. It is used by one thread at a
// time.
typedef struct QraceTunerTune QraceTunerTune;

#if defined(QRACE_TUNER_TWIN)
// A running twin.
typedef struct QraceTunerTwin QraceTunerTwin;
#endif

#if defined(QRACE_TUNER_TWIN)
// A chip of the twin, checked: each value in its range, and its names matching.
typedef struct QraceTunerTwinChip QraceTunerTwinChip;
#endif

#if defined(QRACE_TUNER_TWIN)
// How the twin's instruments are wired to a chip, checked as far as it can be without the chip and the
// cluster, which starting a twin checks.
typedef struct QraceTunerTwinWiring QraceTunerTwinWiring;
#endif

// One element of a run: `QRACE_TUNER_OK` with a null `message`, or the status and the message of why it is not
// calibrated. Its pointers are valid until the run is freed.
typedef struct QraceTunerOutcome {
  const char *element;
  QraceTunerStatus status;
  const char *message;
} QraceTunerOutcome;

// A value an analysis found, with its standard error if the fit gives one. `name` is valid until what holds
// it is freed.
typedef struct QraceTunerFit {
  const char *name;
  double value;
  // The standard error, if `has_error`.
  double error;
  bool has_error;
} QraceTunerFit;

// What a sweep steps through. Its pointers are valid until what holds the dataset is freed.
typedef struct QraceTunerAxis {
  const char *name;
  const double *values;
  size_t length;
  // Its attributes, a JSON object.
  const char *attributes;
} QraceTunerAxis;

// What was measured over the axes it names, in C order, the last axis varying fastest: `length` is the
// product of their lengths. `imaginary` is null for a real variable. Its pointers are valid until what
// holds the dataset is freed.
typedef struct QraceTunerVariable {
  const char *name;
  const char *const *axes;
  size_t axis_count;
  const double *real;
  const double *imaginary;
  size_t length;
  // Its attributes, a JSON object.
  const char *attributes;
} QraceTunerVariable;

// A node of a tune starting, for its elements, or ending. Its pointers are valid until the tune's next event is
// asked for.
typedef struct QraceTunerEvent {
  enum QraceTunerEventKind kind;
  const char *node;
  // The qubits or couplers the node runs for, or ran for.
  const char *const *elements;
  size_t element_count;
} QraceTunerEvent;

#if defined(QRACE_TUNER_TWIN)
// A module of a twin's cluster, in a slot.
typedef struct QraceTunerModule {
  uint32_t slot;
  enum QraceTunerModuleType module_type;
} QraceTunerModule;
#endif

#if defined(QRACE_TUNER_TWIN)
// How a twin is started. Zeros and nulls are the defaults.
typedef struct QraceTunerTwinOptions {
  // The name the wiring gives the cluster; `cluster` if null.
  const char *cluster;
  // The cluster's local port; 0 picks a free one.
  uint16_t port;
  // What the noise starts from, in place of the chip's `noise_seed`; the chip's if null.
  const uint64_t *seed;
  // `module_count` modules, each in a slot the wiring would give another module. Each other slot the
  // wiring names gets the module it needs.
  const struct QraceTunerModule *modules;
  size_t module_count;
  // The answer to `*IDN?`; that of a cluster if null.
  const char *idn;
} QraceTunerTwinOptions;
#endif

#if defined(QRACE_TUNER_TWIN)
// An SPI rack of a twin, by the name the wiring gives it, and its port, `socket://HOST:PORT`.
typedef struct QraceTunerRack {
  const char *name;
  const char *port;
} QraceTunerRack;
#endif

#ifdef __cplusplus
extern "C" {
#endif // __cplusplus

// The reason the calling thread's last call failed. It is never null, and the library owns it: do not free
// it. It is valid until the thread next calls the library, and a call that succeeds leaves it as it was.
const char *qrace_tuner_last_error_message(void);

// Frees a string the library returned. Null is ignored.
//
// # Safety
//
// `text` is null, or a string an output of this library returned that is not yet freed.
void qrace_tuner_free_string(char *text);

// Makes the configuration of a session for these qubits, numbered from 0 in this order in the device file.
// The address of each cluster of the hardware configuration is still to be added. The documents are copied:
// they may be freed once it returns. Free it with `qrace_tuner_session_config_free`.
//
// # Safety
//
// `qubits` points to `qubit_count` zero-terminated strings; `device_config` and `hardware_config` are live
// handles of their types; `config` can be written to.
QraceTunerStatus qrace_tuner_session_config_new(const char *const *qubits,
                                                size_t qubit_count,
                                                const struct QraceTunerDeviceConfig *device_config,
                                                const struct QraceTunerHardwareConfig *hardware_config,
                                                struct QraceTunerSessionConfig **config);

// Says at which address a cluster of the hardware configuration is, `HOST` or `HOST:PORT`.
//
// # Safety
//
// `config` is a live configuration, and `name` and `address` are zero-terminated strings.
QraceTunerStatus qrace_tuner_session_config_add_cluster(struct QraceTunerSessionConfig *config,
                                                        const char *name,
                                                        const char *address);

// Sets how each node is run, in place of the defaults.
//
// # Safety
//
// `config` is a live configuration, and `node_config` a live handle.
QraceTunerStatus qrace_tuner_session_config_set_node_config(struct QraceTunerSessionConfig *config,
                                                            const struct QraceTunerNodeConfig *node_config);

// Sets the couplers to tune, each of two of the qubits. They need `qrace_tuner_session_config_set_spi`.
//
// # Safety
//
// `config` is a live configuration, and `couplers` points to `coupler_count` zero-terminated strings.
QraceTunerStatus qrace_tuner_session_config_set_couplers(struct QraceTunerSessionConfig *config,
                                                         const char *const *couplers,
                                                         size_t coupler_count);

// Sets where the couplers' currents come from: which DAC biases each, and the port of the SPI rack, a serial
// port or `socket://HOST:PORT`.
//
// # Safety
//
// `config` is a live configuration, `spi_config` a live handle, and `spi_port` a zero-terminated string.
QraceTunerStatus qrace_tuner_session_config_set_spi(struct QraceTunerSessionConfig *config,
                                                    const struct QraceTunerSpiConfig *spi_config,
                                                    const char *spi_port);

// Sets what an earlier session found, laid over the device configuration.
//
// # Safety
//
// `config` is a live configuration, and `start` a live handle.
QraceTunerStatus qrace_tuner_session_config_set_start(struct QraceTunerSessionConfig *config,
                                                      const struct QraceTunerDeviceState *start);

// Sets the folder that what the session measures and finds is written to. Nothing is written without one.
//
// # Safety
//
// `config` is a live configuration, and `output` a zero-terminated string.
QraceTunerStatus qrace_tuner_session_config_set_output(struct QraceTunerSessionConfig *config,
                                                       const char *output);

// Sets how long a cluster may take to answer, and to run a program beyond how long it plays: 60,000 ms if
// this is not called.
//
// # Safety
//
// `config` is a live configuration.
QraceTunerStatus qrace_tuner_session_config_set_timeout(struct QraceTunerSessionConfig *config,
                                                        uint64_t timeout_ms);

// Sets the nodes that `node` runs after, in place of those it runs after in the graph.
//
// # Safety
//
// `config` is a live configuration, `node` a zero-terminated string, and `nodes` points to `node_count`
// zero-terminated strings.
QraceTunerStatus qrace_tuner_session_config_add_dependency(struct QraceTunerSessionConfig *config,
                                                           const char *node,
                                                           const char *const *nodes,
                                                           size_t node_count);

// Sets how far the session may go: what is beyond a limit fails its node before it is played or set.
//
// # Safety
//
// `config` is a live configuration, and `limits` a live handle.
QraceTunerStatus qrace_tuner_session_config_set_limits(struct QraceTunerSessionConfig *config,
                                                       const struct QraceTunerLimits *limits);

// Frees the configuration of a session. Null is ignored.
//
// # Safety
//
// `config` is null, or a configuration `qrace_tuner_session_config_new` gave that was not freed before.
void qrace_tuner_session_config_free(struct QraceTunerSessionConfig *config);

// Reads a device configuration from TOML or JSON text, and checks it.
//
// On success `*config` is a handle to free with `qrace_tuner_device_config_free`; on failure it is null.
// Text that is not a device configuration, or a format it is not read from, is `QRACE_TUNER_INVALID_INPUT`.
//
// # Safety
//
// `text` is a zero-terminated string, `format` one of `QraceControlFormat`, and `config` can be written to.
QraceTunerStatus qrace_tuner_device_config_read(const char *text,
                                                QraceControlFormat format,
                                                struct QraceTunerDeviceConfig **config);

// Writes a device configuration to `*json`, each element with its `all` section under it. Free it with
// `qrace_tuner_free_string`.
//
// # Safety
//
// `config` is a handle from `qrace_tuner_device_config_read`, and `json` can be written to.
QraceTunerStatus qrace_tuner_device_config_to_json(const struct QraceTunerDeviceConfig *config,
                                                   char **json);

// Frees a device configuration. Null is ignored.
//
// # Safety
//
// `config` is null or a handle that was not freed before.
void qrace_tuner_device_config_free(struct QraceTunerDeviceConfig *config);

// Reads a node configuration from TOML or JSON text, as `qrace_tuner_device_config_read` reads a device
// configuration. Free it with `qrace_tuner_node_config_free`.
//
// # Safety
//
// As for `qrace_tuner_device_config_read`.
QraceTunerStatus qrace_tuner_node_config_read(const char *text,
                                              QraceControlFormat format,
                                              struct QraceTunerNodeConfig **config);

// Writes a node configuration to `*json`. Free it with `qrace_tuner_free_string`.
//
// # Safety
//
// `config` is a handle from `qrace_tuner_node_config_read`, and `json` can be written to.
QraceTunerStatus qrace_tuner_node_config_to_json(const struct QraceTunerNodeConfig *config,
                                                 char **json);

// Frees a node configuration. Null is ignored.
//
// # Safety
//
// `config` is null or a handle that was not freed before.
void qrace_tuner_node_config_free(struct QraceTunerNodeConfig *config);

// Reads an SPI configuration from TOML or JSON text, as `qrace_tuner_device_config_read` reads a device
// configuration: each DAC's module, number, ramp and limit, in their ranges. Free it with
// `qrace_tuner_spi_config_free`.
//
// # Safety
//
// As for `qrace_tuner_device_config_read`.
QraceTunerStatus qrace_tuner_spi_config_read(const char *text,
                                             QraceControlFormat format,
                                             struct QraceTunerSpiConfig **config);

// Writes an SPI configuration to `*json`, each DAC with its ramp and limit. Free it with
// `qrace_tuner_free_string`.
//
// # Safety
//
// `config` is a handle from `qrace_tuner_spi_config_read`, and `json` can be written to.
QraceTunerStatus qrace_tuner_spi_config_to_json(const struct QraceTunerSpiConfig *config,
                                                char **json);

// Frees an SPI configuration. Null is ignored.
//
// # Safety
//
// `config` is null or a handle that was not freed before.
void qrace_tuner_spi_config_free(struct QraceTunerSpiConfig *config);

// Reads a hardware configuration from JSON or YAML text, and checks it as qrace-control's
// `qrace_control_hardware_config_read` does. Free it with `qrace_tuner_hardware_config_free`.
//
// # Safety
//
// As for `qrace_tuner_device_config_read`.
QraceTunerStatus qrace_tuner_hardware_config_read(const char *text,
                                                  QraceControlFormat format,
                                                  struct QraceTunerHardwareConfig **config);

// Writes a hardware configuration to `*json`. Free it with `qrace_tuner_free_string`.
//
// # Safety
//
// `config` is a handle from `qrace_tuner_hardware_config_read`, and `json` can be written to.
QraceTunerStatus qrace_tuner_hardware_config_to_json(const struct QraceTunerHardwareConfig *config,
                                                     char **json);

// Frees a hardware configuration. Null is ignored.
//
// # Safety
//
// `config` is null or a handle that was not freed before.
void qrace_tuner_hardware_config_free(struct QraceTunerHardwareConfig *config);

// Reads limits from TOML or JSON text, as `qrace_tuner_device_config_read` reads a device
// configuration. Free them with `qrace_tuner_limits_free`.
//
// # Safety
//
// As for `qrace_tuner_device_config_read`.
QraceTunerStatus qrace_tuner_limits_read(const char *text,
                                         QraceControlFormat format,
                                         struct QraceTunerLimits **limits);

// Writes limits to `*json`. Free it with `qrace_tuner_free_string`.
//
// # Safety
//
// `limits` is a handle from `qrace_tuner_limits_read`, and `json` can be written to.
QraceTunerStatus qrace_tuner_limits_to_json(const struct QraceTunerLimits *limits, char **json);

// Frees limits. Null is ignored.
//
// # Safety
//
// `limits` is null or a handle that was not freed before.
void qrace_tuner_limits_free(struct QraceTunerLimits *limits);

// Reads a device state from JSON, as a run's `results.json`, or TOML text, and checks it: its elements'
// values, and each status `calibrated` or `not_calibrated`. Free it with `qrace_tuner_device_state_free`.
//
// # Safety
//
// As for `qrace_tuner_device_config_read`.
QraceTunerStatus qrace_tuner_device_state_read(const char *text,
                                               QraceControlFormat format,
                                               struct QraceTunerDeviceState **state);

// Writes a device state to `*json`, as a run's `results.json`. Free it with `qrace_tuner_free_string`.
//
// # Safety
//
// `state` is a handle of a device state, and `json` can be written to.
QraceTunerStatus qrace_tuner_device_state_to_json(const struct QraceTunerDeviceState *state,
                                                  char **json);

// Writes a device state to `*toml` as a calibration seed file, `calibration.seed.toml`, which qrace-runner starts from.
// The couplers are numbered from 0, in the order of their names. Free it with `qrace_tuner_free_string`.
//
// # Safety
//
// `state` is a handle of a device state, and `toml` can be written to.
QraceTunerStatus qrace_tuner_device_state_to_calibration_seed(const struct QraceTunerDeviceState *state,
                                                              char **toml);

// Frees a device state. Null is ignored.
//
// # Safety
//
// `state` is null or a handle that was not freed before.
void qrace_tuner_device_state_free(struct QraceTunerDeviceState *state);

// Writes to `*node` the name of the node that ran. It is valid until the run is freed.
//
// # Safety
//
// `run` is a live run, and `node` can be written to.
QraceTunerStatus qrace_tuner_run_get_node(const struct QraceTunerRun *run, const char **node);

// Writes to `*count` how many elements the node ran for.
//
// # Safety
//
// `run` is a live run, and `count` can be written to.
QraceTunerStatus qrace_tuner_run_get_count(const struct QraceTunerRun *run, size_t *count);

// Writes to `*outcome` the element at `index`, from 0, in the order of their names, and what the node found
// of it.
//
// # Safety
//
// `run` is a live run, and `outcome` can be written to.
QraceTunerStatus qrace_tuner_run_get(const struct QraceTunerRun *run,
                                     size_t index,
                                     struct QraceTunerOutcome *outcome);

// What the node found of the element at `index`, from 0. That of an element that is not calibrated is
// `QRACE_TUNER_INVALID_INPUT`. The fits are the caller's, to free with `qrace_tuner_fits_free`, and may outlive the run.
//
// # Safety
//
// `run` is a live run, and `fits` can be written to.
QraceTunerStatus qrace_tuner_run_get_fits(const struct QraceTunerRun *run,
                                          size_t index,
                                          struct QraceTunerFits **fits);

// What the node measured. The dataset is the caller's, to free with `qrace_tuner_dataset_free`, and may outlive the
// run.
//
// # Safety
//
// `run` is a live run, and `dataset` can be written to.
QraceTunerStatus qrace_tuner_run_get_dataset(const struct QraceTunerRun *run,
                                             struct QraceTunerDataset **dataset);

// Frees a run. Null is ignored.
//
// # Safety
//
// `run` is null or a run of this library that was not freed before.
void qrace_tuner_run_free(struct QraceTunerRun *run);

// Writes to `*count` how many values the fits hold.
//
// # Safety
//
// `fits` is a live handle of fits, and `count` can be written to.
QraceTunerStatus qrace_tuner_fits_get_count(const struct QraceTunerFits *fits, size_t *count);

// Writes to `*fit` the value at `index`, from 0, in the order of their names.
//
// # Safety
//
// `fits` is a live handle of fits, and `fit` can be written to.
QraceTunerStatus qrace_tuner_fits_get(const struct QraceTunerFits *fits,
                                      size_t index,
                                      struct QraceTunerFit *fit);

// Frees fits. Null is ignored.
//
// # Safety
//
// `fits` is null or fits of this library that were not freed before.
void qrace_tuner_fits_free(struct QraceTunerFits *fits);

// Reads the dataset recorded in the folder at `path`, as a session with an output writes it. It is the
// caller's, to free with `qrace_tuner_dataset_free`.
//
// # Safety
//
// `path` is a zero-terminated string, and `dataset` can be written to.
QraceTunerStatus qrace_tuner_dataset_read(const char *path,
                                          struct QraceTunerDataset **dataset);

// Writes to `*attributes` what the dataset was run with, a JSON object. It is the dataset's: do not free it.
//
// # Safety
//
// `dataset` is a live dataset, and `attributes` can be written to.
QraceTunerStatus qrace_tuner_dataset_get_attributes(const struct QraceTunerDataset *dataset,
                                                    const char **attributes);

// Writes to `*count` how many axes the dataset has.
//
// # Safety
//
// `dataset` is a live dataset, and `count` can be written to.
QraceTunerStatus qrace_tuner_dataset_get_axis_count(const struct QraceTunerDataset *dataset,
                                                    size_t *count);

// Writes to `*axis` the axis at `index`, from 0, in the order of their names.
//
// # Safety
//
// `dataset` is a live dataset, and `axis` can be written to.
QraceTunerStatus qrace_tuner_dataset_get_axis(const struct QraceTunerDataset *dataset,
                                              size_t index,
                                              struct QraceTunerAxis *axis);

// Writes to `*count` how many variables the dataset has.
//
// # Safety
//
// `dataset` is a live dataset, and `count` can be written to.
QraceTunerStatus qrace_tuner_dataset_get_variable_count(const struct QraceTunerDataset *dataset,
                                                        size_t *count);

// Writes to `*variable` the variable at `index`, from 0, in the order of their names.
//
// # Safety
//
// `dataset` is a live dataset, and `variable` can be written to.
QraceTunerStatus qrace_tuner_dataset_get_variable(const struct QraceTunerDataset *dataset,
                                                  size_t index,
                                                  struct QraceTunerVariable *variable);

// Frees a dataset. Null is ignored.
//
// # Safety
//
// `dataset` is null or a dataset of this library that was not freed before.
void qrace_tuner_dataset_free(struct QraceTunerDataset *dataset);

// Analyses a dataset for one element, with no instrument, and gives what it found: fits the caller frees
// with `qrace_tuner_fits_free`.
//
// # Safety
//
// `node` and `element` are zero-terminated strings, `dataset` a live dataset, and `fits` can be written to.
QraceTunerStatus qrace_tuner_analyse(const char *node,
                                     const struct QraceTunerDataset *dataset,
                                     const char *element,
                                     struct QraceTunerFits **fits);

// Opens a session, connecting to each cluster, and to the SPI rack with couplers. The configuration is copied.
// The session is the caller's, to close with `qrace_tuner_close`.
//
// # Safety
//
// `config` is a live configuration, and `session` can be written to.
QraceTunerStatus qrace_tuner_open(const struct QraceTunerSessionConfig *config,
                                  struct QraceTunerSession **session);

// Closes a session and frees it. Null is ignored. A tune of it is stopped, as by `qrace_tuner_stop`, and its
// connections last until the node in hand has run and the tune is freed.
//
// # Safety
//
// `session` is null, or a session `qrace_tuner_open` gave that is not yet closed and is not in use.
void qrace_tuner_close(struct QraceTunerSession *session);

// Runs one node for every qubit, or every coupler, calibrated or not, and gives its run: each element's
// fits or failure, and its dataset. The run is the caller's, to free with `qrace_tuner_run_free`.
//
// # Safety
//
// `session` is an open session; `node` is a zero-terminated string; `run` can be written to.
QraceTunerStatus qrace_tuner_run_node(const struct QraceTunerSession *session,
                                      const char *node,
                                      struct QraceTunerRun **run);

// The device state: each element's values, and its status per node, which a later session may start from.
// It is the caller's, to free with `qrace_tuner_device_state_free`.
//
// # Safety
//
// `session` is an open session; `state` can be written to.
QraceTunerStatus qrace_tuner_get_device_state(const struct QraceTunerSession *session,
                                              struct QraceTunerDeviceState **state);

// The device file of the device as calibrated: OpenPulse that a program includes as `device.inc` to
// run the calibrated gates through qrace-control. The text is the caller's, to free with
// `qrace_tuner_free_string`.
//
// # Safety
//
// `session` is an open session; `openpulse` can be written to.
QraceTunerStatus qrace_tuner_get_device_file(const struct QraceTunerSession *session,
                                             char **openpulse);

// Asks the session's tune to stop before its next node, and a coupler node, of a tune or of
// `qrace_tuner_run_node`, before its next current: the call that runs it then returns `QRACE_TUNER_STOPPED`, and the
// couplers' currents are put back. It may be called from any thread. While neither runs, it does nothing. Null is
// ignored.
//
// # Safety
//
// `session` is null or an open session.
void qrace_tuner_stop(const struct QraceTunerSession *session);

// Starts running `target` and the nodes it depends on, for each element not yet calibrated for them. Go through it
// with `qrace_tuner_tune_advance`: a node runs only as it is called again after the node's start. Until the tune is at
// its end or is freed, the session refuses other calls but `qrace_tuner_stop`. The tune is the
// caller's, to free with `qrace_tuner_tune_free`.
//
// # Safety
//
// `session` is an open session; `target` is a zero-terminated string; `tune` can be written to.
QraceTunerStatus qrace_tuner_start_tune(const struct QraceTunerSession *session,
                                        const char *target,
                                        struct QraceTunerTune **tune);

// Starts running these nodes, in the order given, each for every qubit or coupler, calibrated or not, whatever they
// depend on; one that fails a node is not run for the nodes after it. The tune is as `qrace_tuner_start_tune`'s.
//
// # Safety
//
// `session` is an open session; `nodes` points to `node_count` zero-terminated strings; `tune` can be written to.
QraceTunerStatus qrace_tuner_start_nodes(const struct QraceTunerSession *session,
                                         const char *const *nodes,
                                         size_t node_count,
                                         struct QraceTunerTune **tune);

// Goes on to the next event of a tune, and waits for it: until a node starts, or until it has run. `*has_event` is
// false once every node has run. What ends a tune early, such as `qrace_tuner_stop` or a lost connection, is the
// status of the call that would have given the event after it.
//
// # Safety
//
// `tune` is a live tune that no other thread uses, and `has_event` can be written to.
QraceTunerStatus qrace_tuner_tune_advance(struct QraceTunerTune *tune,
                                          bool *has_event);

// Writes to `*event` the event a tune is at. A tune is at none before `qrace_tuner_tune_advance` gives the first and
// after the last, which is `QRACE_TUNER_INVALID_INPUT`.
//
// # Safety
//
// `tune` is a live tune that no other thread uses, and `event` can be written to.
QraceTunerStatus qrace_tuner_tune_get_event(const struct QraceTunerTune *tune,
                                            struct QraceTunerEvent *event);

// What the node found and measured whose end a tune is at. At the start of one it is `QRACE_TUNER_INVALID_INPUT`. The
// run is the caller's, to free with `qrace_tuner_run_free`, and may outlive the tune.
//
// # Safety
//
// `tune` is a live tune that no other thread uses, and `run` can be written to.
QraceTunerStatus qrace_tuner_tune_get_run(const struct QraceTunerTune *tune,
                                          struct QraceTunerRun **run);

// Ends a tune before its last event: stops it, as `qrace_tuner_stop` does, and waits until the node in hand has run.
// The tune is then at no event, and the session takes other calls. A tune at its end is left as it is.
//
// # Safety
//
// `tune` is a live tune that no other thread uses.
QraceTunerStatus qrace_tuner_tune_end(struct QraceTunerTune *tune);

// Frees a tune. Null is ignored. One that is not at its end is stopped, as `qrace_tuner_stop` does, and is not waited
// for: the node in hand runs on, and the session's next call waits for it. `qrace_tuner_tune_end` waits.
//
// # Safety
//
// `tune` is null, or a tune of this library that was not freed before and is not in use.
void qrace_tuner_tune_free(struct QraceTunerTune *tune);

#if defined(QRACE_TUNER_TWIN)
// Reads a chip of the twin from JSON, YAML or TOML text, and checks it, as qrace-control's `qrace_twin_chip_read`
// does. Free it with `qrace_tuner_twin_chip_free`.
//
// # Safety
//
// `text` is a zero-terminated string, `format` one of `QraceControlFormat`, and `chip` can be written to.
QraceTunerStatus qrace_tuner_twin_chip_read(const char *text,
                                            QraceControlFormat format,
                                            struct QraceTunerTwinChip **chip);
#endif

#if defined(QRACE_TUNER_TWIN)
// Writes a chip to `*json`, every attribute of it set. Free it with `qrace_tuner_free_string`.
//
// # Safety
//
// `chip` is a handle of a chip, and `json` can be written to.
QraceTunerStatus qrace_tuner_twin_chip_to_json(const struct QraceTunerTwinChip *chip, char **json);
#endif

#if defined(QRACE_TUNER_TWIN)
// Frees a chip. Null is ignored.
//
// # Safety
//
// `chip` is null or a handle that was not freed before.
void qrace_tuner_twin_chip_free(struct QraceTunerTwinChip *chip);
#endif

#if defined(QRACE_TUNER_TWIN)
// Reads a wiring from JSON, YAML or TOML text, as `qrace_tuner_twin_chip_read` reads a chip. Its values are
// checked as far as they can be without the chip and the cluster, which starting a twin checks. Free it
// with `qrace_tuner_twin_wiring_free`.
//
// # Safety
//
// As for `qrace_tuner_twin_chip_read`.
QraceTunerStatus qrace_tuner_twin_wiring_read(const char *text,
                                              QraceControlFormat format,
                                              struct QraceTunerTwinWiring **wiring);
#endif

#if defined(QRACE_TUNER_TWIN)
// Writes a wiring to `*json`. Free it with `qrace_tuner_free_string`.
//
// # Safety
//
// `wiring` is a handle of a wiring, and `json` can be written to.
QraceTunerStatus qrace_tuner_twin_wiring_to_json(const struct QraceTunerTwinWiring *wiring,
                                                 char **json);
#endif

#if defined(QRACE_TUNER_TWIN)
// Frees a wiring. Null is ignored.
//
// # Safety
//
// `wiring` is null or a handle that was not freed before.
void qrace_tuner_twin_wiring_free(struct QraceTunerTwinWiring *wiring);
#endif

#if defined(QRACE_TUNER_TWIN)
// Starts the digital twin of a chip, its wiring and its instruments, on free local ports. The chip and the
// wiring are copied: they may be freed once it returns. `options` is null for the defaults. A chip and a
// wiring that do not fit each other, or a module that does not fit the wiring, are
// `QRACE_TUNER_INVALID_INPUT`. The twin is the caller's, to stop with `qrace_tuner_twin_stop`.
//
// # Safety
//
// `chip` and `wiring` are handles of their types. `options` is null or points to options whose strings are
// null or zero-terminated, whose `seed` is null or points to a number, whose `modules` points to
// `module_count` modules, and whose module types are each one of `QraceTunerModuleType`. `twin` can be
// written to.
QraceTunerStatus qrace_tuner_twin_start(const struct QraceTunerTwinChip *chip,
                                        const struct QraceTunerTwinWiring *wiring,
                                        const struct QraceTunerTwinOptions *options,
                                        struct QraceTunerTwin **twin);
#endif

#if defined(QRACE_TUNER_TWIN)
// Writes to `*address` the cluster's address, `HOST:PORT`, a cluster's of a session's configuration. It is
// the twin's, valid until it stops: do not free it.
//
// # Safety
//
// `twin` is a running twin, and `address` can be written to.
QraceTunerStatus qrace_tuner_twin_get_cluster_address(const struct QraceTunerTwin *twin,
                                                      const char **address);
#endif

#if defined(QRACE_TUNER_TWIN)
// Writes to `*count` how many SPI racks the twin has.
//
// # Safety
//
// `twin` is a running twin, and `count` can be written to.
QraceTunerStatus qrace_tuner_twin_get_rack_count(const struct QraceTunerTwin *twin, size_t *count);
#endif

#if defined(QRACE_TUNER_TWIN)
// Writes to `*rack` the SPI rack at `index`, from 0, in the order of their names: its port is a session's
// `spi_port`. Its strings are the twin's, valid until it stops.
//
// # Safety
//
// `twin` is a running twin, and `rack` can be written to.
QraceTunerStatus qrace_tuner_twin_get_rack(const struct QraceTunerTwin *twin,
                                           size_t index,
                                           struct QraceTunerRack *rack);
#endif

#if defined(QRACE_TUNER_TWIN)
// Stops a twin: its instruments stop listening, and it is freed. Null is ignored.
//
// # Safety
//
// `twin` is null, or a running twin that is not used again.
void qrace_tuner_twin_stop(struct QraceTunerTwin *twin);
#endif

#ifdef __cplusplus
}  // extern "C"
#endif  // __cplusplus

#endif  /* QRACE_TUNER_H */
