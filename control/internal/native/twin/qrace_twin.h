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

#ifndef QRACE_TWIN_H
#define QRACE_TWIN_H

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

// What a call came to. Anything but `QRACE_TWIN_OK` is a failure.
enum QraceTwinStatus
#if defined(__cplusplus) || __STDC_VERSION__ >= 202311L
  : int32_t
#endif // defined(__cplusplus) || __STDC_VERSION__ >= 202311L
 {
  QRACE_TWIN_OK = 0,
  // The caller passed a value that cannot be used: a chip, a wiring or an option the twin
  // refuses, or a null pointer.
  QRACE_TWIN_INVALID_INPUT = 1,
  // An instrument of the twin could not listen on a port.
  QRACE_TWIN_LISTEN_ERROR = 2,
  // A fault in the twin itself.
  QRACE_TWIN_INTERNAL_ERROR = 3,
};
#ifndef __cplusplus
#if __STDC_VERSION__ >= 202311L
typedef enum QraceTwinStatus QraceTwinStatus;
#else
typedef int32_t QraceTwinStatus;
#endif // __STDC_VERSION__ >= 202311L
#endif // __cplusplus

// The type of a module of a twin's cluster.
typedef enum QraceTwinModuleType {
  QRACE_TWIN_QCM = 0,
  QRACE_TWIN_QCM_RF = 1,
  QRACE_TWIN_QRM = 2,
  QRACE_TWIN_QRM_RF = 3,
  QRACE_TWIN_QTM = 4,
} QraceTwinModuleType;

// Where a drive's carrier goes by a positive phase shift.
typedef enum QraceTwinPhaseDirection {
  // Behind, as the `Rz` of `qblox-scheduler` needs. It is the default.
  QRACE_TWIN_PHASE_BEHIND = 0,
  // Ahead, as Qblox documents.
  QRACE_TWIN_PHASE_AHEAD = 1,
} QraceTwinPhaseDirection;

// A running twin: its cluster and SPI racks, until `qrace_twin_stop`.
typedef struct QraceControlTwin QraceControlTwin;

// A chip, checked: each value in its range, and its names matching.
typedef struct QraceTwinChip QraceTwinChip;

// How the instruments are wired to a chip, checked as far as it can be without the chip and the
// cluster, which starting a twin checks.
typedef struct QraceTwinWiring QraceTwinWiring;

// A module of a twin's cluster, in a slot.
typedef struct QraceTwinModule {
  uint32_t slot;
  enum QraceTwinModuleType module_type;
} QraceTwinModule;

// A further cluster of a twin of several. Zeros and nulls but for `name` are the defaults.
typedef struct QraceTwinCluster {
  // The name the wiring gives it.
  const char *name;
  // Its local port; 0 picks a free one.
  uint16_t port;
  // `module_count` modules, as those of `QraceTwinOptions`.
  const struct QraceTwinModule *modules;
  size_t module_count;
} QraceTwinCluster;

// How a twin is started. Zeros and nulls are the defaults.
typedef struct QraceTwinOptions {
  // The name the wiring gives the cluster; `cluster` if null.
  const char *cluster;
  // The cluster's local port; 0 picks a free one.
  uint16_t port;
  // What the noise starts from, in place of the chip's `noise_seed`; the chip's if null.
  const uint64_t *seed;
  // `module_count` modules, each in a slot the wiring would give another module. Each other
  // slot the wiring names gets the module it needs.
  const struct QraceTwinModule *modules;
  size_t module_count;
  // The answer to `*IDN?`; that of a cluster if null.
  const char *idn;
  // `other_cluster_count` further clusters, besides `cluster`; none if 0.
  const struct QraceTwinCluster *other_clusters;
  size_t other_cluster_count;
} QraceTwinOptions;

// Where an SPI rack of a twin listens.
typedef struct QraceTwinRack {
  const char *name;
  // `socket://HOST:PORT`.
  const char *address;
} QraceTwinRack;

// Where a further cluster of a twin of several listens.
typedef struct QraceTwinClusterAddress {
  const char *name;
  // `HOST:PORT`.
  const char *address;
} QraceTwinClusterAddress;

// Where a twin's instruments listen, which a program connects to as to real instruments.
typedef struct QraceTwinAddresses {
  // The cluster's, as `HOST:PORT`.
  const char *cluster;
  // `rack_count` racks, in the order of their names.
  const struct QraceTwinRack *racks;
  size_t rack_count;
  // `other_cluster_count` further clusters, in the order of their names.
  const struct QraceTwinClusterAddress *other_clusters;
  size_t other_cluster_count;
} QraceTwinAddresses;

// A fixed-frequency transmon of a chip, by its name.
typedef struct QraceTwinTransmon {
  const char *name;
  // Of the transition from |0> to |1>, in Hz.
  double frequency;
  // The frequency of |1> to |2> less that of |0> to |1>, in Hz; below 0.
  double anharmonicity;
  // The Rabi frequency, in Hz, of a resonant drive of amplitude 1 at the chip.
  double rabi_frequency;
  // The relaxation time, in seconds.
  double t1;
  // The dephasing time, in seconds: at most twice `t1`.
  double t2;
  enum QraceTwinPhaseDirection phase_direction;
  // The population of |1> that it relaxes to, as its bath excites it, from 0 up to 0.5.
  double residual_population;
  // How far its frequency wanders, in Hz over the square root of a second the chip plays.
  double frequency_drift;
} QraceTwinTransmon;

// A transmon's readout resonator, by the name of its transmon.
typedef struct QraceTwinResonator {
  const char *name;
  // Of its dip with its transmon in |0>, at a weak readout, in Hz.
  double frequency;
  // The shift of its dip, in Hz, with its transmon in |1>; not 0.
  double dispersive_shift;
  // Of its dip at a readout too strong for the transmon to shift it, in Hz.
  double bare_frequency;
  // The amplitude at the chip at which its dip is half way to its bare frequency.
  double critical_amplitude;
  double internal_quality;
  double coupling_quality;
} QraceTwinResonator;

// A flux-tunable coupler, by its name. A number that may be left out is null if it is.
typedef struct QraceTwinCoupler {
  const char *name;
  // The names of the transmons it couples.
  const char *transmons[2];
  // Of its transition from |0> to |1> at zero flux, in Hz.
  double max_frequency;
  // The part of its Josephson energy left at half a flux quantum, from 0 to 1.
  double asymmetry;
  // In Hz; below 0.
  double anharmonicity;
  // Its exchange coupling to each of its transmons, in their order, in Hz.
  double couplings[2];
  // The exchange coupling between its transmons themselves, in Hz.
  double direct_coupling;
  // Its relaxation time, in seconds; null if it does not decay.
  const double *t1;
  // Its dephasing time, in seconds; given with `t1`.
  const double *t2;
  // Its flux, in flux quanta, without a current or a pulse.
  double flux_offset;
  // The flux, in flux quanta, of an ampere of DC current.
  double flux_per_current;
  // The flux, in flux quanta, of an amplitude of 1 on its flux line at the chip; not 0.
  double flux_per_amplitude;
} QraceTwinCoupler;

// A chip: each array holds its count of values, and is null if that is 0. A number that may be
// left out is null if it is.
typedef struct QraceTwinChipValues {
  const struct QraceTwinTransmon *transmons;
  size_t transmon_count;
  const struct QraceTwinResonator *resonators;
  size_t resonator_count;
  const struct QraceTwinCoupler *couplers;
  size_t coupler_count;
  // Whether two driven transmons pick up the static ZZ of the parked coupler between them;
  // true if null.
  const bool *static_zz;
  // What seeds the noise; fresh for each twin if null.
  const uint64_t *noise_seed;
  // How many bins a turn of a flux pulse's carrier phase is rounded to; exact if null.
  const uint32_t *flux_phase_bins;
} QraceTwinChipValues;

// An RF output or input of a module of a cluster, and the gain of the cable on it.
typedef struct QraceTwinConnector {
  // The name of the cluster.
  const char *component;
  // The module's slot, from 1.
  uint32_t slot;
  uint32_t index;
  // In dB, attenuators and amplifiers together.
  double gain;
} QraceTwinConnector;

// The drive line of a transmon.
typedef struct QraceTwinDrive {
  const char *transmon;
  struct QraceTwinConnector connector;
} QraceTwinDrive;

// A readout feedline: the resonators hanging on it, and where it meets the cluster.
typedef struct QraceTwinFeedline {
  // The names of the `transmon_count` transmons whose resonators hang on it.
  const char *const *transmons;
  size_t transmon_count;
  // The output that drives it.
  struct QraceTwinConnector source;
  // The input it reaches.
  struct QraceTwinConnector sink;
  // The standard deviation of the I, and of the Q, averaged over a microsecond, in full-scale
  // units.
  double noise;
  // The time of flight from its output to its input, in ns.
  int64_t delay;
} QraceTwinFeedline;

// A coupler's flux line.
typedef struct QraceTwinFluxLine {
  const char *coupler;
  struct QraceTwinConnector port;
  // The frequency of the local oscillator that mixes an RF output down, in Hz; null for a
  // baseband output.
  const double *mixer_frequency;
} QraceTwinFluxLine;

// A coupler's DC bias: an output of a module of an SPI rack.
typedef struct QraceTwinBiasLine {
  const char *coupler;
  // The name of the rack.
  const char *component;
  // The module's address in the rack, from 1 to 15.
  uint8_t module;
  // The output's index on the module.
  uint8_t dac;
  // The resistance, in ohms, that turns the voltage of a D5a into a current; null on an S4g.
  const double *resistance;
} QraceTwinBiasLine;

// What a transmon's drive line plays that also reaches another transmon.
typedef struct QraceTwinCrosstalk {
  // The transmon whose drive line it is.
  const char *line;
  // The transmon it also reaches.
  const char *transmon;
  // Its amplitude at that transmon, against the line's at its own.
  double gain;
  // How far its carrier is ahead there of the line's at its own, in degrees.
  double phase;
} QraceTwinCrosstalk;

// A wiring: each array holds its count of values, and is null if that is 0.
typedef struct QraceTwinWiringValues {
  const struct QraceTwinDrive *drives;
  size_t drive_count;
  const struct QraceTwinFeedline *feedlines;
  size_t feedline_count;
  const struct QraceTwinFluxLine *fluxes;
  size_t flux_count;
  const struct QraceTwinBiasLine *biases;
  size_t bias_count;
  const struct QraceTwinCrosstalk *crosstalk;
  size_t crosstalk_count;
  // The names of the clusters that SYNQ joins, which share their reference.
  const char *const *synq;
  size_t synq_count;
} QraceTwinWiringValues;

#ifdef __cplusplus
extern "C" {
#endif // __cplusplus

// Reads a chip from text of a format, and checks it: that it has the attributes of a chip and no
// others, each of its type and in its range, and that its names match.
//
// On success `*chip` is a handle to free with `qrace_twin_chip_free`; on failure it is null.
//
// # Safety
//
// `text` must be a zero-terminated string, `format` one of `QraceControlFormat`, and `chip` must point to
// memory a pointer can be written to.
QraceTwinStatus qrace_twin_chip_read(const char *text,
                                     QraceControlFormat format,
                                     struct QraceTwinChip **chip);

// Writes a chip to `*json`, every attribute of it set. Free it with `qrace_twin_free_string`.
//
// # Safety
//
// `chip` must be a handle of a chip, and `json` must point to memory a pointer can be written to.
QraceTwinStatus qrace_twin_chip_to_json(const struct QraceTwinChip *chip, char **json);

// Frees a chip. Passing null does nothing.
//
// # Safety
//
// `chip` must be null or a handle that was not freed before.
void qrace_twin_chip_free(struct QraceTwinChip *chip);

// Reads a wiring from text of a format, as `qrace_twin_chip_read` reads a chip. Its values are
// checked as far as they can be without the chip and the cluster, which starting a twin checks.
// Free it with `qrace_twin_wiring_free`.
//
// # Safety
//
// As for `qrace_twin_chip_read`.
QraceTwinStatus qrace_twin_wiring_read(const char *text,
                                       QraceControlFormat format,
                                       struct QraceTwinWiring **wiring);

// Writes a wiring to `*json`. Free it with `qrace_twin_free_string`.
//
// # Safety
//
// `wiring` must be a handle of a wiring, and `json` must point to memory a pointer can be written
// to.
QraceTwinStatus qrace_twin_wiring_to_json(const struct QraceTwinWiring *wiring, char **json);

// Frees a wiring. Passing null does nothing.
//
// # Safety
//
// `wiring` must be null or a handle that was not freed before.
void qrace_twin_wiring_free(struct QraceTwinWiring *wiring);

// Starts a twin of a chip and the wiring of the instruments to it, on free local ports, and
// writes its handle to `*twin`, or null if it fails. The chip and the wiring are copied: they may
// be freed once it returns.
//
// `options` is null for the defaults. A chip and a wiring that do not fit each other, or a module
// that does not fit the wiring, are `QRACE_TWIN_INVALID_INPUT`.
//
// # Safety
//
// `chip` and `wiring` must be handles of their types. `options` must be null or point to options
// whose strings are null or zero-terminated, whose `seed` is null or points to a number, whose
// `modules` points to `module_count` modules, and whose module types are each one of
// `QraceTwinModuleType`. `twin` must point to memory a pointer can be written to.
QraceTwinStatus qrace_twin_start(const struct QraceTwinChip *chip,
                                 const struct QraceTwinWiring *wiring,
                                 const struct QraceTwinOptions *options,
                                 struct QraceControlTwin **twin);

// Writes the twin's addresses to `*addresses`. Its pointers are valid until the twin is stopped.
//
// # Safety
//
// `twin` must be a handle of a running twin. `addresses` must point to memory a
// `QraceTwinAddresses` can be written to.
QraceTwinStatus qrace_twin_get_addresses(const struct QraceControlTwin *twin,
                                         struct QraceTwinAddresses *addresses);

// Stops a twin: its instruments stop listening, and the handle is freed. Passing null does
// nothing.
//
// # Safety
//
// `twin` must be null or a handle of a running twin, not used again.
void qrace_twin_stop(struct QraceControlTwin *twin);

// The message of the last failure on the calling thread, or an empty string.
//
// The library owns the string: do not free it. It is valid until the calling thread next calls a
// function of this library. Never null.
const char *qrace_twin_last_error_message(void);

// Frees a string this library returned. Passing null does nothing.
//
// # Safety
//
// `text` must be null or a string a function of this library returned through an output
// parameter, not freed before.
void qrace_twin_free_string(char *text);

// Writes the version of the library that is loaded to `*version`, as `2027.1.0-rc.6`. It may be
// another than the one a program was compiled with. Free it with `qrace_twin_free_string`.
//
// # Safety
//
// `version` must point to memory a pointer can be written to.
QraceTwinStatus qrace_twin_get_version(char **version);

// Makes a chip of values, and checks it as `qrace_twin_chip_read` checks one it reads. A name given
// twice is refused. The values are copied: they may be freed once it returns.
//
// On success `*chip` is a handle to free with `qrace_twin_chip_free`; on failure it is null.
//
// # Safety
//
// `values` must be null or point to values whose arrays hold their counts, whose strings are
// zero-terminated, whose numbers that may be left out are null or point to one, and whose phase
// directions are each one of `QraceTwinPhaseDirection`. `chip` must point to memory a pointer can
// be written to.
QraceTwinStatus qrace_twin_chip_new(const struct QraceTwinChipValues *values,
                                    struct QraceTwinChip **chip);

// Writes the values of a chip to `*values`, every one of them set that it has. Its pointers are
// valid until the chip is freed.
//
// # Safety
//
// `chip` must be a handle of a chip, and `values` must point to memory a `QraceTwinChipValues` can
// be written to.
QraceTwinStatus qrace_twin_chip_get_values(const struct QraceTwinChip *chip,
                                           struct QraceTwinChipValues *values);

// Makes a wiring of values, and checks it as `qrace_twin_wiring_read` checks one it reads, as
// `qrace_twin_chip_new` makes a chip. Free it with `qrace_twin_wiring_free`.
//
// # Safety
//
// `values` must be null or point to values whose arrays hold their counts, whose strings are
// zero-terminated, and whose numbers that may be left out are null or point to one. `wiring` must
// point to memory a pointer can be written to.
QraceTwinStatus qrace_twin_wiring_new(const struct QraceTwinWiringValues *values,
                                      struct QraceTwinWiring **wiring);

// Writes the values of a wiring to `*values`. Its pointers are valid until the wiring is freed.
//
// # Safety
//
// `wiring` must be a handle of a wiring, and `values` must point to memory a
// `QraceTwinWiringValues` can be written to.
QraceTwinStatus qrace_twin_wiring_get_values(const struct QraceTwinWiring *wiring,
                                             struct QraceTwinWiringValues *values);

#ifdef __cplusplus
}  // extern "C"
#endif  // __cplusplus

#endif  /* QRACE_TWIN_H */
