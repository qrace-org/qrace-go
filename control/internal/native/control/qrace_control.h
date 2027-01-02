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

#ifndef QRACE_CONTROL_H
#define QRACE_CONTROL_H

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

// The most modules an SPI rack holds: they are at the addresses 1 to 15.
#define QRACE_CONTROL_SPI_MAX_MODULES 15

// What a call came to. Anything but `QRACE_CONTROL_OK` is a failure.
enum QraceControlStatus
#if defined(__cplusplus) || __STDC_VERSION__ >= 202311L
  : int32_t
#endif // defined(__cplusplus) || __STDC_VERSION__ >= 202311L
 {
  QRACE_CONTROL_OK = 0,
  // The instrument could not be reached, or the connection broke.
  QRACE_CONTROL_CONNECTION_ERROR = 1,
  // The instrument did not answer in time.
  QRACE_CONTROL_TIMEOUT = 2,
  // The instrument answered with something its protocol does not allow.
  QRACE_CONTROL_PROTOCOL_ERROR = 3,
  // The instrument reported an error of its own.
  QRACE_CONTROL_INSTRUMENT_ERROR = 4,
  // The instrument, or something asked of it, is not supported.
  QRACE_CONTROL_UNSUPPORTED = 5,
  // The caller passed a value that cannot be used.
  QRACE_CONTROL_INVALID_INPUT = 6,
  // A fault in qrace-control itself.
  QRACE_CONTROL_INTERNAL_ERROR = 7,
  // The caller stopped what was being done before it was done.
  QRACE_CONTROL_STOPPED = 8,
};
#ifndef __cplusplus
#if __STDC_VERSION__ >= 202311L
typedef enum QraceControlStatus QraceControlStatus;
#else
typedef int32_t QraceControlStatus;
#endif // __STDC_VERSION__ >= 202311L
#endif // __cplusplus

// How bad a sequencer's flags are.
typedef enum QraceControlSequencerStatuses {
  QRACE_CONTROL_SEQUENCER_STATUS_OKAY = 0,
  QRACE_CONTROL_SEQUENCER_STATUS_WARNING = 1,
  QRACE_CONTROL_SEQUENCER_STATUS_ERROR = 2,
} QraceControlSequencerStatuses;

// Where a sequencer is in a run.
typedef enum QraceControlSequencerStates {
  QRACE_CONTROL_SEQUENCER_STATE_IDLE = 0,
  QRACE_CONTROL_SEQUENCER_STATE_ARMED = 1,
  QRACE_CONTROL_SEQUENCER_STATE_RUNNING = 2,
  // The program has ended; the real-time part is still finishing.
  QRACE_CONTROL_SEQUENCER_STATE_Q1_STOPPED = 3,
  QRACE_CONTROL_SEQUENCER_STATE_STOPPED = 4,
} QraceControlSequencerStates;

// A gate that is no more than its qubits, for `qrace_control_operation_gate`.
typedef enum QraceControlGate {
  // On one qubit, as each up to `QRACE_CONTROL_GATE_T_DAGGER`.
  QRACE_CONTROL_GATE_X = 1,
  QRACE_CONTROL_GATE_Y = 2,
  QRACE_CONTROL_GATE_X90 = 3,
  QRACE_CONTROL_GATE_Y90 = 4,
  QRACE_CONTROL_GATE_Z = 5,
  QRACE_CONTROL_GATE_Z90 = 6,
  QRACE_CONTROL_GATE_S = 7,
  QRACE_CONTROL_GATE_S_DAGGER = 8,
  QRACE_CONTROL_GATE_T = 9,
  QRACE_CONTROL_GATE_T_DAGGER = 10,
  // On one qubit or more, as `QRACE_CONTROL_GATE_RESET`.
  QRACE_CONTROL_GATE_H = 11,
  // Waits for the qubits to relax.
  QRACE_CONTROL_GATE_RESET = 12,
  // On a control and a target qubit, in that order, as `QRACE_CONTROL_GATE_CNOT`.
  QRACE_CONTROL_GATE_CZ = 13,
  QRACE_CONTROL_GATE_CNOT = 14,
} QraceControlGate;

// How an acquisition was made.
typedef enum QraceControlAcquisitionProtocol {
  QRACE_CONTROL_SSB_INTEGRATION_COMPLEX = 0,
  QRACE_CONTROL_NUMERICAL_SEPARATED_WEIGHTED_INTEGRATION = 1,
  QRACE_CONTROL_THRESHOLDED_IQ_INTEGRATION = 2,
  QRACE_CONTROL_TRACE = 3,
  QRACE_CONTROL_TRIGGER_COUNT = 4,
  QRACE_CONTROL_THRESHOLDED_TRIGGER_COUNT = 5,
  QRACE_CONTROL_TIMETAG = 6,
  QRACE_CONTROL_TIMETAG_TRACE = 7,
} QraceControlAcquisitionProtocol;

// What repeating the schedule did to an acquisition.
typedef enum QraceControlBinMode {
  QRACE_CONTROL_BIN_MODE_AVERAGE = 0,
  QRACE_CONTROL_BIN_MODE_APPEND = 1,
  QRACE_CONTROL_BIN_MODE_DISTRIBUTION = 2,
} QraceControlBinMode;

// Which arrays of a `QraceControlAcquisitionResult` hold its values.
typedef enum QraceControlValuesKind {
  // Points in the IQ plane: `values` is I and `imaginary` is Q.
  QRACE_CONTROL_VALUES_IQ = 0,
  // 0 or 1 per value, or the fraction that were 1: `values`.
  QRACE_CONTROL_VALUES_THRESHOLDED = 1,
  // Counts of triggers: `values`.
  QRACE_CONTROL_VALUES_COUNTS = 2,
  // How many repetitions had each count of triggers: `counts` and `occurrences`.
  QRACE_CONTROL_VALUES_DISTRIBUTION = 3,
  // Times of time tags, in nanoseconds: `values`.
  QRACE_CONTROL_VALUES_TIMES = 4,
  // The times of the triggers of each window, in nanoseconds, one after the other in
  // `values`: window `k` ends before `trace_ends[k]`.
  QRACE_CONTROL_VALUES_TIME_TRACES = 5,
} QraceControlValuesKind;

// The type an `output` is declared with, or the type of its elements.
typedef enum QraceControlOutputType {
  QRACE_CONTROL_OUTPUT_BOOL = 0,
  QRACE_CONTROL_OUTPUT_INT = 1,
  QRACE_CONTROL_OUTPUT_UINT = 2,
  QRACE_CONTROL_OUTPUT_FLOAT = 3,
  // In radians.
  QRACE_CONTROL_OUTPUT_ANGLE = 4,
  QRACE_CONTROL_OUTPUT_BIT = 5,
} QraceControlOutputType;

// A setting of a module that is one number. The index says which output, input or oscillator.
typedef enum QraceControlModuleParameter {
  // Decibels, a whole even number. RF modules only.
  QRACE_CONTROL_OUTPUT_ATTENUATION = 1,
  // Decibels, a whole even number. RF readout modules only.
  QRACE_CONTROL_INPUT_ATTENUATION = 2,
  // Decibels, a whole number. Baseband readout modules only.
  QRACE_CONTROL_INPUT_GAIN = 3,
  // Volts, on a baseband module's output.
  QRACE_CONTROL_DAC_OFFSET = 4,
  // Millivolts, on one path of an RF module's output: index 0 and 1 are output 0.
  QRACE_CONTROL_OUTPUT_AMPLIFIER_OFFSET = 5,
  // Volts, on a readout module's input.
  QRACE_CONTROL_INPUT_OFFSET = 6,
  // Hertz, a whole number. RF modules only. A control module has oscillator 0 for output 0
  // and 1 for output 1; a readout module has only oscillator 1.
  QRACE_CONTROL_LO_FREQUENCY = 7,
  // 1 if the local oscillator is on, else 0. RF modules only.
  QRACE_CONTROL_LO_ENABLED = 8,
} QraceControlModuleParameter;

// The type of a module of an SPI rack.
typedef enum QraceControlSpiModuleType {
  // Four current sources.
  QRACE_CONTROL_SPI_S4G = 0,
  // Sixteen voltage sources.
  QRACE_CONTROL_SPI_D5A = 1,
} QraceControlSpiModuleType;

// The range of a DAC. Its 18 bits are spread over the span, so a narrower span has finer
// steps.
typedef enum QraceControlSpan {
  // 0 to 50 mA, on an S4g.
  QRACE_CONTROL_SPAN_MAX_UNI = 0,
  // -50 to 50 mA, on an S4g.
  QRACE_CONTROL_SPAN_MAX_BI = 1,
  // -25 to 25 mA, on an S4g.
  QRACE_CONTROL_SPAN_MIN_BI = 2,
  // 0 to 4 V, on a D5a.
  QRACE_CONTROL_SPAN_4V_UNI = 3,
  // -4 to 4 V, on a D5a.
  QRACE_CONTROL_SPAN_4V_BI = 4,
  // 0 to 8 V, on a D5a.
  QRACE_CONTROL_SPAN_8V_UNI = 5,
  // -8 to 8 V, on a D5a.
  QRACE_CONTROL_SPAN_8V_BI = 6,
  // -2 to 2 V, on a D5a.
  QRACE_CONTROL_SPAN_2V_BI = 7,
} QraceControlSpan;

// A point of an operation that another is placed against. 0 is the default.
typedef enum QraceControlReferencePoint {
  QRACE_CONTROL_REFERENCE_POINT_START = 1,
  QRACE_CONTROL_REFERENCE_POINT_CENTER = 2,
  QRACE_CONTROL_REFERENCE_POINT_END = 3,
} QraceControlReferencePoint;

// How a loop is run. 0 is the default, which writes it out unless it is told otherwise.
typedef enum QraceControlLoopStrategy {
  // The instrument runs the loop: its program has the body once.
  QRACE_CONTROL_LOOP_STRATEGY_REALTIME = 1,
  // The body is written out in the timed schedule, pass after pass.
  QRACE_CONTROL_LOOP_STRATEGY_UNROLLED = 2,
} QraceControlLoopStrategy;

// Which of the measurements a conditional operation is on came to 1 for it to be done. 0 is
// `QRACE_CONTROL_TRIGGER_OPERATOR_OR`.
typedef enum QraceControlTriggerOperator {
  QRACE_CONTROL_TRIGGER_OPERATOR_OR = 1,
  QRACE_CONTROL_TRIGGER_OPERATOR_NOR = 2,
  QRACE_CONTROL_TRIGGER_OPERATOR_AND = 3,
  QRACE_CONTROL_TRIGGER_OPERATOR_NAND = 4,
  QRACE_CONTROL_TRIGGER_OPERATOR_XOR = 5,
  QRACE_CONTROL_TRIGGER_OPERATOR_XNOR = 6,
} QraceControlTriggerOperator;

// The counts of triggers a thresholded count is 1 for. 0 is
// `QRACE_CONTROL_TRIGGER_CONDITION_GREATER_THAN_EQUAL_TO`.
typedef enum QraceControlTriggerCondition {
  QRACE_CONTROL_TRIGGER_CONDITION_LESS_THAN = 1,
  QRACE_CONTROL_TRIGGER_CONDITION_GREATER_THAN_EQUAL_TO = 2,
} QraceControlTriggerCondition;

// The trigger of a window whose time a time tag is. 0 is `QRACE_CONTROL_TIME_SOURCE_FIRST`.
typedef enum QraceControlTimeSource {
  QRACE_CONTROL_TIME_SOURCE_FIRST = 1,
  QRACE_CONTROL_TIME_SOURCE_SECOND = 2,
  QRACE_CONTROL_TIME_SOURCE_LAST = 3,
} QraceControlTimeSource;

// What the time of a time tag is counted from. 0 is `QRACE_CONTROL_TIME_REF_START`.
typedef enum QraceControlTimeRef {
  QRACE_CONTROL_TIME_REF_START = 1,
  QRACE_CONTROL_TIME_REF_END = 2,
  QRACE_CONTROL_TIME_REF_FIRST = 3,
  QRACE_CONTROL_TIME_REF_TIMESTAMP = 4,
  // The first trigger on `time_ref_port`.
  QRACE_CONTROL_TIME_REF_PORT = 5,
} QraceControlTimeRef;

// How a numerical pulse's samples become samples on the instrument's time grid. 0 is
// `QRACE_CONTROL_INTERPOLATION_LINEAR`.
typedef enum QraceControlInterpolation {
  QRACE_CONTROL_INTERPOLATION_LINEAR = 1,
  QRACE_CONTROL_INTERPOLATION_NEAREST = 2,
  QRACE_CONTROL_INTERPOLATION_ZERO = 3,
  QRACE_CONTROL_INTERPOLATION_SLINEAR = 4,
  QRACE_CONTROL_INTERPOLATION_QUADRATIC = 5,
  QRACE_CONTROL_INTERPOLATION_CUBIC = 6,
} QraceControlInterpolation;

// What a device override is.
typedef enum QraceControlOverrideKind {
  // `number`.
  QRACE_CONTROL_OVERRIDE_NUMBER = 1,
  // `text`.
  QRACE_CONTROL_OVERRIDE_TEXT = 2,
  // `flag`.
  QRACE_CONTROL_OVERRIDE_FLAG = 3,
} QraceControlOverrideKind;

// What a sequencer acquired, by name, from `qrace_control_qblox_get_acquisitions`.
typedef struct QraceControlAcquisitions QraceControlAcquisitions;

// A channel map a cluster answered with, from `qrace_control_qblox_get_channel_map`.
typedef struct QraceControlChannels QraceControlChannels;

// What one cluster runs.
typedef struct QraceControlClusterInstructions QraceControlClusterInstructions;

// The instructions of each cluster, by name, and the settings of the instruments outside them.
typedef struct QraceControlCompiledInstructions QraceControlCompiledInstructions;

// What an OpenQASM 3 program is given when it is converted: the values of its inputs, the files
// it includes, how long `1dt` is and the device whose gates are timed.
typedef struct QraceControlConversionOptions QraceControlConversionOptions;

// A qblox-scheduler device configuration, checked.
typedef struct QraceControlDeviceConfig QraceControlDeviceConfig;

// A qblox-scheduler hardware configuration, checked.
typedef struct QraceControlHardwareConfig QraceControlHardwareConfig;

// The numbers `qrace_control_qblox_join_bits` made.
typedef struct QraceControlNumbers QraceControlNumbers;

// An operation of a schedule, checked.
typedef struct QraceControlOperation QraceControlOperation;

// The outputs of a program, by name, from `qrace_control_compute_outputs`.
typedef struct QraceControlOutputs QraceControlOutputs;

// An open connection to a Qblox cluster. Use it from one thread at a time.
typedef struct QraceControlQbloxCluster QraceControlQbloxCluster;

// What stops the ramps of an SPI rack, and tells whether one is under way. It may be used
// from any thread, also while another uses the rack, and after the rack is closed.
typedef struct QraceControlRampControl QraceControlRampControl;

// What a run measured, by acquisition label, from `qrace_control_qblox_get_results`.
typedef struct QraceControlResults QraceControlResults;

// What stops the run of a cluster. It may be used from any thread, also while another uses the
// cluster, and after the cluster is closed.
typedef struct QraceControlRunControl QraceControlRunControl;

// A schedule of gates and pulse-level operations, checked.
typedef struct QraceControlSchedule QraceControlSchedule;

// A schedule being built: operations are added to it one by one.
typedef struct QraceControlScheduleBuilder QraceControlScheduleBuilder;

// What one sequencer runs, checked.
typedef struct QraceControlSequence QraceControlSequence;

// What a sequencer answered, from `qrace_control_qblox_get_sequencer_status`.
typedef struct QraceControlSequencerReport QraceControlSequencerReport;

// An open connection to an SPI rack. It is used by one thread at a time.
typedef struct QraceControlSpiRack QraceControlSpiRack;

// A schedule whose operations each have a time, checked.
typedef struct QraceControlTimedSchedule QraceControlTimedSchedule;

// A sequencer's status. Its pointers are into a `QraceControlSequencerReport`, and valid until that is
// freed; a list of no flags is null, with a count of 0.
typedef struct QraceControlSequencerStatus {
  enum QraceControlSequencerStatuses status;
  enum QraceControlSequencerStates state;
  // Zero on firmware that reports none.
  int32_t exit_code;
  const char *const *info_flags;
  size_t info_flag_count;
  const char *const *warn_flags;
  size_t warn_flag_count;
  const char *const *err_flags;
  size_t err_flag_count;
  // Zero-terminated, and empty if there is nothing in it.
  const char *log;
} QraceControlSequencerStatus;

// The raw input of one path: samples between -1 and 1, averaged over `avg_cnt` traces.
typedef struct QraceControlScopePath {
  const double *data;
  size_t length;
  bool is_out_of_range;
  uint32_t avg_cnt;
} QraceControlScopePath;

// One named acquisition of a sequencer, in the layout qblox-instruments returns. Its pointers are
// into a `QraceControlAcquisitions`, and valid until that is freed; an empty array is null, with a length
// of 0. A bin nothing was acquired into is NaN, with an `avg_cnt` of 0.
typedef struct QraceControlAcquisition {
  // Zero-terminated.
  const char *name;
  uint32_t index;
  struct QraceControlScopePath scope_path0;
  struct QraceControlScopePath scope_path1;
  // The integrated input of each path, one value per bin.
  const double *integration_path0;
  size_t integration_path0_length;
  const double *integration_path1;
  size_t integration_path1_length;
  const double *threshold;
  size_t threshold_length;
  const uint32_t *avg_cnt;
  size_t avg_cnt_length;
} QraceControlAcquisition;

// The outputs, or the inputs, a sequencer's paths are connected to: those of path 0 (I) and
// those of path 1 (Q). A list of none may be null, with a length of 0.
typedef struct QraceControlChannelMap {
  const uint32_t *path0;
  size_t path0_length;
  const uint32_t *path1;
  size_t path1_length;
} QraceControlChannelMap;

// Where an operation goes: `rel_time` seconds from the point `ref_pt` of the operation
// labelled `ref_op` to its own point `ref_pt_new`. All zero and null, it starts when the one
// before it ends, or at the start of the schedule for the first.
typedef struct QraceControlPlacement {
  // The name others refer to it by, or null.
  const char *label;
  double rel_time;
  // The label of the operation it is placed against, or null for the one before it.
  const char *ref_op;
  // A `QraceControlReferencePoint`, or 0 for the end.
  uint32_t ref_pt;
  // A `QraceControlReferencePoint`, or 0 for the start.
  uint32_t ref_pt_new;
} QraceControlPlacement;

// One more place an operation may go: as `QraceControlPlacement`, from the operation labelled
// `ref_schedulable`, or from the start of the schedule if it is null. The operation starts at
// the latest of its places.
typedef struct QraceControlTimingConstraint {
  double rel_time;
  const char *ref_schedulable;
  uint32_t ref_pt;
  uint32_t ref_pt_new;
} QraceControlTimingConstraint;

// A value that replaces the device configuration's for one gate, by qblox-scheduler's name,
// such as `amp180`. `kind`, a `QraceControlOverrideKind`, says which of the values it is.
typedef struct QraceControlDeviceOverride {
  // Zero-terminated.
  const char *name;
  uint32_t kind;
  double number;
  // Zero-terminated, or null if `kind` is not `QRACE_CONTROL_OVERRIDE_TEXT`.
  const char *text;
  bool flag;
} QraceControlDeviceOverride;

// A complex number.
typedef struct QraceControlComplex {
  double re;
  double im;
} QraceControlComplex;

// What one acquisition label measured. Its pointers are into a `QraceControlResults`, and valid until
// that is freed; those of arrays a kind of values does not use are null, with a length of 0. A
// value nothing was acquired for is NaN.
typedef struct QraceControlAcquisitionResult {
  // The acquisition label, zero-terminated.
  const char *label;
  enum QraceControlAcquisitionProtocol protocol;
  enum QraceControlBinMode bin_mode;
  // How many repetitions the values hold: 1 if they were averaged into one.
  uint32_t repetitions;
  enum QraceControlValuesKind kind;
  // The values, or the I of points in the IQ plane.
  const double *values;
  // The Q of points in the IQ plane, as many as `values`.
  const double *imaginary;
  size_t length;
  // Of a distribution: each count of triggers, and how many repetitions had it.
  const uint32_t *counts;
  const uint32_t *occurrences;
  size_t distribution_length;
  // Of time traces: where each window's times end in `values`.
  const size_t *trace_ends;
  size_t trace_count;
} QraceControlAcquisitionResult;

// What one `output` is in each repetition. Its pointers are into a `QraceControlOutputs`, and valid
// until that is freed.
typedef struct QraceControlOutput {
  // The name of the variable, zero-terminated.
  const char *name;
  enum QraceControlOutputType output_type;
  // The width in bits an int or a uint is declared with; 0 if none.
  uint32_t width;
  // None for one value; the size of a register of bits, or the dimensions of an array.
  const size_t *shape;
  size_t dimension_count;
  // How many values there are: the repetitions times the elements of the shape.
  size_t length;
  // The values repetition by repetition, elements in the order of their indexes, the last
  // changing first. One of these is set, by the type: `bools` for bool and bit, `integers`
  // for int and uint, `floats` for float and angle. The others are null.
  const bool *bools;
  const int64_t *integers;
  const double *floats;
} QraceControlOutput;

// A cluster's answer to `*IDN?`. Its strings are the cluster handle's, valid until it is closed.
typedef struct QraceControlIdentity {
  const char *manufacturer;
  const char *model;
  // Null if the cluster did not report it.
  const char *serial;
  // Null if the cluster did not report it.
  const char *firmware_version;
  // The version of the SCPI command set the firmware speaks.
  uint32_t scpi_major;
  uint32_t scpi_minor;
} QraceControlIdentity;

// A module in one of a cluster's slots.
typedef struct QraceControlModule {
  uint32_t slot;
  // As the cluster names it, e.g. `cluster_qcm`; the cluster handle's, valid until it is closed.
  const char *model;
  bool is_rf;
} QraceControlModule;

// A waveform or a weight of a sequence, by name.
typedef struct QraceControlWaveform {
  // Zero-terminated.
  const char *name;
  // The samples, each between -1 and 1; null if `length` is 0.
  const double *data;
  size_t length;
  // The number the program refers to it by, or null for the cluster to pick one.
  const uint32_t *index;
} QraceControlWaveform;

// Room for what a program acquires, by name.
typedef struct QraceControlAcquisitionSpec {
  // Zero-terminated.
  const char *name;
  uint32_t num_bins;
  // The number the program refers to it by, or null for the cluster to pick one.
  const uint32_t *index;
} QraceControlAcquisitionSpec;

// A module that was added to an SPI rack, at its address.
typedef struct QraceControlSpiModule {
  uint8_t address;
  enum QraceControlSpiModuleType module_type;
} QraceControlSpiModule;

// The modules that were added to an SPI rack: the first `count` of `modules`, in the order of
// their addresses.
typedef struct QraceControlSpiModules {
  size_t count;
  struct QraceControlSpiModule modules[QRACE_CONTROL_SPI_MAX_MODULES];
} QraceControlSpiModules;

#ifdef __cplusplus
extern "C" {
#endif // __cplusplus

// Writes to `*status` the status a report holds. Its pointers are valid until the report is
// freed.
//
// # Safety
//
// `report` must be a handle of a sequencer's report, and `status` must point to memory a
// `QraceControlSequencerStatus` can be written to.
QraceControlStatus qrace_control_sequencer_report_get(const struct QraceControlSequencerReport *report,
                                                      struct QraceControlSequencerStatus *status);

// Frees a sequencer's report. Passing null does nothing.
//
// # Safety
//
// `report` must be null or a handle that was not freed before.
void qrace_control_sequencer_report_free(struct QraceControlSequencerReport *report);

// Writes to `*count` how many acquisitions there are.
//
// # Safety
//
// `acquisitions` must be a handle from `qrace_control_qblox_get_acquisitions`, and `count` must point to
// memory a `size_t` can be written to.
QraceControlStatus qrace_control_acquisitions_get_count(const struct QraceControlAcquisitions *acquisitions,
                                                        size_t *count);

// Writes to `*acquisition` the acquisition at `index`, from 0, in the order of the names as
// strings. Its pointers are valid until the acquisitions are freed.
//
// # Safety
//
// `acquisitions` must be a handle from `qrace_control_qblox_get_acquisitions`, and `acquisition` must point
// to memory a `QraceControlAcquisition` can be written to.
QraceControlStatus qrace_control_acquisitions_get(const struct QraceControlAcquisitions *acquisitions,
                                                  size_t index,
                                                  struct QraceControlAcquisition *acquisition);

// Frees acquisitions. Passing null does nothing.
//
// # Safety
//
// `acquisitions` must be null or a handle that was not freed before.
void qrace_control_acquisitions_free(struct QraceControlAcquisitions *acquisitions);

// Writes to `*map` the channel map a handle holds. Its pointers are valid until the handle is
// freed.
//
// # Safety
//
// `channels` must be a handle of a channel map, and `map` must point to memory a
// `QraceControlChannelMap` can be written to.
QraceControlStatus qrace_control_channels_get(const struct QraceControlChannels *channels,
                                              struct QraceControlChannelMap *map);

// Frees a channel map. Passing null does nothing.
//
// # Safety
//
// `channels` must be null or a handle that was not freed before.
void qrace_control_channels_free(struct QraceControlChannels *channels);

// Starts a schedule called `name`, which may be null for none, run `repetitions` times.
//
// On success `*builder` is a handle to free with `qrace_control_schedule_builder_free`; on failure it is
// null.
//
// # Safety
//
// `name` must be null or a zero-terminated string, and `builder` point to memory a pointer can be
// written to.
QraceControlStatus qrace_control_schedule_builder_new(const char *name,
                                                      uint32_t repetitions,
                                                      struct QraceControlScheduleBuilder **builder);

// Gives a clock the frequency the schedule runs it at, in hertz, in place of the device
// configuration's.
//
// # Safety
//
// `builder` must be a handle of a builder that nothing else is using, and `clock` a
// zero-terminated string.
QraceControlStatus qrace_control_schedule_builder_set_clock(struct QraceControlScheduleBuilder *builder,
                                                            const char *clock,
                                                            double frequency);

// Gives the schedule a length, in seconds: its operations end within it, and what follows it
// waits for all of it.
//
// # Safety
//
// `builder` must be a handle of a builder that nothing else is using.
QraceControlStatus qrace_control_schedule_builder_set_duration(struct QraceControlScheduleBuilder *builder,
                                                               double duration);

// Adds an operation where `placement` says, or, if it is null, where the one before it ends.
// `constraints` are more places it may go. The operation is copied. The placement is checked
// here: a label another operation has is `QRACE_CONTROL_INVALID_INPUT`. That each label it is placed
// against is one an operation has is checked when the schedule is built.
//
// # Safety
//
// `builder` must be a handle of a builder that nothing else is using, `operation` a handle of an
// operation, `placement` null or point to a placement, and `constraints` null or point to
// `constraint_count` constraints, whose strings are null or zero-terminated.
QraceControlStatus qrace_control_schedule_builder_add(struct QraceControlScheduleBuilder *builder,
                                                      const struct QraceControlOperation *operation,
                                                      const struct QraceControlPlacement *placement,
                                                      const struct QraceControlTimingConstraint *constraints,
                                                      size_t constraint_count);

// Writes to `*schedule` the schedule of the operations added so far, checked. The builder is
// left as it is, to add to and build again.
//
// On success `*schedule` is a handle to free with `qrace_control_schedule_free`; on failure it is null.
//
// # Safety
//
// `builder` must be a handle of a builder, and `schedule` point to memory a pointer can be
// written to.
QraceControlStatus qrace_control_schedule_builder_build(const struct QraceControlScheduleBuilder *builder,
                                                        struct QraceControlSchedule **schedule);

// Frees a builder. Passing null does nothing.
//
// # Safety
//
// `builder` must be null or a handle that was not freed before.
void qrace_control_schedule_builder_free(struct QraceControlScheduleBuilder *builder);

// Reads a hardware configuration from JSON or YAML text.
//
// On success `*config` is a handle to free with `qrace_control_hardware_config_free`; on failure it is
// null. A configuration with an attribute it should not have, one of the wrong type or one out of
// its range is `QRACE_CONTROL_INVALID_INPUT`.
//
// # Safety
//
// `text` must be a zero-terminated string, `format` one of `QraceControlFormat`, and `config` must point
// to memory a pointer can be written to.
QraceControlStatus qrace_control_hardware_config_read(const char *text,
                                                      QraceControlFormat format,
                                                      struct QraceControlHardwareConfig **config);

// Writes a hardware configuration to `*json`. Free it with `qrace_control_free_string`.
//
// # Safety
//
// `config` must be a handle from `qrace_control_hardware_config_read`, and `json` must point to memory a
// pointer can be written to.
QraceControlStatus qrace_control_hardware_config_to_json(const struct QraceControlHardwareConfig *config,
                                                         char **json);

// Frees a hardware configuration. Passing null does nothing.
//
// # Safety
//
// `config` must be null or a handle that was not freed before.
void qrace_control_hardware_config_free(struct QraceControlHardwareConfig *config);

// Reads a device configuration from JSON or YAML text, as `qrace_control_hardware_config_read` reads a
// hardware configuration. Free it with `qrace_control_device_config_free`.
//
// # Safety
//
// As for `qrace_control_hardware_config_read`.
QraceControlStatus qrace_control_device_config_read(const char *text,
                                                    QraceControlFormat format,
                                                    struct QraceControlDeviceConfig **config);

// Writes a device configuration to `*json`. Free it with `qrace_control_free_string`.
//
// # Safety
//
// `config` must be a handle from `qrace_control_device_config_read`, and `json` must point to memory a
// pointer can be written to.
QraceControlStatus qrace_control_device_config_to_json(const struct QraceControlDeviceConfig *config,
                                                       char **json);

// Frees a device configuration. Passing null does nothing.
//
// # Safety
//
// `config` must be null or a handle that was not freed before.
void qrace_control_device_config_free(struct QraceControlDeviceConfig *config);

// Reads a schedule of gates and pulse-level operations from JSON: `name`, `repetitions`,
// `clocks` and `operations`. Free it with `qrace_control_schedule_free`.
//
// # Safety
//
// As for `qrace_control_hardware_config_read`.
QraceControlStatus qrace_control_schedule_read(const char *text,
                                               QraceControlFormat format,
                                               struct QraceControlSchedule **schedule);

// Writes a schedule to `*json`. Free it with `qrace_control_free_string`.
//
// # Safety
//
// `schedule` must be a handle of a schedule, and `json` must point to memory a pointer can be
// written to.
QraceControlStatus qrace_control_schedule_to_json(const struct QraceControlSchedule *schedule,
                                                  char **json);

// Makes a copy of a schedule that is run `repetitions` times, at least once. On success
// `*repeated` is a handle to free with `qrace_control_schedule_free`; on failure it is null.
//
// # Safety
//
// `schedule` must be a handle of a schedule, and `repeated` must point to memory a pointer can
// be written to.
QraceControlStatus qrace_control_schedule_with_repetitions(const struct QraceControlSchedule *schedule,
                                                           uint32_t repetitions,
                                                           struct QraceControlSchedule **repeated);

// Frees a schedule. Passing null does nothing.
//
// # Safety
//
// `schedule` must be null or a handle that was not freed before.
void qrace_control_schedule_free(struct QraceControlSchedule *schedule);

// Reads a timed schedule from JSON. Free it with `qrace_control_timed_schedule_free`.
//
// # Safety
//
// As for `qrace_control_hardware_config_read`.
QraceControlStatus qrace_control_timed_schedule_read(const char *text,
                                                     QraceControlFormat format,
                                                     struct QraceControlTimedSchedule **schedule);

// Writes a timed schedule to `*json`. Free it with `qrace_control_free_string`.
//
// # Safety
//
// `schedule` must be a handle of a timed schedule, and `json` must point to memory a pointer can
// be written to.
QraceControlStatus qrace_control_timed_schedule_to_json(const struct QraceControlTimedSchedule *schedule,
                                                        char **json);

// Frees a timed schedule. Passing null does nothing.
//
// # Safety
//
// `schedule` must be null or a handle that was not freed before.
void qrace_control_timed_schedule_free(struct QraceControlTimedSchedule *schedule);

// Writes compiled instructions to `*json`: an object from cluster name to that cluster's
// instructions, and beside them, under `generic`, what to set the local oscillators outside the
// clusters to, if any. Free it with `qrace_control_free_string`.
//
// # Safety
//
// `compiled` must be a handle of compiled instructions, and `json` must point to memory a pointer
// can be written to.
QraceControlStatus qrace_control_compiled_instructions_to_json(const struct QraceControlCompiledInstructions *compiled,
                                                               char **json);

// Writes to `*instructions` a handle of the instructions of the cluster `name`, which
// `qrace_control_qblox_prepare` takes. Free it with `qrace_control_cluster_instructions_free`. Fails with
// `QRACE_CONTROL_INVALID_INPUT`, and writes null, if no such cluster was compiled for.
//
// # Safety
//
// `compiled` must be a handle of compiled instructions, `name` a zero-terminated string, and
// `instructions` must point to memory a pointer can be written to.
QraceControlStatus qrace_control_compiled_instructions_get_cluster(const struct QraceControlCompiledInstructions *compiled,
                                                                   const char *name,
                                                                   struct QraceControlClusterInstructions **instructions);

// Writes to `*count` how many clusters were compiled for.
//
// # Safety
//
// `compiled` must be a handle of compiled instructions, and `count` must point to memory a
// `size_t` can be written to.
QraceControlStatus qrace_control_compiled_instructions_get_name_count(const struct QraceControlCompiledInstructions *compiled,
                                                                      size_t *count);

// Writes to `*name` the name of the cluster at `index`, from 0, which
// `qrace_control_compiled_instructions_get_cluster` takes. The string is valid until the instructions are
// freed.
//
// # Safety
//
// `compiled` must be a handle of compiled instructions, and `name` must point to memory a pointer
// can be written to.
QraceControlStatus qrace_control_compiled_instructions_get_name(const struct QraceControlCompiledInstructions *compiled,
                                                                size_t index,
                                                                const char **name);

// Writes to `*count` how many settings there are of the local oscillators outside the clusters.
//
// # Safety
//
// As for `qrace_control_compiled_instructions_get_name_count`.
QraceControlStatus qrace_control_compiled_instructions_get_generic_count(const struct QraceControlCompiledInstructions *compiled,
                                                                         size_t *count);

// Writes the setting at `index`, from 0, of the local oscillators outside the clusters: to
// `*name` what is set, `lo0.frequency`, in hertz, or `lo0.power`, and to `*value` what to set it
// to. The string is valid until the instructions are freed.
//
// # Safety
//
// `compiled` must be a handle of compiled instructions, and `name` and `value` must point to
// memory a pointer and a double can be written to.
QraceControlStatus qrace_control_compiled_instructions_get_generic(const struct QraceControlCompiledInstructions *compiled,
                                                                   size_t index,
                                                                   const char **name,
                                                                   double *value);

// Frees compiled instructions. Passing null does nothing.
//
// # Safety
//
// `compiled` must be null or a handle that was not freed before.
void qrace_control_compiled_instructions_free(struct QraceControlCompiledInstructions *compiled);

// Reads one cluster's instructions from JSON, as `qrace_control_cluster_instructions_to_json` writes them.
// An attribute they do not have, or one of the wrong type, is `QRACE_CONTROL_INVALID_INPUT`. Free them with
// `qrace_control_cluster_instructions_free`.
//
// # Safety
//
// As for `qrace_control_hardware_config_read`.
QraceControlStatus qrace_control_cluster_instructions_read(const char *text,
                                                           QraceControlFormat format,
                                                           struct QraceControlClusterInstructions **instructions);

// Reads what a sequencer runs from JSON, in the layout of qblox-instruments' sequence files:
// `program`, and `waveforms`, `weights` and `acquisitions` by name, each of which may be left
// out; one that is `null` counts as left out. It is checked as `qrace_control_sequence_new` checks it. An attribute a sequence lacks, a name that
// is given twice and a list where an object belongs are refused. Free it with
// `qrace_control_sequence_free`.
//
// # Safety
//
// As for `qrace_control_hardware_config_read`.
QraceControlStatus qrace_control_sequence_read(const char *text,
                                               QraceControlFormat format,
                                               struct QraceControlSequence **sequence);

// Writes one cluster's instructions to `*json`. Free it with `qrace_control_free_string`.
//
// # Safety
//
// `instructions` must be a handle of a cluster's instructions, and `json` must point to memory a
// pointer can be written to.
QraceControlStatus qrace_control_cluster_instructions_to_json(const struct QraceControlClusterInstructions *instructions,
                                                              char **json);

// Frees a cluster's instructions. Passing null does nothing.
//
// # Safety
//
// `instructions` must be null or a handle that was not freed before.
void qrace_control_cluster_instructions_free(struct QraceControlClusterInstructions *instructions);

// The message of the last failure on the calling thread, or an empty string.
//
// The library owns the string: do not free it. It is valid until the calling thread next
// calls a function of this library. Never null.
const char *qrace_control_last_error_message(void);

// What the last failure on the calling thread refuses a program for, in parts, as a JSON
// object with its `kind` and fields, or null if it has none.
//
// The library owns the string, as that of `qrace_control_last_error_message`.
const char *qrace_control_last_error_detail(void);

// The line of the program text that the last failure on the calling thread is in, from 1.
//
// 0 if the failure is not at a place in a program: only parsing and converting one give a
// place.
uint32_t qrace_control_last_error_line(void);

// The column of the program text that the last failure on the calling thread is at, from 1
// and in characters, or 0 as `qrace_control_last_error_line` is.
uint32_t qrace_control_last_error_column(void);

// Frees an operation. Passing null does nothing.
//
// # Safety
//
// `operation` must be null or a handle that was not freed before.
void qrace_control_operation_free(struct QraceControlOperation *operation);

// Makes an integration of the input against weights: real ones for each path, spread evenly
// over `duration`, or a square window if they are null. A null `duration` is a nanosecond per
// weight. Its repetitions are averaged unless `average_segment_repetitions` points to false.
//
// # Safety
//
// `port`, `clock` and `acq_label` must be zero-terminated strings; `duration` and
// `average_segment_repetitions` null or point to a value; `weights_a` and `weights_b` null or
// point to `weights_count` doubles each; `operation` as for `qrace_control_operation_square_pulse`.
QraceControlStatus qrace_control_operation_iq_integration(const char *port,
                                                          const char *clock,
                                                          const double *duration,
                                                          const char *acq_label,
                                                          const double *weights_a,
                                                          const double *weights_b,
                                                          size_t weights_count,
                                                          const bool *average_segment_repetitions,
                                                          struct QraceControlOperation **operation);

// Makes an integration of the input whose result, rotated by `acq_rotation` degrees, is
// compared with `acq_threshold`. `feedback_trigger_label` is the name the result is sent under
// to a conditional operation, or null.
//
// # Safety
//
// As for `qrace_control_operation_iq_integration`, and `feedback_trigger_label` must be null or a
// zero-terminated string.
QraceControlStatus qrace_control_operation_thresholded_iq_integration(const char *port,
                                                                      const char *clock,
                                                                      double duration,
                                                                      const char *acq_label,
                                                                      double acq_rotation,
                                                                      double acq_threshold,
                                                                      const bool *average_segment_repetitions,
                                                                      const char *feedback_trigger_label,
                                                                      struct QraceControlOperation **operation);

// Makes a recording of the raw input.
//
// # Safety
//
// As for `qrace_control_operation_iq_integration`.
QraceControlStatus qrace_control_operation_trace(double duration,
                                                 const char *port,
                                                 const char *clock,
                                                 const char *acq_label,
                                                 struct QraceControlOperation **operation);

// Makes a count of the triggers on an input. The window opens `fine_start_delay` seconds after
// the operation starts and closes `fine_end_delay` seconds after it ends, finer than a
// nanosecond.
//
// # Safety
//
// As for `qrace_control_operation_iq_integration`.
QraceControlStatus qrace_control_operation_trigger_count(const char *port,
                                                         const char *clock,
                                                         double duration,
                                                         const char *acq_label,
                                                         const bool *average_segment_repetitions,
                                                         double fine_start_delay,
                                                         double fine_end_delay,
                                                         struct QraceControlOperation **operation);

// Makes a count of the triggers on an input that keeps how many repetitions had each count.
//
// # Safety
//
// As for `qrace_control_operation_iq_integration`.
QraceControlStatus qrace_control_operation_trigger_count_distribution(const char *port,
                                                                      const char *clock,
                                                                      double duration,
                                                                      const char *acq_label,
                                                                      double fine_start_delay,
                                                                      double fine_end_delay,
                                                                      struct QraceControlOperation **operation);

// Makes a count of the triggers on an input compared with `threshold`: 1 for the counts
// `feedback_trigger_condition`, a `QraceControlTriggerCondition`, names.
//
// # Safety
//
// As for `qrace_control_operation_thresholded_iq_integration`.
QraceControlStatus qrace_control_operation_thresholded_trigger_count(const char *port,
                                                                     const char *clock,
                                                                     double duration,
                                                                     uint32_t threshold,
                                                                     uint32_t feedback_trigger_condition,
                                                                     const char *acq_label,
                                                                     const bool *average_segment_repetitions,
                                                                     const char *feedback_trigger_label,
                                                                     struct QraceControlOperation **operation);

// Makes a record of the time of one trigger on an input: the one `time_source`, a
// `QraceControlTimeSource`, names, counted from what `time_ref`, a `QraceControlTimeRef`, names. A null clock is
// `digital`, as for each operation on a digital port. `time_ref_port` is the port whose first
// trigger the time is counted from with `QRACE_CONTROL_TIME_REF_PORT`, and null otherwise.
//
// # Safety
//
// As for `qrace_control_operation_thresholded_iq_integration`; `time_ref_port` null or a zero-terminated
// string.
QraceControlStatus qrace_control_operation_timetag(double duration,
                                                   const char *port,
                                                   const char *clock,
                                                   const char *acq_label,
                                                   const bool *average_segment_repetitions,
                                                   uint32_t time_source,
                                                   uint32_t time_ref,
                                                   const char *time_ref_port,
                                                   double fine_start_delay,
                                                   double fine_end_delay,
                                                   struct QraceControlOperation **operation);

// Makes a record of the times of all the triggers on an input, as `qrace_control_operation_timetag`
// counts them.
//
// # Safety
//
// As for `qrace_control_operation_timetag`.
QraceControlStatus qrace_control_operation_timetag_trace(double duration,
                                                         const char *port,
                                                         const char *clock,
                                                         const char *acq_label,
                                                         uint32_t time_ref,
                                                         const char *time_ref_port,
                                                         double fine_start_delay,
                                                         double fine_end_delay,
                                                         struct QraceControlOperation **operation);

// Makes the mark of the instant that time tags with `QRACE_CONTROL_TIME_REF_TIMESTAMP` are counted from.
//
// # Safety
//
// As for `qrace_control_operation_square_pulse`.
QraceControlStatus qrace_control_operation_timestamp(const char *port,
                                                     const char *clock,
                                                     struct QraceControlOperation **operation);

// Makes a shift of the phase of a clock.
//
// # Safety
//
// `clock` must be a zero-terminated string, and `operation` point to memory a pointer can be
// written to.
QraceControlStatus qrace_control_operation_shift_clock_phase(double phase_shift,
                                                             const char *clock,
                                                             struct QraceControlOperation **operation);

// Makes a setting of the phase of a clock, whatever it was shifted by before.
//
// # Safety
//
// As for `qrace_control_operation_shift_clock_phase`.
QraceControlStatus qrace_control_operation_set_clock_phase(double phase,
                                                           const char *clock,
                                                           struct QraceControlOperation **operation);

// Makes a wait of `duration` seconds and of each of the `count` stretches times its factor,
// which compiling for a device solves.
//
// # Safety
//
// `names` and `factors` must be null or point to `count` of them, the names zero-terminated
// strings, and `operation` point to memory a pointer can be written to.
QraceControlStatus qrace_control_operation_stretch_delay(double duration,
                                                         const char *const *names,
                                                         const double *factors,
                                                         size_t count,
                                                         struct QraceControlOperation **operation);

// Makes a point where lines meet, which the lines with a stretch end at.
//
// # Safety
//
// `operation` must point to memory a pointer can be written to.
QraceControlStatus qrace_control_operation_synchronize(struct QraceControlOperation **operation);

// Makes a reading of the phase a clock has by then, under a name.
//
// # Safety
//
// `clock` and `reading` must be zero-terminated strings, and `operation` point to memory a
// pointer can be written to.
QraceControlStatus qrace_control_operation_read_clock_phase(const char *clock,
                                                            const char *reading,
                                                            struct QraceControlOperation **operation);

// Makes a shift of the phase of a clock by `phase_shift` degrees and by each of the `count`
// readings times its factor.
//
// # Safety
//
// `clock` must be a zero-terminated string, `names` and `factors` null or point to `count` of
// them, the names zero-terminated strings, and `operation` point to memory a pointer can be
// written to.
QraceControlStatus qrace_control_operation_shift_clock_phase_by_readings(double phase_shift,
                                                                         const char *clock,
                                                                         const char *const *names,
                                                                         const double *factors,
                                                                         size_t count,
                                                                         struct QraceControlOperation **operation);

// Makes a setting of the phase of a clock to `phase` degrees and each of the `count`
// readings times its factor.
//
// # Safety
//
// As for `qrace_control_operation_shift_clock_phase_by_readings`.
QraceControlStatus qrace_control_operation_set_clock_phase_by_readings(double phase,
                                                                       const char *clock,
                                                                       const char *const *names,
                                                                       const double *factors,
                                                                       size_t count,
                                                                       struct QraceControlOperation **operation);

// Makes a reset of the phase of a clock to 0.
//
// # Safety
//
// As for `qrace_control_operation_shift_clock_phase`.
QraceControlStatus qrace_control_operation_reset_clock_phase(const char *clock,
                                                             struct QraceControlOperation **operation);

// Makes a setting of the frequency of a clock; a null `frequency` returns it to its own.
//
// # Safety
//
// As for `qrace_control_operation_shift_clock_phase`, and `frequency` must be null or point to a double.
QraceControlStatus qrace_control_operation_set_clock_frequency(const char *clock,
                                                               const double *frequency,
                                                               struct QraceControlOperation **operation);

// Makes a schedule an operation of another, done as one. It is copied.
//
// # Safety
//
// `schedule` must be a handle of a schedule, and `operation` point to memory a pointer can be
// written to.
QraceControlStatus qrace_control_operation_schedule(const struct QraceControlSchedule *schedule,
                                                    struct QraceControlOperation **operation);

// Makes a pulse of which a parameter steps each pass of the loop it is in: what `operation`
// is given in the first pass, and `step` more in each pass after it. The parameter is the
// amplitude of a pulse, the frequency of a `SetClockFrequency` in Hz, the shift of a
// `ShiftClockPhase` in degrees, or the duration of an `IdlePulse` in seconds. `operation` is
// copied.
//
// # Safety
//
// `operation` must be a handle of an operation, and `stepped` point to memory a pointer can be
// written to.
QraceControlStatus qrace_control_operation_stepped(const struct QraceControlOperation *operation,
                                                   double step,
                                                   struct QraceControlOperation **stepped);

// Makes an operation that does `body` `repetitions` times, one after the other, as `strategy`,
// a `QraceControlLoopStrategy`, says. The body is copied.
//
// # Safety
//
// `body` must be a handle of an operation, and `operation` point to memory a pointer can be
// written to.
QraceControlStatus qrace_control_operation_loop(const struct QraceControlOperation *body,
                                                uint32_t repetitions,
                                                uint32_t strategy,
                                                struct QraceControlOperation **operation);

// Makes an operation that does `body` only if the measurements with the `labels`, one at least,
// came to 1 as `operator`, a `QraceControlTriggerOperator`, says: with one label, if its last
// measurement came to 1. The body is copied.
//
// # Safety
//
// `body` must be a handle of an operation, `labels` point to `label_count` zero-terminated
// strings, and `operation` point to memory a pointer can be written to.
QraceControlStatus qrace_control_operation_conditional(const struct QraceControlOperation *body,
                                                       const char *const *labels,
                                                       size_t label_count,
                                                       uint32_t operator_,
                                                       struct QraceControlOperation **operation);

// Makes a gate that is no more than its qubits: `qubits` are one for
// a gate on one qubit, the control and the target for `QRACE_CONTROL_GATE_CZ` and `QRACE_CONTROL_GATE_CNOT`, and
// one or more for `QRACE_CONTROL_GATE_H` and `QRACE_CONTROL_GATE_RESET`. `overrides` replace values of the device
// configuration for this gate.
//
// On success `*operation` is a handle to free with `qrace_control_operation_free`; on failure it is null.
// Each function that makes an operation does so, and fails with `QRACE_CONTROL_INVALID_INPUT` for a value
// the operation cannot have.
//
// # Safety
//
// `gate` must be one of `QraceControlGate`. `qubits` must point to `qubit_count` zero-terminated strings,
// `overrides` be null or point to `override_count` overrides, and `operation` point to memory a
// pointer can be written to.
QraceControlStatus qrace_control_operation_gate(enum QraceControlGate gate,
                                                const char *const *qubits,
                                                size_t qubit_count,
                                                const struct QraceControlDeviceOverride *overrides,
                                                size_t override_count,
                                                struct QraceControlOperation **operation);

// Makes a rotation by `theta` about the axis in the equator at the angle `phi` from x.
//
// # Safety
//
// `qubit` must be a zero-terminated string; `overrides` and `operation` as for
// `qrace_control_operation_gate`.
QraceControlStatus qrace_control_operation_rxy(double theta,
                                               double phi,
                                               const char *qubit,
                                               const struct QraceControlDeviceOverride *overrides,
                                               size_t override_count,
                                               struct QraceControlOperation **operation);

// Makes a rotation by `theta` about z.
//
// # Safety
//
// As for `qrace_control_operation_rxy`.
QraceControlStatus qrace_control_operation_rz(double theta,
                                              const char *qubit,
                                              const struct QraceControlDeviceOverride *overrides,
                                              size_t override_count,
                                              struct QraceControlOperation **operation);

// Makes a measurement of qubits. The result is returned under `acq_label`, the device's if it is
// null, by the protocol `acq_protocol`, such as `ThresholdedAcquisition`, `SSBIntegrationComplex`
// if it is null. Its repetitions are averaged unless `average_segment_repetitions` points to
// false. `feedback_trigger_label` is the name its result is sent under to a conditional
// operation, or null.
//
// # Safety
//
// `qubits` as for `qrace_control_operation_gate`; each string null or zero-terminated;
// `average_segment_repetitions` null or pointing to a bool; `overrides` and `operation` as for
// `qrace_control_operation_gate`.
QraceControlStatus qrace_control_operation_measure(const char *const *qubits,
                                                   size_t qubit_count,
                                                   const char *acq_label,
                                                   const char *acq_protocol,
                                                   const bool *average_segment_repetitions,
                                                   const char *feedback_trigger_label,
                                                   const struct QraceControlDeviceOverride *overrides,
                                                   size_t override_count,
                                                   struct QraceControlOperation **operation);

// Makes a measurement of a qubit that, if it is found in 1, turns it to 0 with an `X`.
// `acq_label` and `average_segment_repetitions` are as for `qrace_control_operation_measure`.
//
// # Safety
//
// `qubit` must be a zero-terminated string; the rest as for `qrace_control_operation_measure`.
QraceControlStatus qrace_control_operation_conditional_reset(const char *qubit,
                                                             const char *acq_label,
                                                             const bool *average_segment_repetitions,
                                                             struct QraceControlOperation **operation);

// Makes nothing, for `duration` seconds.
//
// # Safety
//
// `operation` must point to memory a pointer can be written to.
QraceControlStatus qrace_control_operation_idle_pulse(double duration,
                                                      struct QraceControlOperation **operation);

// Makes a pulse of a constant amplitude. A null `clock` is `cl0.baseband`, as for each pulse
// that has a default clock.
//
// # Safety
//
// `port` must be a zero-terminated string, `clock` null or one, and `operation` point to memory
// a pointer can be written to. Each function that makes a pulse-level operation takes its strings
// so.
QraceControlStatus qrace_control_operation_square_pulse(struct QraceControlComplex amplitude,
                                                        double duration,
                                                        const char *port,
                                                        const char *clock,
                                                        double phase,
                                                        struct QraceControlOperation **operation);

// Makes a Gaussian with its derivative on the other quadrature. `sigma` is an eighth of the
// duration if it is null. The clock is not optional.
//
// # Safety
//
// As for `qrace_control_operation_square_pulse`, and `sigma` must be null or point to a double.
QraceControlStatus qrace_control_operation_drag_pulse(double amplitude,
                                                      double beta,
                                                      double duration,
                                                      const char *port,
                                                      const char *clock,
                                                      const double *sigma,
                                                      double phase,
                                                      struct QraceControlOperation **operation);

// Makes a Gaussian. `sigma` is an eighth of the duration if it is null.
//
// # Safety
//
// As for `qrace_control_operation_drag_pulse`.
QraceControlStatus qrace_control_operation_gauss_pulse(double amplitude,
                                                       double duration,
                                                       const char *port,
                                                       const char *clock,
                                                       const double *sigma,
                                                       double phase,
                                                       struct QraceControlOperation **operation);

// Makes a line from zero to the amplitude.
//
// # Safety
//
// As for `qrace_control_operation_square_pulse`.
QraceControlStatus qrace_control_operation_ramp_pulse(double amplitude,
                                                      double duration,
                                                      const char *port,
                                                      const char *clock,
                                                      double phase,
                                                      struct QraceControlOperation **operation);

// Makes a square with Hann-shaped edges.
//
// # Safety
//
// As for `qrace_control_operation_square_pulse`.
QraceControlStatus qrace_control_operation_soft_square_pulse(double amplitude,
                                                             double duration,
                                                             const char *port,
                                                             const char *clock,
                                                             double phase,
                                                             struct QraceControlOperation **operation);

// Makes a pulse of `count` samples, each at its time in `t_samples` from the start of the
// pulse, interpolated onto the instrument's time grid as `interpolation`, a
// `QraceControlInterpolation`, says. `amplitude` scales them; null is 1.
//
// # Safety
//
// `samples` and `t_samples` must point to `count` values each; `amplitude` be null or point to
// a complex number; the rest as for `qrace_control_operation_square_pulse`.
QraceControlStatus qrace_control_operation_numerical_pulse(const struct QraceControlComplex *samples,
                                                           const double *t_samples,
                                                           size_t count,
                                                           const char *port,
                                                           const char *clock,
                                                           const struct QraceControlComplex *amplitude,
                                                           uint32_t interpolation,
                                                           double phase,
                                                           struct QraceControlOperation **operation);

// Makes a constant output level, which holds until it is set again.
//
// # Safety
//
// As for `qrace_control_operation_square_pulse`.
QraceControlStatus qrace_control_operation_voltage_offset(double offset_path_i,
                                                          double offset_path_q,
                                                          const char *port,
                                                          const char *clock,
                                                          struct QraceControlOperation **operation);

// Makes a digital output high for a while.
//
// # Safety
//
// As for `qrace_control_operation_square_pulse`.
QraceControlStatus qrace_control_operation_marker_pulse(double duration,
                                                        const char *port,
                                                        const char *clock,
                                                        double fine_start_delay,
                                                        double fine_end_delay,
                                                        struct QraceControlOperation **operation);

// Works out the `output` variables of an OpenQASM 3 program from what a run of it measured.
//
// `results` are `count` acquisition labels and what they measured, as `qrace_control_results_get` writes
// them, of all the clusters that ran the program; `repetitions` is what it was compiled for,
// and `options` is null or those it was compiled with. On success `*outputs` is a handle to
// free with `qrace_control_outputs_free`; on failure it is null.
//
// # Safety
//
// `qasm` must be a zero-terminated string, `options` null or a handle of conversion options,
// `results` as for `qrace_control_qblox_join_bits`, and `outputs` must point to memory a pointer can be
// written to.
QraceControlStatus qrace_control_compute_outputs(const char *qasm,
                                                 const struct QraceControlConversionOptions *options,
                                                 const struct QraceControlAcquisitionResult *results,
                                                 size_t count,
                                                 uint32_t repetitions,
                                                 struct QraceControlOutputs **outputs);

// Writes to `*count` how many outputs there are.
//
// # Safety
//
// `outputs` must be a handle from `qrace_control_compute_outputs`, and `count` must point to memory a
// `size_t` can be written to.
QraceControlStatus qrace_control_outputs_get_count(const struct QraceControlOutputs *outputs,
                                                   size_t *count);

// Writes to `*output` the output at `index`, from 0; they are in the order of their names as
// strings. Its pointers are valid until the outputs are freed.
//
// # Safety
//
// `outputs` must be a handle from `qrace_control_compute_outputs`, and `output` must point to memory a
// `QraceControlOutput` can be written to.
QraceControlStatus qrace_control_outputs_get(const struct QraceControlOutputs *outputs,
                                             size_t index,
                                             struct QraceControlOutput *output);

// Frees outputs. Passing null does nothing.
//
// # Safety
//
// `outputs` must be null or a handle that was not freed before.
void qrace_control_outputs_free(struct QraceControlOutputs *outputs);

// Parses an OpenQASM 3 program.
//
// `*json` becomes the syntax tree, in the shape of the Python package `openqasm3`: each node
// an object with its type under `node`. Free it with `qrace_control_free_string`.
//
// # Safety
//
// `qasm` must be a zero-terminated string. `json` must point to memory a pointer can be
// written to.
QraceControlStatus qrace_control_qasm_parse(const char *qasm, char **json);

// Reads what a program, and the files it includes, declare, without converting it.
//
// `options` is null, or gives the files the program includes. `*json` becomes an object of
// `qubit_registers` and `bit_registers` (each `name`, `size`, `is_global`),
// `highest_hardware_qubit` (a number or null), `calibrations` (`name`, `qubits`,
// `argument_count`, `has_result`), `externs` (`name`, `argument_count`) and `frames` (names).
// Free it with
// `qrace_control_free_string`.
//
// # Safety
//
// `qasm` must be a zero-terminated string, `options` null or a handle of conversion options, and
// `json` must point to memory a pointer can be written to.
QraceControlStatus qrace_control_qasm_inspect(const char *qasm,
                                              const struct QraceControlConversionOptions *options,
                                              char **json);

// Converts an OpenQASM 3 program to a schedule of gates that is run once, which
// `qrace_control_compile_to_device` takes.
//
// `options` is null, or the values of the program's inputs and the files it includes. On success
// `*schedule` is a handle to free with `qrace_control_schedule_free`; on failure it is null.
//
// # Safety
//
// `qasm` must be a zero-terminated string, `options` null or a handle of conversion options, and
// `schedule` must point to memory a pointer can be written to.
QraceControlStatus qrace_control_convert_to_schedule(const char *qasm,
                                                     const struct QraceControlConversionOptions *options,
                                                     struct QraceControlSchedule **schedule);

// Compiles an OpenQASM 3 program to instructions, to be run `repetitions` times.
//
// `options` is null, or as for `qrace_control_convert_to_schedule`. On success `*compiled` is a handle to
// free with `qrace_control_compiled_instructions_free`; on failure it is null.
//
// # Safety
//
// `qasm` must be a zero-terminated string, `device` and `hardware` handles of their types,
// `options` null or a handle of conversion options, and `compiled` must point to memory a pointer
// can be written to.
QraceControlStatus qrace_control_compile(const char *qasm,
                                         const struct QraceControlDeviceConfig *device,
                                         const struct QraceControlHardwareConfig *hardware,
                                         uint32_t repetitions,
                                         const struct QraceControlConversionOptions *options,
                                         struct QraceControlCompiledInstructions **compiled);

// Makes conversion options with nothing in them, to be given what a program takes with the
// functions below. On success `*options` is a handle to free with `qrace_control_conversion_options_free`;
// on failure it is null.
//
// # Safety
//
// `options` must point to memory a pointer can be written to.
QraceControlStatus qrace_control_conversion_options_new(struct QraceControlConversionOptions **options);

// Gives an `input` of the program that is a `bool`, or an array of them.
//
// With no dimensions, `dimension_count` 0, the input is the one value of `values`. Else it is an
// array of those dimensions, each at least 1, whose values are given one after the other, the
// last dimension varying fastest, and `count` of them is the product of the dimensions. A name
// that was given before is `QRACE_CONTROL_INVALID_INPUT`.
//
// # Safety
//
// `options` must be a handle of conversion options nothing else is using, `name` a
// zero-terminated string, `values` an array of `count` values and `dimensions` one of
// `dimension_count`.
QraceControlStatus qrace_control_conversion_options_add_bools(struct QraceControlConversionOptions *options,
                                                              const char *name,
                                                              const bool *values,
                                                              size_t count,
                                                              const size_t *dimensions,
                                                              size_t dimension_count);

// Gives an `input` of the program that is a whole number, or an array of them, as
// `qrace_control_conversion_options_add_bools` does a `bool`.
//
// # Safety
//
// As for `qrace_control_conversion_options_add_bools`.
QraceControlStatus qrace_control_conversion_options_add_integers(struct QraceControlConversionOptions *options,
                                                                 const char *name,
                                                                 const int64_t *values,
                                                                 size_t count,
                                                                 const size_t *dimensions,
                                                                 size_t dimension_count);

// Gives an `input` of the program that is a number, a duration in seconds among them, or an
// array of them, as `qrace_control_conversion_options_add_bools` does a `bool`. A value that is not finite
// is `QRACE_CONTROL_INVALID_INPUT`.
//
// # Safety
//
// As for `qrace_control_conversion_options_add_bools`.
QraceControlStatus qrace_control_conversion_options_add_floats(struct QraceControlConversionOptions *options,
                                                               const char *name,
                                                               const double *values,
                                                               size_t count,
                                                               const size_t *dimensions,
                                                               size_t dimension_count);

// Gives the text of a file the program includes, by the name it is included as. A name that was
// given before is `QRACE_CONTROL_INVALID_INPUT`.
//
// # Safety
//
// `options` must be a handle of conversion options nothing else is using, and `name` and `text`
// zero-terminated strings.
QraceControlStatus qrace_control_conversion_options_add_include(struct QraceControlConversionOptions *options,
                                                                const char *name,
                                                                const char *text);

// Says how long `1dt` is, in seconds. What is not above 0 is refused by what converts with the
// options.
//
// # Safety
//
// `options` must be a handle of conversion options nothing else is using.
QraceControlStatus qrace_control_conversion_options_set_time_step(struct QraceControlConversionOptions *options,
                                                                  double time_step);

// Sets the most operations the schedule may have; a program that needs more is
// `QRACE_CONTROL_STATUS_UNSUPPORTED`.
//
// # Safety
//
// `options` must be a handle of conversion options nothing else is using.
QraceControlStatus qrace_control_conversion_options_set_max_operations(struct QraceControlConversionOptions *options,
                                                                       uint64_t max_operations);

// Gives the device the program is for, which says how long its gates take: a `durationof` or a
// `stretch` of them needs it, to be converted or to have its outputs worked out. `qrace_control_compile`
// uses the device it compiles for, whatever is given here. The options keep a copy.
//
// # Safety
//
// `options` must be a handle of conversion options nothing else is using, and `device` a handle
// of a device configuration.
QraceControlStatus qrace_control_conversion_options_set_device(struct QraceControlConversionOptions *options,
                                                               const struct QraceControlDeviceConfig *device);

// Says how a `for` over a range is converted whose passes differ only in what a loop of the
// instrument can step: `strategy` is a `QraceControlLoopStrategy`. It is such a loop unless the
// strategy is `QRACE_CONTROL_LOOP_STRATEGY_UNROLLED`, which writes every loop out, pass after pass.
//
// # Safety
//
// `options` must be a handle of conversion options nothing else is using.
QraceControlStatus qrace_control_conversion_options_set_loop_strategy(struct QraceControlConversionOptions *options,
                                                                      uint32_t strategy);

// Frees conversion options. Passing null does nothing.
//
// # Safety
//
// `options` must be null or a handle that was not freed before.
void qrace_control_conversion_options_free(struct QraceControlConversionOptions *options);

// Connects to the cluster at `address`: a host, or a `host:port` (the port defaults to 5025).
//
// `timeout_ms` bounds the connection attempt and every later exchange with the cluster.
// On success `*cluster` is a handle to close with `qrace_control_qblox_close`; on failure it is null.
//
// # Safety
//
// `address` must be a zero-terminated string. `cluster` must point to memory a pointer can be
// written to.
QraceControlStatus qrace_control_qblox_connect(const char *address,
                                               uint32_t timeout_ms,
                                               struct QraceControlQbloxCluster **cluster);

// Closes a connection and frees its handle. Passing null does nothing.
//
// # Safety
//
// `cluster` must be null or a handle from `qrace_control_qblox_connect` that was not closed before.
void qrace_control_qblox_close(struct QraceControlQbloxCluster *cluster);

// Writes to `*identity` what the cluster said it is when it was connected to. Its strings are
// valid until the cluster is closed.
//
// # Safety
//
// `cluster` must be an open handle. `identity` must point to memory a `QraceControlIdentity` can be
// written to.
QraceControlStatus qrace_control_qblox_get_identity(const struct QraceControlQbloxCluster *cluster,
                                                    struct QraceControlIdentity *identity);

// Writes to `*count` how many modules were in the cluster when it was connected to.
//
// # Safety
//
// `cluster` must be an open handle. `count` must point to memory a `size_t` can be written to.
QraceControlStatus qrace_control_qblox_get_module_count(const struct QraceControlQbloxCluster *cluster,
                                                        size_t *count);

// Writes to `*module` the module at `index`, from 0, in the order of the slots. Its strings are
// valid until the cluster is closed.
//
// # Safety
//
// `cluster` must be an open handle. `module` must point to memory a `QraceControlModule` can be written
// to.
QraceControlStatus qrace_control_qblox_get_module(const struct QraceControlQbloxCluster *cluster,
                                                  size_t index,
                                                  struct QraceControlModule *module);

// Empties the cluster's error queue. Fails with `QRACE_CONTROL_INSTRUMENT_ERROR` if it held anything.
//
// # Safety
//
// `cluster` must be an open handle.
QraceControlStatus qrace_control_qblox_check_error_queue(struct QraceControlQbloxCluster *cluster);

// Replaces the sequence of a sequencer.
//
// # Safety
//
// `cluster` must be an open handle, and `sequence` a handle from `qrace_control_sequence_new`.
QraceControlStatus qrace_control_qblox_upload_sequence(struct QraceControlQbloxCluster *cluster,
                                                       uint32_t slot,
                                                       uint32_t sequencer,
                                                       const struct QraceControlSequence *sequence);

// Readies a sequencer to start. What it acquired before is kept until `delete_acquisition_data`.
//
// # Safety
//
// `cluster` must be an open handle.
QraceControlStatus qrace_control_qblox_arm_sequencer(struct QraceControlQbloxCluster *cluster,
                                                     uint32_t slot,
                                                     uint32_t sequencer);

// Starts an armed sequencer.
//
// # Safety
//
// `cluster` must be an open handle.
QraceControlStatus qrace_control_qblox_start_sequencer(struct QraceControlQbloxCluster *cluster,
                                                       uint32_t slot,
                                                       uint32_t sequencer);

// Stops a sequencer.
//
// # Safety
//
// `cluster` must be an open handle.
QraceControlStatus qrace_control_qblox_stop_sequencer(struct QraceControlQbloxCluster *cluster,
                                                      uint32_t slot,
                                                      uint32_t sequencer);

// Starts every armed sequencer of every module together.
//
// # Safety
//
// `cluster` must be an open handle.
QraceControlStatus qrace_control_qblox_start_all_sequencers(struct QraceControlQbloxCluster *cluster);

// Stops every sequencer of every module, armed ones included.
//
// # Safety
//
// `cluster` must be an open handle.
QraceControlStatus qrace_control_qblox_stop_all_sequencers(struct QraceControlQbloxCluster *cluster);

// Clears what a sequencer acquired, keeping its acquisitions.
//
// # Safety
//
// `cluster` must be an open handle.
QraceControlStatus qrace_control_qblox_delete_acquisition_data(struct QraceControlQbloxCluster *cluster,
                                                               uint32_t slot,
                                                               uint32_t sequencer);

// Moves the trace the module's scope recorded into the acquisition `name` of a sequencer, where
// `qrace_control_qblox_get_acquisitions` finds it.
//
// # Safety
//
// `cluster` must be an open handle. `name` must be a zero-terminated string.
QraceControlStatus qrace_control_qblox_store_scope_acquisition(struct QraceControlQbloxCluster *cluster,
                                                               uint32_t slot,
                                                               uint32_t sequencer,
                                                               const char *name);

// Writes to `*report` a handle of a sequencer's status, state and flags, which
// `qrace_control_sequencer_report_get` reads. Free it with `qrace_control_sequencer_report_free`; on failure it is
// null.
//
// # Safety
//
// `cluster` must be an open handle. `report` must point to memory a pointer can be written to.
QraceControlStatus qrace_control_qblox_get_sequencer_status(struct QraceControlQbloxCluster *cluster,
                                                            uint32_t slot,
                                                            uint32_t sequencer,
                                                            struct QraceControlSequencerReport **report);

// Waits until a sequencer is no longer running, then writes its status to `*report` as
// `qrace_control_qblox_get_sequencer_status` does. Fails with `QRACE_CONTROL_TIMEOUT` if it is still running after
// `timeout_ms`, and with `QRACE_CONTROL_STOPPED` if `qrace_control_run_control_stop` stopped the run.
//
// # Safety
//
// `cluster` must be an open handle. `report` must point to memory a pointer can be written to.
QraceControlStatus qrace_control_qblox_wait_for_sequencer(struct QraceControlQbloxCluster *cluster,
                                                          uint32_t slot,
                                                          uint32_t sequencer,
                                                          uint32_t timeout_ms,
                                                          struct QraceControlSequencerReport **report);

// Writes to `*acquisitions` a handle of everything a sequencer acquired, by acquisition name,
// which `qrace_control_acquisitions_get_count` and `qrace_control_acquisitions_get` read as arrays. Free it with
// `qrace_control_acquisitions_free`; on failure it is null.
//
// # Safety
//
// `cluster` must be an open handle. `acquisitions` must point to memory a pointer can be written
// to.
QraceControlStatus qrace_control_qblox_get_acquisitions(struct QraceControlQbloxCluster *cluster,
                                                        uint32_t slot,
                                                        uint32_t sequencer,
                                                        struct QraceControlAcquisitions **acquisitions);

// Compiles a timed schedule for the Qblox clusters of a hardware configuration.
//
// On success `*compiled` is a handle to free with `qrace_control_compiled_instructions_free`; on failure it
// is null. `qrace_control_compiled_instructions_get_cluster` gives the instructions of each cluster.
//
// # Safety
//
// `schedule` and `hardware` must be handles of their types, and `compiled` must point to memory a
// pointer can be written to.
QraceControlStatus qrace_control_qblox_compile(const struct QraceControlTimedSchedule *schedule,
                                               const struct QraceControlHardwareConfig *hardware,
                                               struct QraceControlCompiledInstructions **compiled);

// Sets the cluster up to run one cluster's instructions: its settings, and each sequencer's
// program, waveforms, weights and acquisitions.
//
// # Safety
//
// `cluster` must be an open handle, and `instructions` a handle of a cluster's instructions.
QraceControlStatus qrace_control_qblox_prepare(struct QraceControlQbloxCluster *cluster,
                                               const struct QraceControlClusterInstructions *instructions);

// Starts the sequencers of prepared instructions together: `qrace_control_qblox_arm`, then
// `qrace_control_qblox_start_all_sequencers`.
//
// # Safety
//
// `cluster` must be an open handle, and `instructions` a handle of a cluster's instructions.
QraceControlStatus qrace_control_qblox_start(struct QraceControlQbloxCluster *cluster,
                                             const struct QraceControlClusterInstructions *instructions);

// Arms the sequencers of prepared instructions, to be started by
// `qrace_control_qblox_start_all_sequencers`. Anything still running on the cluster is stopped first,
// and what the sequencers acquired before is cleared. Clusters joined by SYNQ play together
// when each is armed before any is started.
//
// # Safety
//
// `cluster` must be an open handle, and `instructions` a handle of a cluster's instructions.
QraceControlStatus qrace_control_qblox_arm(struct QraceControlQbloxCluster *cluster,
                                           const struct QraceControlClusterInstructions *instructions);

// Waits until every sequencer of the instructions has stopped. Fails with `QRACE_CONTROL_TIMEOUT`
// if one is still running after `timeout_ms`, with `QRACE_CONTROL_INSTRUMENT_ERROR` if one stopped on an
// error, and with `QRACE_CONTROL_STOPPED` if `qrace_control_run_control_stop` stopped the run.
//
// # Safety
//
// `cluster` must be an open handle, and `instructions` a handle of a cluster's instructions.
QraceControlStatus qrace_control_qblox_wait_done(struct QraceControlQbloxCluster *cluster,
                                                 const struct QraceControlClusterInstructions *instructions,
                                                 uint32_t timeout_ms);

// Writes to `*control` a handle to what stops the run of the cluster. Free it with
// `qrace_control_run_control_free`; on failure it is null.
//
// Ask for it before the run is waited for: the cluster is used by one thread at a time. The
// control is then used from another thread.
//
// # Safety
//
// `cluster` must be an open handle. `control` must point to memory a pointer can be written to.
QraceControlStatus qrace_control_qblox_get_run_control(struct QraceControlQbloxCluster *cluster,
                                                       struct QraceControlRunControl **control);

// Stops the run that was armed last: the call that waits for it stops every sequencer of the
// cluster and returns `QRACE_CONTROL_STOPPED`, and so does one that waits for it later. The next run is
// not stopped.
//
// # Safety
//
// `control` must be a handle from `qrace_control_qblox_get_run_control` that was not freed.
QraceControlStatus qrace_control_run_control_stop(const struct QraceControlRunControl *control);

// Frees a handle from `qrace_control_qblox_get_run_control`. Passing null does nothing.
//
// # Safety
//
// `control` must be null or a handle from `qrace_control_qblox_get_run_control` that was not freed
// before, and that no other thread is using.
void qrace_control_run_control_free(struct QraceControlRunControl *control);

// Writes to `*results` a handle of what a run of the instructions measured, by acquisition
// label, which `qrace_control_results_get_count` and `qrace_control_results_get` read as arrays. Call it after
// `qrace_control_qblox_wait_done`. Free it with `qrace_control_results_free`; on failure it is null.
//
// # Safety
//
// `cluster` must be an open handle, and `instructions` a handle of a cluster's instructions.
// `results` must point to memory a pointer can be written to.
QraceControlStatus qrace_control_qblox_get_results(struct QraceControlQbloxCluster *cluster,
                                                   const struct QraceControlClusterInstructions *instructions,
                                                   struct QraceControlResults **results);

// Takes the 10 MHz reference from the cluster's own clock, or from its reference input.
//
// # Safety
//
// `cluster` must be an open handle.
QraceControlStatus qrace_control_qblox_set_reference_source(struct QraceControlQbloxCluster *cluster,
                                                            bool is_internal);

// Sets a setting of a module that is one number. `index` says which output, input or oscillator
// of the module.
//
// # Safety
//
// `cluster` must be an open handle. `parameter` must be one of `QraceControlModuleParameter`.
QraceControlStatus qrace_control_qblox_set_module_parameter(struct QraceControlQbloxCluster *cluster,
                                                            uint32_t slot,
                                                            enum QraceControlModuleParameter parameter,
                                                            uint32_t index,
                                                            double value);

// Writes a setting of a module to `*value`. The parameters are those of
// `qrace_control_qblox_set_module_parameter`.
//
// # Safety
//
// `cluster` must be an open handle. `parameter` must be one of `QraceControlModuleParameter`. `value`
// must point to memory a double can be written to.
QraceControlStatus qrace_control_qblox_get_module_parameter(struct QraceControlQbloxCluster *cluster,
                                                            uint32_t slot,
                                                            enum QraceControlModuleParameter parameter,
                                                            uint32_t index,
                                                            double *value);

// Writes the whole configuration of a sequencer to `*json`, as the cluster keeps it. Free it
// with `qrace_control_free_string`.
//
// # Safety
//
// `cluster` must be an open handle. `json` must point to memory a pointer can be written to.
QraceControlStatus qrace_control_qblox_get_sequencer_config(struct QraceControlQbloxCluster *cluster,
                                                            uint32_t slot,
                                                            uint32_t sequencer,
                                                            char **json);

// Sets some values of a sequencer's configuration and leaves the rest as it is.
//
// `changes_json` is an object: each key is a JSON pointer into the configuration, such as
// `/awg/0/nco/freq_hz`, and its value is what to put there. Fails with `QRACE_CONTROL_INVALID_INPUT` if
// the configuration has no such value.
//
// # Safety
//
// `cluster` must be an open handle. `changes_json` must be a zero-terminated string.
QraceControlStatus qrace_control_qblox_update_sequencer_config(struct QraceControlQbloxCluster *cluster,
                                                               uint32_t slot,
                                                               uint32_t sequencer,
                                                               const char *changes_json);

// Writes to `*channels` a handle of the outputs a sequencer's paths are connected to, which
// `qrace_control_channels_get` reads. Free it with `qrace_control_channels_free`; on failure it is null.
//
// # Safety
//
// `cluster` must be an open handle. `channels` must point to memory a pointer can be written to.
QraceControlStatus qrace_control_qblox_get_channel_map(struct QraceControlQbloxCluster *cluster,
                                                       uint32_t slot,
                                                       uint32_t sequencer,
                                                       struct QraceControlChannels **channels);

// Connects a sequencer's paths to the module's outputs; a map of two empty lists disconnects it.
//
// # Safety
//
// `cluster` must be an open handle. `map` must point to a map whose lists have their lengths.
QraceControlStatus qrace_control_qblox_set_channel_map(struct QraceControlQbloxCluster *cluster,
                                                       uint32_t slot,
                                                       uint32_t sequencer,
                                                       const struct QraceControlChannelMap *map);

// Writes to `*channels` the inputs a sequencer's acquisition paths are connected to, as
// `qrace_control_qblox_get_channel_map` does for outputs. Readout modules only.
//
// # Safety
//
// `cluster` must be an open handle. `channels` must point to memory a pointer can be written to.
QraceControlStatus qrace_control_qblox_get_acquisition_channel_map(struct QraceControlQbloxCluster *cluster,
                                                                   uint32_t slot,
                                                                   uint32_t sequencer,
                                                                   struct QraceControlChannels **channels);

// Connects a sequencer's acquisition paths to the module's inputs. Readout modules only.
//
// # Safety
//
// As for `qrace_control_qblox_set_channel_map`.
QraceControlStatus qrace_control_qblox_set_acquisition_channel_map(struct QraceControlQbloxCluster *cluster,
                                                                   uint32_t slot,
                                                                   uint32_t sequencer,
                                                                   const struct QraceControlChannelMap *map);

// Writes to `*json` the configuration of a readout module's scope, which records raw input.
// Free it with `qrace_control_free_string`. Fails with `QRACE_CONTROL_INVALID_INPUT` on a module that does not
// acquire.
//
// # Safety
//
// `cluster` must be an open handle. `json` must point to memory a pointer can be written to.
QraceControlStatus qrace_control_qblox_get_scope_config(struct QraceControlQbloxCluster *cluster,
                                                        uint32_t slot,
                                                        char **json);

// Sets some values of a scope's configuration, as `qrace_control_qblox_update_sequencer_config` does
// for a sequencer.
//
// # Safety
//
// `cluster` must be an open handle. `changes_json` must be a zero-terminated string.
QraceControlStatus qrace_control_qblox_update_scope_config(struct QraceControlQbloxCluster *cluster,
                                                           uint32_t slot,
                                                           const char *changes_json);

// Writes to `*json` the configuration of a channel of a QTM. Free it with `qrace_control_free_string`.
// Fails with `QRACE_CONTROL_INVALID_INPUT` on a module that is not a QTM.
//
// # Safety
//
// `cluster` must be an open handle. `json` must point to memory a pointer can be written to.
QraceControlStatus qrace_control_qblox_get_io_channel_config(struct QraceControlQbloxCluster *cluster,
                                                             uint32_t slot,
                                                             uint32_t channel,
                                                             char **json);

// Sets some values of the configuration of a channel of a QTM and leaves the rest as it is.
// `changes_json` is a JSON object from the name of a value, such as `out_mode`, to what to
// set it to. Fails with `QRACE_CONTROL_INVALID_INPUT` if the configuration has no such value.
//
// # Safety
//
// `cluster` must be an open handle. `changes_json` must be a zero-terminated string.
QraceControlStatus qrace_control_qblox_update_io_channel_config(struct QraceControlQbloxCluster *cluster,
                                                                uint32_t slot,
                                                                uint32_t channel,
                                                                const char *changes_json);

// Writes to `*json` what the scope of a channel of a QTM recorded since it was last read: a
// JSON list of its level each nanosecond, or of `[kind, time]` for each event, as the
// channel's `scope_mode` says. Free it with `qrace_control_free_string`.
//
// # Safety
//
// `cluster` must be an open handle. `json` must point to memory a pointer can be written to.
QraceControlStatus qrace_control_qblox_get_io_channel_scope_data(struct QraceControlQbloxCluster *cluster,
                                                                 uint32_t slot,
                                                                 uint32_t channel,
                                                                 char **json);

// Writes to `*count` how many acquisition labels the results hold.
//
// # Safety
//
// `results` must be a handle from `qrace_control_qblox_get_results`, and `count` must point to memory a
// `size_t` can be written to.
QraceControlStatus qrace_control_results_get_count(const struct QraceControlResults *results,
                                                   size_t *count);

// Writes to `*result` what the acquisition label at `index`, from 0, measured; the labels are
// in their order as strings. Its pointers are valid until the results are freed.
//
// # Safety
//
// `results` must be a handle from `qrace_control_qblox_get_results`, and `result` must point to memory a
// `QraceControlAcquisitionResult` can be written to.
QraceControlStatus qrace_control_results_get(const struct QraceControlResults *results,
                                             size_t index,
                                             struct QraceControlAcquisitionResult *result);

// Frees results. Passing null does nothing.
//
// # Safety
//
// `results` must be null or a handle that was not freed before.
void qrace_control_results_free(struct QraceControlResults *results);

// Joins the bits of a register into one number for each repetition: bit `k` of the number is
// what `register[k]` was measured as.
//
// `results` are `count` acquisition labels and what they measured, as `qrace_control_results_get` writes
// them; arrays a kind of values does not use may be null. `register` is the name of a register of
// bits, or of one bit. On success `*numbers` is a handle, which `qrace_control_numbers_get` reads, to free
// with `qrace_control_numbers_free`; on failure it is null. A result whose enums are none of theirs, whose
// kind of values its protocol and bin mode do not have, or whose label is given twice is
// `QRACE_CONTROL_INVALID_INPUT`, as is what is not a bit of the register.
//
// # Safety
//
// `results` must be an array of `count` results, whose labels are zero-terminated strings and
// whose arrays have their lengths. `register` must be a zero-terminated string, and `numbers`
// must point to memory a pointer can be written to.
QraceControlStatus qrace_control_qblox_join_bits(const struct QraceControlAcquisitionResult *results,
                                                 size_t count,
                                                 const char *register_,
                                                 struct QraceControlNumbers **numbers);

// Writes to `*values` the numbers, and to `*length` how many there are. The array is valid until
// the numbers are freed, and null if there are none.
//
// # Safety
//
// `numbers` must be a handle from `qrace_control_qblox_join_bits`, and `values` and `length` must point to
// memory a pointer and a `size_t` can be written to.
QraceControlStatus qrace_control_numbers_get(const struct QraceControlNumbers *numbers,
                                             const uint64_t **values,
                                             size_t *length);

// Frees numbers. Passing null does nothing.
//
// # Safety
//
// `numbers` must be null or a handle that was not freed before.
void qrace_control_numbers_free(struct QraceControlNumbers *numbers);

// Compiles a schedule of gates and pulse-level operations to a timed schedule, which
// `qrace_control_qblox_compile` takes.
//
// On success `*timed` is a handle to free with `qrace_control_timed_schedule_free`; on failure it is null.
//
// # Safety
//
// `schedule` and `device` must be handles of their types, and `timed` must point to memory a
// pointer can be written to.
QraceControlStatus qrace_control_compile_to_device(const struct QraceControlSchedule *schedule,
                                                   const struct QraceControlDeviceConfig *device,
                                                   struct QraceControlTimedSchedule **timed);

// Makes a sequence of a Q1ASM program, its waveforms, its weights and its acquisitions, which
// `qrace_control_qblox_upload_sequence` takes. All of them are copied. An array with a count of 0 may be
// null.
//
// On success `*sequence` is a handle to free with `qrace_control_sequence_free`; on failure it is null. A
// program that is not ASCII or too long, a name a cluster cannot hold or that is given twice, and
// a sample outside -1 to 1 are `QRACE_CONTROL_INVALID_INPUT`.
//
// # Safety
//
// `program` must be a zero-terminated string. `waveforms`, `weights` and `acquisitions` must be
// arrays of their counts, whose names are zero-terminated strings, whose data are arrays of their
// lengths and whose indices are null or point to a number. `sequence` must point to memory a
// pointer can be written to.
QraceControlStatus qrace_control_sequence_new(const char *program,
                                              const struct QraceControlWaveform *waveforms,
                                              size_t waveform_count,
                                              const struct QraceControlWaveform *weights,
                                              size_t weight_count,
                                              const struct QraceControlAcquisitionSpec *acquisitions,
                                              size_t acquisition_count,
                                              struct QraceControlSequence **sequence);

// Frees a sequence. Passing null does nothing.
//
// # Safety
//
// `sequence` must be null or a handle that was not freed before.
void qrace_control_sequence_free(struct QraceControlSequence *sequence);

// Opens the serial port of an SPI rack's controller, such as `/dev/ttyACM0` or `COM4`, and
// unlocks the rack. A port that starts with `socket://`, as `socket://127.0.0.1:5026` does, is
// the TCP socket of an emulated rack.
//
// `timeout_ms` is how long the rack has to answer anything asked of it. On success `*rack` is a
// handle to close with `qrace_control_spi_rack_close`; on failure it is null.
//
// # Safety
//
// `port` must be a zero-terminated string. `rack` must point to memory a pointer can be written
// to.
QraceControlStatus qrace_control_spi_rack_connect(const char *port,
                                                  uint32_t timeout_ms,
                                                  struct QraceControlSpiRack **rack);

// Closes a connection and frees its handle. What the rack outputs stays as it is. Passing
// null does nothing.
//
// # Safety
//
// `rack` must be null or a handle from `qrace_control_spi_rack_connect` that was not closed before.
void qrace_control_spi_rack_close(struct QraceControlSpiRack *rack);

// Writes the firmware version of the controller to `*text`, as plain text. Free it with
// `qrace_control_free_string`.
//
// # Safety
//
// `rack` must be an open handle. `text` must point to memory a pointer can be written to.
QraceControlStatus qrace_control_spi_rack_get_firmware_version(struct QraceControlSpiRack *rack,
                                                               char **text);

// Writes the temperature of the controller, in degrees Celsius, to `*temperature`.
//
// # Safety
//
// `rack` must be an open handle. `temperature` must point to memory a double can be written to.
QraceControlStatus qrace_control_spi_rack_get_temperature(struct QraceControlSpiRack *rack,
                                                          double *temperature);

// Writes the positive and the negative battery voltage, in volts, to `*positive` and
// `*negative`.
//
// # Safety
//
// `rack` must be an open handle. `positive` and `negative` must each point to memory a double
// can be written to.
QraceControlStatus qrace_control_spi_rack_get_battery_voltages(struct QraceControlSpiRack *rack,
                                                               double *positive,
                                                               double *negative);

// Says that the module at `address`, 1 to 15, is of `module_type`, and reads its DACs.
// Nothing they output changes. A module is added before its DACs are used.
//
// # Safety
//
// `rack` must be an open handle. `module_type` must be one of `QraceControlSpiModuleType`.
QraceControlStatus qrace_control_spi_rack_add_spi_module(struct QraceControlSpiRack *rack,
                                                         uint8_t address,
                                                         enum QraceControlSpiModuleType module_type);

// Writes the modules that were added to `*modules`.
//
// # Safety
//
// `rack` must be an open handle. `modules` must point to memory a `QraceControlSpiModules` can be
// written to.
QraceControlStatus qrace_control_spi_rack_get_modules(struct QraceControlSpiRack *rack,
                                                      struct QraceControlSpiModules *modules);

// Sets the current, in amperes, that DAC `dac` of the S4g at address `module` outputs. It
// must be within the span of the DAC. If the DAC has a ramp, this returns when the ramp is
// done.
//
// # Safety
//
// `rack` must be an open handle.
QraceControlStatus qrace_control_spi_rack_set_current(struct QraceControlSpiRack *rack,
                                                      uint8_t module,
                                                      uint8_t dac,
                                                      double current);

// Writes the current, in amperes, that a DAC of an S4g outputs to `*current`.
//
// # Safety
//
// `rack` must be an open handle. `current` must point to memory a double can be written to.
QraceControlStatus qrace_control_spi_rack_get_current(struct QraceControlSpiRack *rack,
                                                      uint8_t module,
                                                      uint8_t dac,
                                                      double *current);

// Adds the couplers of an SPI configuration, to set the current of each by its name: the S4g that
// each is on, unless it was added before, and the ramp of its DAC. Nothing that the rack outputs
// changes. `spi_config` is the text of an `spi_config.toml`, which qrace-tuner reads too.
//
// # Safety
//
// `rack` must be an open handle. `spi_config` must be a zero-terminated string.
QraceControlStatus qrace_control_spi_rack_add_couplers(struct QraceControlSpiRack *rack,
                                                       const char *spi_config);

// Sets the current, in amperes, that biases a coupler. It must be within the coupler's
// `max_current`, either way. This returns when the coupler's ramp is done.
//
// # Safety
//
// `rack` must be an open handle. `coupler` must be a zero-terminated string.
QraceControlStatus qrace_control_spi_rack_set_coupler_current(struct QraceControlSpiRack *rack,
                                                              const char *coupler,
                                                              double current);

// Writes the current, in amperes, that biases a coupler to `*current`.
//
// # Safety
//
// `rack` must be an open handle. `coupler` must be a zero-terminated string. `current` must point
// to memory a double can be written to.
QraceControlStatus qrace_control_spi_rack_get_coupler_current(struct QraceControlSpiRack *rack,
                                                              const char *coupler,
                                                              double *current);

// Sets the voltage, in volts, that DAC `dac` of the D5a at address `module` outputs. It must
// be within the span of the DAC. If the DAC has a ramp, this returns when the ramp is done.
//
// # Safety
//
// `rack` must be an open handle.
QraceControlStatus qrace_control_spi_rack_set_voltage(struct QraceControlSpiRack *rack,
                                                      uint8_t module,
                                                      uint8_t dac,
                                                      double voltage);

// Writes the voltage, in volts, that a DAC of a D5a outputs to `*voltage`.
//
// # Safety
//
// `rack` must be an open handle. `voltage` must point to memory a double can be written to.
QraceControlStatus qrace_control_spi_rack_get_voltage(struct QraceControlSpiRack *rack,
                                                      uint8_t module,
                                                      uint8_t dac,
                                                      double *voltage);

// Changes the span of a DAC to `span`, keeping what it outputs. Fails if the span does not
// hold that.
//
// # Safety
//
// `rack` must be an open handle. `span` must be one of `QraceControlSpan`.
QraceControlStatus qrace_control_spi_rack_set_span(struct QraceControlSpiRack *rack,
                                                   uint8_t module,
                                                   uint8_t dac,
                                                   enum QraceControlSpan span);

// Writes the span of a DAC to `*span`.
//
// # Safety
//
// `rack` must be an open handle. `span` must point to memory a `QraceControlSpan` can be written to.
QraceControlStatus qrace_control_spi_rack_get_span(struct QraceControlSpiRack *rack,
                                                   uint8_t module,
                                                   uint8_t dac,
                                                   enum QraceControlSpan *span);

// Writes the smallest change a DAC makes in its span, in amperes or volts, to `*stepsize`.
//
// # Safety
//
// `rack` must be an open handle. `stepsize` must point to memory a double can be written to.
QraceControlStatus qrace_control_spi_rack_get_stepsize(struct QraceControlSpiRack *rack,
                                                       uint8_t module,
                                                       uint8_t dac,
                                                       double *stepsize);

// Makes a DAC go to each new value in steps of at most `max_step`, in amperes or volts, at
// `rate`, in amperes or volts a second. Both are above 0. A rate that takes more than a day
// to cross the widest span of the module is taken for a mistake, and refused.
//
// # Safety
//
// `rack` must be an open handle.
QraceControlStatus qrace_control_spi_rack_set_ramp(struct QraceControlSpiRack *rack,
                                                   uint8_t module,
                                                   uint8_t dac,
                                                   double rate,
                                                   double max_step);

// Makes a DAC go to each new value at once, which is how a DAC starts.
//
// # Safety
//
// `rack` must be an open handle.
QraceControlStatus qrace_control_spi_rack_clear_ramp(struct QraceControlSpiRack *rack,
                                                     uint8_t module,
                                                     uint8_t dac);

// Writes the ramp of a DAC to `*rate` and `*max_step`; both are 0 for a DAC with no ramp.
//
// # Safety
//
// `rack` must be an open handle. `rate` and `max_step` must each point to memory a double can
// be written to.
QraceControlStatus qrace_control_spi_rack_get_ramp(struct QraceControlSpiRack *rack,
                                                   uint8_t module,
                                                   uint8_t dac,
                                                   double *rate,
                                                   double *max_step);

// Sets every DAC of every module that was added to 0, each by its ramp if it has one.
//
// # Safety
//
// `rack` must be an open handle.
QraceControlStatus qrace_control_spi_rack_set_dacs_zero(struct QraceControlSpiRack *rack);

// Writes a handle to what stops the ramps of a rack to `*control`. Free it with
// `qrace_control_ramp_control_free`; on failure it is null.
//
// Ask for it before a ramp starts: the rack is used by one thread at a time, and a ramp
// holds it until it is done. The control is then used from another thread.
//
// # Safety
//
// `rack` must be an open handle. `control` must point to memory a pointer can be written to.
QraceControlStatus qrace_control_spi_rack_get_ramp_control(struct QraceControlSpiRack *rack,
                                                           struct QraceControlRampControl **control);

// Stops the ramp that is under way on the rack, if one is: its DAC stays at the step it is
// on, and the call that ramps returns `QRACE_CONTROL_STOPPED`. `qrace_control_spi_rack_set_dacs_zero` is stopped
// as a whole. Does nothing if no ramp is under way.
//
// # Safety
//
// `control` must be a handle from `qrace_control_spi_rack_get_ramp_control` that was not freed.
QraceControlStatus qrace_control_ramp_control_stop(const struct QraceControlRampControl *control);

// Writes to `*is_ramping` whether a call that ramps is under way on the rack: a set of a DAC
// that has a ramp, or `qrace_control_spi_rack_set_dacs_zero`.
//
// # Safety
//
// `control` must be a handle from `qrace_control_spi_rack_get_ramp_control` that was not freed.
// `is_ramping` must point to memory a bool can be written to.
QraceControlStatus qrace_control_ramp_control_is_ramping(const struct QraceControlRampControl *control,
                                                         bool *is_ramping);

// Frees a handle from `qrace_control_spi_rack_get_ramp_control`. Passing null does nothing.
//
// # Safety
//
// `control` must be null or a handle from `qrace_control_spi_rack_get_ramp_control` that was not freed
// before, and that no other thread is using.
void qrace_control_ramp_control_free(struct QraceControlRampControl *control);

// Frees a string this library returned. Passing null does nothing.
//
// # Safety
//
// `text` must be null or a string returned by a function of this library through an output
// parameter, and not freed before.
void qrace_control_free_string(char *text);

// Writes the version of the library that is loaded to `*version`, as `2027.1.7`. It may be
// another than the one a program was compiled with. Free it with `qrace_control_free_string`.
//
// # Safety
//
// `version` must point to memory a pointer can be written to.
QraceControlStatus qrace_control_get_version(char **version);

#ifdef __cplusplus
}  // extern "C"
#endif  // __cplusplus

#endif  /* QRACE_CONTROL_H */
