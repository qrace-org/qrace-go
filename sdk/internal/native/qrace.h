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

#ifndef QRACE_H
#define QRACE_H

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

// What a call came to. Anything but QRACE_OK is a failure.
//
// The numbers are those of qrace-control's QraceControlStatus, which has more of them: qrace has no
// instrument to fail.
enum QraceStatus
#if defined(__cplusplus) || __STDC_VERSION__ >= 202311L
  : int32_t
#endif // defined(__cplusplus) || __STDC_VERSION__ >= 202311L
 {
  QRACE_OK = 0,
  // A server could not be reached, or the connection broke.
  QRACE_CONNECTION_ERROR = 1,
  // A server did not answer in time.
  QRACE_TIMEOUT = 2,
  // A server or a quantum computer reported a failure of its own, such as a job that failed.
  QRACE_BACKEND_ERROR = 4,
  // What is asked is not supported: a statement that is not simulated yet, or a circuit of
  // more qubits than fit in memory.
  QRACE_UNSUPPORTED = 5,
  // The caller passed a value that cannot be used.
  QRACE_INVALID_INPUT = 6,
  // A fault in qrace itself.
  QRACE_INTERNAL_ERROR = 7,
};
#ifndef __cplusplus
#if __STDC_VERSION__ >= 202311L
typedef enum QraceStatus QraceStatus;
#else
typedef int32_t QraceStatus;
#endif // __STDC_VERSION__ >= 202311L
#endif // __cplusplus

// Which qubits a layer of an ansatz ties together, each pair with a cx.
typedef enum QraceEntanglement {
  // Each qubit with the next, the last pair first. It gives the same as
  // QRACE_ENTANGLEMENT_FULL, with fewer gates.
  QRACE_ENTANGLEMENT_REVERSE_LINEAR = 0,
  // Each qubit with the next, the first pair first.
  QRACE_ENTANGLEMENT_LINEAR = 1,
  // The last qubit with the first, and then as QRACE_ENTANGLEMENT_LINEAR.
  QRACE_ENTANGLEMENT_CIRCULAR = 2,
  // Each qubit with every one after it.
  QRACE_ENTANGLEMENT_FULL = 3,
} QraceEntanglement;

// How far a backend works out what it measures, as Qiskit names and numbers it.
typedef enum QraceMeasLevel {
  // The signal itself, a complex number for each nanosecond of the readout.
  QRACE_MEAS_RAW = 0,
  // The signal of a readout as one point in the IQ plane.
  QRACE_MEAS_KERNELED = 1,
  // Whether each point is a 0 or a 1.
  QRACE_MEAS_CLASSIFIED = 2,
} QraceMeasLevel;

// Whether a backend sends each shot or their mean.
typedef enum QraceMeasReturnType {
  // Each shot.
  QRACE_MEAS_SINGLE = 0,
  // The mean of the shots.
  QRACE_MEAS_AVERAGE = 1,
} QraceMeasReturnType;

// How far a job is.
typedef enum QraceJobStatus {
  // It waits for its turn.
  QRACE_JOB_QUEUED = 0,
  QRACE_JOB_RUNNING = 1,
  // It ran, and what it measured can be read.
  QRACE_JOB_DONE = 2,
  QRACE_JOB_CANCELLED = 3,
  QRACE_JOB_FAILED = 4,
} QraceJobStatus;

// Where a request is.
typedef enum QraceRequestStatus {
  // Nobody has decided on it yet.
  QRACE_REQUEST_PENDING = 0,
  QRACE_REQUEST_GRANTED = 1,
  QRACE_REQUEST_DECLINED = 2,
  // The one who asked took it back.
  QRACE_REQUEST_WITHDRAWN = 3,
} QraceRequestStatus;

// The page a drawing is made for.
typedef enum QraceTheme {
  // Dark lines on white.
  QRACE_THEME_LIGHT = 0,
  // Light lines on near black.
  QRACE_THEME_DARK = 1,
} QraceTheme;

// A quantum computer that a server knows.
typedef struct QraceBackend QraceBackend;

// The quantum computers a server knew when it was asked.
typedef struct QraceBackends QraceBackends;

// The bookings a quantum computer had when it was asked.
typedef struct QraceBookings QraceBookings;

// Circuits to be sent as one job.
typedef struct QraceCircuits QraceCircuits;

// A count for each key, in the order of the keys as text: how many shots measured each value
// of the bits, or how many of each operation a circuit has.
typedef struct QraceCounts QraceCounts;

// How a circuit is drawn.
//
// Each option is set by a function of its own, so that an option added later is one more
// function, and a caller of the ones there are is not changed.
typedef struct QraceDrawOptions QraceDrawOptions;

// A circuit fitted to a device, and where its qubits are.
typedef struct QraceFittedCircuit QraceFittedCircuit;

// How fast the value of an observable grows with each parameter of a circuit: a number a
// parameter.
typedef struct QraceGradient QraceGradient;

// How counts are drawn as SVG. Each option is set by a function of its own.
typedef struct QraceHistogramOptions QraceHistogramOptions;

// What several runs counted, each with its name, to be drawn in one chart.
typedef struct QraceHistogramRuns QraceHistogramRuns;

// The instructions of a circuit, or of one side of an if, in the order they are done.
typedef struct QraceInstructions QraceInstructions;

// Circuits that were sent to a quantum computer.
typedef struct QraceJob QraceJob;

// All that a job measured, whatever its level: a point in the IQ plane of each shot, or the
// signal itself.
typedef struct QraceJobData QraceJobData;

// What the circuits of a job measured.
typedef struct QraceJobResult QraceJobResult;

// How a circuit is drawn as LaTeX. Each option is set by a function of its own.
typedef struct QraceLatexOptions QraceLatexOptions;

// What each bit of a circuit was measured as in every shot, by the name of the bit.
typedef struct QraceMeasuredBits QraceMeasuredBits;

// What some qubits of a state were measured as, and the state after that.
typedef struct QraceMeasuredState QraceMeasuredState;

// How noisy the qubits of a simulation are. Each kind of noise is set by a function of its
// own.
//
// A chance is from 0 to 1. What is set is checked when a circuit is simulated with it.
typedef struct QraceNoiseModel QraceNoiseModel;

// The projects a user had when the cloud was asked.
typedef struct QraceProjects QraceProjects;

// A server that knows some quantum computers, and the token or the key it is asked with.
typedef struct QraceProvider QraceProvider;

// A quantum circuit: an OpenQASM 3 program, and what is added to it.
//
// A qubit is the number of its place among the qubits of the circuit, from 0, and a bit that
// of its place among the bits.
typedef struct QraceQuantumCircuit QraceQuantumCircuit;

// What a user had asked a cloud for when it was asked.
typedef struct QraceRequests QraceRequests;

// How the circuits of a job are run.
typedef struct QraceRunOptions QraceRunOptions;

// What is asked of a simulation.
//
// Each option is set by a function of its own, so that an option added later is one more
// function, and a caller of the ones there are is not changed.
typedef struct QraceSimulationOptions QraceSimulationOptions;

// What a simulation gives: its counts, and the shots and the seed it ran with.
typedef struct QraceSimulationResult QraceSimulationResult;

// A sum of Pauli strings, each with a number: ZZ + 0.5 * XI.
//
// A string has a letter a qubit, I, X, Y or Z, with qubit 0 last, as the bits of a
// count's key are and as Qiskit writes one.
typedef struct QraceSparsePauliOp QraceSparsePauliOp;

// The state of the qubits of a circuit: an amplitude for each value they can have.
typedef struct QraceStatevector QraceStatevector;

// How a circuit is drawn as SVG. Each option is set by a function of its own.
typedef struct QraceSvgOptions QraceSvgOptions;

// A device, as the transpiler sees it.
typedef struct QraceTarget QraceTarget;

// How a circuit is fitted to a device. Each option is set by a function of its own.
typedef struct QraceTranspileOptions QraceTranspileOptions;

// A complex number: a real and an imaginary part.
typedef struct QraceComplex {
  double re;
  double im;
} QraceComplex;

// What a server says of a quantum computer.
typedef struct QraceBackendInfo {
  // Zero-terminated text the backend owns, valid until it is freed, as are the two below.
  const char *name;
  const char *version;
  // What its owners say of it, or empty text.
  const char *description;
  size_t num_qubits;
  bool is_online;
  bool is_simulator;
} QraceBackendInfo;

// What a quantum computer allows in a booking.
typedef struct QraceBookingRules {
  // In seconds, as is the one below.
  double min_length;
  double max_length;
  // The bookings of one user that may start on a day, in UTC.
  uint64_t max_per_day;
  // How many seconds the user may run nothing before jobs of others are run meanwhile.
  double max_idle_time;
  // How far ahead a booking may start, in days.
  uint64_t max_days_ahead;
} QraceBookingRules;

// A time in which a quantum computer runs the jobs of one user.
typedef struct QraceBooking {
  // Zero-terminated text the bookings own, valid until they are freed, as is the one below.
  const char *id;
  // Whose it is, or empty text: only they and administrators are told.
  const char *user_id;
  // In seconds since 1970, in UTC, as is the one below.
  double starts_at;
  double ends_at;
} QraceBooking;

// One key and its count: a value of the bits and how many shots measured it, or the name of
// an operation and how many of it a circuit has.
typedef struct QraceCount {
  // A value of the bits is written as Qiskit writes it: a character a bit, the first bit of
  // a register last, and the registers apart by a space, the first register last.
  // Zero-terminated text the counts own, valid until the counts are freed.
  const char *key;
  uint64_t count;
} QraceCount;

// How a job was measured.
typedef struct QraceJobDataInfo {
  // Zero-terminated text the data own, valid until they are freed.
  const char *job_id;
  enum QraceMeasLevel meas_level;
  enum QraceMeasReturnType meas_return;
  // How many times each circuit was run.
  uint64_t shots;
  size_t measurement_count;
} QraceJobDataInfo;

// One measurement of a circuit.
typedef struct QraceMeasurement {
  // The place of the circuit in the job, from 0.
  size_t circuit;
  // The number that the backend's owners know the qubit by, as 12 of q12.
  int64_t qubit;
  // The bit of the circuit that it was measured into.
  size_t clbit;
  // At QRACE_MEAS_RAW, the frequency that the signal is still at, in Hz; 0 at the others.
  double frequency;
  // At QRACE_MEAS_RAW, the seconds from where the phase of that frequency is zero to the
  // first point; 0 at the others.
  double start;
} QraceMeasurement;

// One Pauli string of an observable, and the number it is multiplied by.
typedef struct QracePauliTerm {
  // Zero-terminated text the observable owns, valid until the observable is freed.
  const char *label;
  double coefficient;
} QracePauliTerm;

// A group of users with time on the backends of a cloud.
typedef struct QraceProject {
  // Zero-terminated text the projects own, valid until they are freed, as are the two below.
  const char *id;
  const char *name;
  // It may be empty text.
  const char *description;
  // Whether it is the one that a user has to themselves.
  bool is_personal;
  // Whether it may run jobs.
  bool is_active;
  // Whether its jobs may have pulses of their own.
  bool is_pulse_allowed;
  // The seconds left on the backends, which its last job may have made negative.
  double qpu_seconds;
} QraceProject;

// What a user asked a cloud for, and what became of it.
typedef struct QraceRequest {
  // Zero-terminated text the requests own, valid until they are freed, as is each below.
  const char *id;
  // What it asks for, as the cloud names it: time, new-project, pulses or membership.
  const char *kind;
  // The name of the project it is about.
  const char *project_name;
  // The seconds that it asks for, or 0 if it is for something else.
  double qpu_seconds;
  // Why, as its user said.
  const char *reason;
  enum QraceRequestStatus status;
  // What the one who decided had to say, or empty text.
  const char *answer;
  // The seconds that it was granted, or 0.
  double granted_qpu_seconds;
  // In seconds since 1970, in UTC.
  double created_at;
} QraceRequest;

// Qubits or bits declared under one name.
typedef struct QraceRegister {
  // Zero-terminated text the circuit owns, valid until the circuit is freed.
  const char *name;
  size_t size;
  // Whether it is declared with a size, as qubit[2] q;, so that its members are q[0] and
  // q[1]. One declared without, as qubit q;, is q.
  bool is_indexed;
} QraceRegister;

// Two qubits of a device that a gate can be on, whichever is the first.
typedef struct QraceCoupling {
  size_t qubit1;
  size_t qubit2;
} QraceCoupling;

#ifdef __cplusplus
extern "C" {
#endif // __cplusplus

// Makes the Fourier transform of a state of num_qubits qubits: the amplitude of each number
// y becomes the sum of e^(2πi·x·y/N)/√N times the amplitude of x, over all N numbers
// x. Its inverse undoes it. More than 1024 qubits are QRACE_UNSUPPORTED.
//
// On success *circuit is a handle to free with qrace_quantum_circuit_free; on failure it is
// null.
//
// circuit must point to memory a pointer can be written to.
QraceStatus qrace_qft(size_t num_qubits, struct QraceQuantumCircuit **circuit);

// Makes the circuit that estimates the phase of unitary, on qubits in a state that it turns
// by a part φ of a whole turn and changes in no other way.
//
// The first num_evaluation_qubits qubits are measured afterwards: the number they make,
// divided by 2^num_evaluation_qubits, is φ, or most likely one of the two nearest to it.
// The qubits of unitary follow them. More than 30 evaluation qubits are QRACE_INVALID_INPUT,
// and so is a unitary that is not of gates only. More than 900,000 gates of it are
// QRACE_UNSUPPORTED.
//
// On success *circuit is a handle to free with qrace_quantum_circuit_free; on failure it is
// null.
//
// unitary must be a handle of a circuit, and circuit must point to memory a pointer can be
// written to.
QraceStatus qrace_phase_estimation(size_t num_evaluation_qubits,
                                   const struct QraceQuantumCircuit *unitary,
                                   struct QraceQuantumCircuit **circuit);

// Makes the circuit that turns the sign of the amplitude of each marked value, and of no
// other: what qrace_grover_operator looks for. A value is written as a key of counts is, qubit
// 0 last: 011. More than 400,000 digits together are QRACE_UNSUPPORTED.
//
// On success *circuit is a handle to free with qrace_quantum_circuit_free; on failure it is
// null.
//
// marked_states must point to marked_state_count pointers to zero-terminated text, and
// circuit to memory a pointer can be written to.
QraceStatus qrace_grover_oracle(const char *const *marked_states,
                                size_t marked_state_count,
                                struct QraceQuantumCircuit **circuit);

// Makes one step of a search: oracle, and then what turns the state about the one the search
// starts from. That is what state_preparation makes of qubits at 0, or every value alike if
// it is null.
//
// The search is the start, and then this step as many times as qrace_optimal_num_iterations
// says. A circuit that is not of gates only is QRACE_INVALID_INPUT.
//
// On success *circuit is a handle to free with qrace_quantum_circuit_free; on failure it is
// null.
//
// oracle must be a handle of a circuit, state_preparation null or a handle of one, and
// circuit must point to memory a pointer can be written to.
QraceStatus qrace_grover_operator(const struct QraceQuantumCircuit *oracle,
                                  const struct QraceQuantumCircuit *state_preparation,
                                  struct QraceQuantumCircuit **circuit);

// Writes to *num_iterations how many steps of a search make a marked value most likely to be
// measured, where num_solutions of the values of num_qubits qubits are marked and the
// search starts from every value alike. More steps than this make it less likely again.
//
// More than 52 qubits are QRACE_UNSUPPORTED.
//
// num_iterations must point to memory a uint32_t can be written to.
QraceStatus qrace_optimal_num_iterations(uint64_t num_solutions,
                                         size_t num_qubits,
                                         uint32_t *num_iterations);

// Makes an ansatz of ry on each qubit, reps times followed by a layer of cx and ry
// again. It has real amplitudes only.
//
// Its parameters are theta_0, theta_1 and on, in the order of the gates: reps + 1 for
// each qubit. An ansatz of more than 100,000 gates is QRACE_UNSUPPORTED.
//
// On success *circuit is a handle to free with qrace_quantum_circuit_free; on failure it is
// null.
//
// entanglement must be one of QraceEntanglement, and circuit must point to memory a
// pointer can be written to.
QraceStatus qrace_real_amplitudes(size_t num_qubits,
                                  enum QraceEntanglement entanglement,
                                  size_t reps,
                                  struct QraceQuantumCircuit **circuit);

// Makes an ansatz as qrace_real_amplitudes does, with an rz on each qubit after each layer
// of ry: 2 * (reps + 1) parameters for each qubit.
//
// On success *circuit is a handle to free with qrace_quantum_circuit_free; on failure it is
// null.
//
// entanglement must be one of QraceEntanglement, and circuit must point to memory a
// pointer can be written to.
QraceStatus qrace_efficient_su2(size_t num_qubits,
                                enum QraceEntanglement entanglement,
                                size_t reps,
                                struct QraceQuantumCircuit **circuit);

// Makes the ansatz of QAOA for a cost to make the least: every value alike, and then reps
// times the evolution under the cost, e^(-i·gamma·C), and an rx(2·beta) on each qubit.
//
// Its parameters are beta_0, beta_1 and on, and then gamma_0 and on. The strings of a
// cost that do not commute are done one after the other. An ansatz of more than 100,000 gates
// is QRACE_UNSUPPORTED.
//
// On success *circuit is a handle to free with qrace_quantum_circuit_free; on failure it is
// null.
//
// cost_operator must be a handle of an observable, and circuit must point to memory a
// pointer can be written to.
QraceStatus qrace_qaoa_ansatz(const struct QraceSparsePauliOp *cost_operator,
                              size_t reps,
                              struct QraceQuantumCircuit **circuit);

// Makes the circuit that adds a number to another: b becomes a + b, and a stays. Its
// inverse subtracts.
//
// The registers are a and b, of num_state_qubits each with the lowest bit first, then
// carry, one qubit that is flipped where the sum is too large for b, and helper, one
// qubit that has to be 0 and is 0 again after. More than 10,000 qubits a number are
// QRACE_UNSUPPORTED.
//
// On success *circuit is a handle to free with qrace_quantum_circuit_free; on failure it is
// null.
//
// circuit must point to memory a pointer can be written to.
QraceStatus qrace_adder(size_t num_state_qubits, struct QraceQuantumCircuit **circuit);

// Makes the circuit that multiplies two numbers: product becomes a * b, and a and b
// stay.
//
// The registers are a and b, of num_state_qubits each with the lowest bit first, then
// product, twice as long, and helper, one qubit. The last two have to be 0, and helper
// is 0 again after. More than 128 qubits a number are QRACE_UNSUPPORTED.
//
// On success *circuit is a handle to free with qrace_quantum_circuit_free; on failure it is
// null.
//
// circuit must point to memory a pointer can be written to.
QraceStatus qrace_multiplier(size_t num_state_qubits, struct QraceQuantumCircuit **circuit);

// Makes the circuit that gives qubits at 0 a state. amplitudes has an amplitude for each
// value of the qubits, as qrace_statevector_get_amplitudes gives them.
//
// The squares of their sizes add up to 1, or they are QRACE_INVALID_INPUT. A state of more
// than 16 qubits is QRACE_UNSUPPORTED.
//
// On success *circuit is a handle to free with qrace_quantum_circuit_free; on failure it is
// null.
//
// amplitudes must point to amplitude_count numbers, and circuit to memory a pointer can
// be written to.
QraceStatus qrace_prepare_state(const struct QraceComplex *amplitudes,
                                size_t amplitude_count,
                                struct QraceQuantumCircuit **circuit);

// Writes to *info what the server said of the backend when it was asked for it.
//
// backend must be a handle of a backend, and info must point to memory a QraceBackendInfo can
// be written to.
QraceStatus qrace_backend_get_info(const struct QraceBackend *backend,
                                   struct QraceBackendInfo *info);

// Asks the server for the gates of the backend and the qubits it couples, as its latest
// calibration has them: what to transpile a circuit to before it is run.
//
// On success *target is a handle to free with qrace_target_free; on failure it is null.
//
// backend must be a handle of a backend, and target must point to memory a pointer can be
// written to.
QraceStatus qrace_backend_get_target(const struct QraceBackend *backend,
                                     struct QraceTarget **target);

// Makes a list of circuits, empty, to be sent as one job.
//
// On success *circuits is a handle to free with qrace_circuits_free; on failure it is null.
//
// circuits must point to memory a pointer can be written to.
QraceStatus qrace_circuits_new(struct QraceCircuits **circuits);

// Adds a copy of a circuit to the end of the list.
//
// circuits must be a handle of a list of circuits that nothing else uses meanwhile, and
// circuit a handle of a circuit.
QraceStatus qrace_circuits_add(struct QraceCircuits *circuits,
                               const struct QraceQuantumCircuit *circuit);

// Makes the options of a job: 1024 shots, of which the bits are sent.
//
// On success *options is a handle to free with qrace_run_options_free; on failure it is null.
//
// options must point to memory a pointer can be written to.
QraceStatus qrace_run_options_new(struct QraceRunOptions **options);

// Sets how many times each circuit is run.
//
// options must be a handle of options that nothing else uses meanwhile.
QraceStatus qrace_run_options_set_shots(struct QraceRunOptions *options, uint64_t shots);

// Sets how far the backend works out what it measures: QRACE_MEAS_CLASSIFIED unless this is
// called.
//
// options must be a handle of options that nothing else uses meanwhile.
QraceStatus qrace_run_options_set_meas_level(struct QraceRunOptions *options,
                                             enum QraceMeasLevel meas_level);

// Sets whether the backend sends the points of each shot, as it does at
// QRACE_MEAS_KERNELED unless this is called, or only their mean, which is all there is at
// QRACE_MEAS_RAW. Bits always come shot by shot.
//
// options must be a handle of options that nothing else uses meanwhile.
QraceStatus qrace_run_options_set_meas_return(struct QraceRunOptions *options,
                                              enum QraceMeasReturnType meas_return);

// Sets the project whose time the job takes, by its id. A token that is for a project says it already,
// and a runner has no projects.
//
// options must be a handle of options that nothing else uses meanwhile, and project_id
// zero-terminated text.
QraceStatus qrace_run_options_set_project_id(struct QraceRunOptions *options,
                                             const char *project_id);

// Sends circuits to be run, as one job, without waiting for it. options may be null for the
// default ones.
//
// Qubit 0 of a circuit is qubit 0 of the backend, which refuses a gate on two qubits that it does
// not couple: a circuit of several qubits is best transpiled to qrace_backend_get_target first.
//
// On success *job is a handle to free with qrace_job_free; on failure it is null.
//
// backend must be a handle of a backend, circuits one of a list of circuits, options null or
// a handle of options, and job must point to memory a pointer can be written to.
QraceStatus qrace_backend_run(const struct QraceBackend *backend,
                              const struct QraceCircuits *circuits,
                              const struct QraceRunOptions *options,
                              struct QraceJob **job);

// Frees a backend. Passing null does nothing.
//
// backend must be null or a handle of a backend that was not freed before.
void qrace_backend_free(struct QraceBackend *backend);

// Frees a list of circuits, and not the circuits it was given. Passing null does nothing.
//
// circuits must be null or a handle of a list of circuits that was not freed before.
void qrace_circuits_free(struct QraceCircuits *circuits);

// Frees the options of a job. Passing null does nothing.
//
// options must be null or a handle of options that was not freed before.
void qrace_run_options_free(struct QraceRunOptions *options);

// Asks the cloud what the backend allows in a booking, and writes it to *rules.
//
// backend must be a handle of a backend, and rules must point to memory a QraceBookingRules
// can be written to.
QraceStatus qrace_backend_get_booking_rules(const struct QraceBackend *backend,
                                            struct QraceBookingRules *rules);

// Asks the cloud for the bookings of the backend that have not ended, by when they start.
//
// On success *bookings is a handle to free with qrace_bookings_free; on failure it is null.
//
// backend must be a handle of a backend, and bookings must point to memory a pointer can be
// written to.
QraceStatus qrace_backend_get_bookings(const struct QraceBackend *backend,
                                       struct QraceBookings **bookings);

// Asks the cloud for those bookings of the backend that are the token's user's own and have not
// ended, by when they start.
//
// On success *bookings is a handle to free with qrace_bookings_free; on failure it is null.
//
// backend must be a handle of a backend, and bookings must point to memory a pointer can be
// written to.
QraceStatus qrace_backend_get_my_bookings(const struct QraceBackend *backend,
                                          struct QraceBookings **bookings);

// Books the backend from starts_at to ends_at, in seconds since 1970, in UTC. Meanwhile it runs
// only the jobs of the token's user. The token must be for no project.
//
// On success *booking_id is the id of the booking, text to free with qrace_free_string; on
// failure it is null.
//
// backend must be a handle of a backend, and booking_id must point to memory a pointer can be
// written to.
QraceStatus qrace_backend_create_booking(const struct QraceBackend *backend,
                                         double starts_at,
                                         double ends_at,
                                         char **booking_id);

// Moves a booking of the backend that has not started to other times, in seconds since 1970, in
// UTC. One that cannot be moved there stays as it is.
//
// backend must be a handle of a backend, and booking_id zero-terminated text.
QraceStatus qrace_backend_change_booking(const struct QraceBackend *backend,
                                         const char *booking_id,
                                         double starts_at,
                                         double ends_at);

// Cancels a booking of the backend that has not started.
//
// backend must be a handle of a backend, and booking_id zero-terminated text.
QraceStatus qrace_backend_cancel_booking(const struct QraceBackend *backend,
                                         const char *booking_id);

// Writes to *count how many bookings there are.
//
// bookings must be a handle of bookings, and count must point to memory a size_t can be
// written to.
QraceStatus qrace_bookings_get_count(const struct QraceBookings *bookings, size_t *count);

// Writes to *booking the booking at index, from 0.
//
// bookings must be a handle of bookings, and booking must point to memory a QraceBooking can
// be written to.
QraceStatus qrace_bookings_get_booking(const struct QraceBookings *bookings,
                                       size_t index,
                                       struct QraceBooking *booking);

// Frees bookings. Passing null does nothing.
//
// bookings must be null or a handle of bookings that was not freed before.
void qrace_bookings_free(struct QraceBookings *bookings);

// Makes a circuit of num_qubits qubits in a register q and num_clbits bits in a register
// c, with the gates of stdgates.inc.
//
// On success *circuit is a handle to free with qrace_quantum_circuit_free; on failure it is
// null. More than 65536 qubits, or as many bits, is QRACE_INVALID_INPUT.
//
// circuit must point to memory a pointer can be written to.
QraceStatus qrace_quantum_circuit_new(size_t num_qubits,
                                      size_t num_clbits,
                                      struct QraceQuantumCircuit **circuit);

// Reads the circuit an OpenQASM 3 program is. All of the program is kept. An OpenQASM 2 program
// is read too, converted first as qrace_convert_qasm2 converts one.
//
// On success *circuit is a handle to free with qrace_quantum_circuit_free; on failure it is
// null.
//
// qasm must be zero-terminated text, and circuit must point to memory a pointer can be
// written to.
QraceStatus qrace_quantum_circuit_from_qasm(const char *qasm, struct QraceQuantumCircuit **circuit);

// Reads the circuit of an OpenQASM 3 program in a file. A file the program includes is read
// from beside it, and its statements are part of the circuit.
//
// path is where the file is, as UTF-8 text. On success *circuit is a handle to free with
// qrace_quantum_circuit_free; on failure it is null. A mistake in an included file is at the
// line and column of the include, and its message names the file and the place in it. A
// program that holds a zero byte, where a text of C ends, is refused.
//
// path must be zero-terminated text, and circuit must point to memory a pointer can be
// written to.
QraceStatus qrace_quantum_circuit_from_qasm_file(const char *path,
                                                 struct QraceQuantumCircuit **circuit);

// Makes a circuit that is the same as another, and apart from it: a change to one is no change
// to the other. One may then be simulated on a thread while the other is added to.
//
// On success *copy is a handle to free with qrace_quantum_circuit_free; on failure it is
// null.
//
// circuit must be a handle of a circuit, and copy must point to memory a pointer can be
// written to.
QraceStatus qrace_quantum_circuit_copy(const struct QraceQuantumCircuit *circuit,
                                       struct QraceQuantumCircuit **copy);

// Adds size qubits under a name. They are numbered after the qubits there are.
//
// circuit must be a handle of a circuit that nothing else is using, and name
// zero-terminated text.
QraceStatus qrace_quantum_circuit_add_quantum_register(struct QraceQuantumCircuit *circuit,
                                                       size_t size,
                                                       const char *name);

// Adds size bits under a name. They are numbered after the bits there are.
//
// circuit must be a handle of a circuit that nothing else is using, and name
// zero-terminated text.
QraceStatus qrace_quantum_circuit_add_classical_register(struct QraceQuantumCircuit *circuit,
                                                         size_t size,
                                                         const char *name);

// Applies a gate by its name: U, a gate of stdgates.inc, or one the program defines. It is
// what the h, cx and rz of a wrapper call.
//
// params are the angles of the gate, in radians, and qubits what it is on, in Qiskit's
// order: controls before targets. rz is ("rz", &phi, 1, &qubit, 1).
//
// circuit must be a handle of a circuit that nothing else is using, name zero-terminated
// text, params an array of param_count doubles and qubits one of qubit_count numbers.
// An array of none may be null.
QraceStatus qrace_quantum_circuit_append(struct QraceQuantumCircuit *circuit,
                                         const char *name,
                                         const double *params,
                                         size_t param_count,
                                         const size_t *qubits,
                                         size_t qubit_count);

// Applies a gate by its name, with angles written as OpenQASM 3 writes them: theta, or
// 2 * theta + pi / 2.
//
// A name in params that the program does not have is a new parameter of the circuit, for
// qrace_quantum_circuit_assign_parameters to give a value.
//
// circuit must be a handle of a circuit that nothing else is using, name zero-terminated
// text, params an array of param_count such texts and qubits one of qubit_count numbers.
// An array of none may be null.
QraceStatus qrace_quantum_circuit_append_expressions(struct QraceQuantumCircuit *circuit,
                                                     const char *name,
                                                     const char *const *params,
                                                     size_t param_count,
                                                     const size_t *qubits,
                                                     size_t qubit_count);

// Measures a qubit into a bit.
//
// circuit must be a handle of a circuit that nothing else is using.
QraceStatus qrace_quantum_circuit_measure(struct QraceQuantumCircuit *circuit,
                                          size_t qubit,
                                          size_t clbit);

// Measures every qubit into a new register of bits, meas, after a barrier.
//
// circuit must be a handle of a circuit that nothing else is using.
QraceStatus qrace_quantum_circuit_measure_all(struct QraceQuantumCircuit *circuit);

// Puts a qubit back to 0.
//
// circuit must be a handle of a circuit that nothing else is using.
QraceStatus qrace_quantum_circuit_reset(struct QraceQuantumCircuit *circuit, size_t qubit);

// Keeps what is before it on these qubits apart from what is after it, in a drawing and when
// gates are merged. With no qubits, qubit_count 0, it is on all of them.
//
// circuit must be a handle of a circuit that nothing else is using, and qubits an array of
// qubit_count numbers, which may be null if there are none.
QraceStatus qrace_quantum_circuit_barrier(struct QraceQuantumCircuit *circuit,
                                          const size_t *qubits,
                                          size_t qubit_count);

// Makes these qubits wait for a duration in a unit: ns, us, ms or s. With no qubits,
// qubit_count 0, all of them wait. A duration below 0, or one that is no number, is refused.
//
// circuit must be a handle of a circuit that nothing else is using, qubits an array of
// qubit_count numbers, which may be null if there are none, and unit zero-terminated text.
QraceStatus qrace_quantum_circuit_delay(struct QraceQuantumCircuit *circuit,
                                        double duration,
                                        const size_t *qubits,
                                        size_t qubit_count,
                                        const char *unit);

// Writes to *num_qubits how many qubits the circuit has.
//
// circuit must be a handle of a circuit, and num_qubits must point to memory a size_t
// can be written to.
QraceStatus qrace_quantum_circuit_num_qubits(const struct QraceQuantumCircuit *circuit,
                                             size_t *num_qubits);

// Writes to *num_clbits how many bits the circuit has.
//
// circuit must be a handle of a circuit, and num_clbits must point to memory a size_t
// can be written to.
QraceStatus qrace_quantum_circuit_num_clbits(const struct QraceQuantumCircuit *circuit,
                                             size_t *num_clbits);

// Writes the circuit as the text of an OpenQASM 3 program.
//
// On success *qasm is text to free with qrace_free_string; on failure it is null.
//
// circuit must be a handle of a circuit, and qasm must point to memory a pointer can be
// written to.
QraceStatus qrace_quantum_circuit_to_qasm(const struct QraceQuantumCircuit *circuit, char **qasm);

// Frees a circuit. Passing null does nothing.
//
// circuit must be null or a handle of a circuit that was not freed before.
void qrace_quantum_circuit_free(struct QraceQuantumCircuit *circuit);

// Makes a circuit with another after it: qubit n of other is qubits[n] of circuit, and
// bit n is clbits[n]. With no qubits given they are the first of circuit, and so with the
// bits.
//
// circuit keeps its program and its parameters. other is written as the instructions it
// comes to, so its parameters need values. On success *composed is a handle to free with
// qrace_quantum_circuit_free; on failure it is null. A circuit that defines a gate of
// stdgates.inc itself is QRACE_UNSUPPORTED, and one with an end is QRACE_INVALID_INPUT.
//
// circuit and other must be handles of circuits, qubits must point to qubit_count numbers
// and clbits to clbit_count, and composed to memory a pointer can be written to.
QraceStatus qrace_quantum_circuit_compose(const struct QraceQuantumCircuit *circuit,
                                          const struct QraceQuantumCircuit *other,
                                          const size_t *qubits,
                                          size_t qubit_count,
                                          const size_t *clbits,
                                          size_t clbit_count,
                                          struct QraceQuantumCircuit **composed);

// Makes the circuit that undoes another: the inverse of each gate, the last first. A circuit that
// measures, resets, sets a bit or has an if or a switch on a bit is QRACE_INVALID_INPUT.
//
// On success *inverse is a handle to free with qrace_quantum_circuit_free; on failure it
// is null.
//
// circuit must be a handle of a circuit, and inverse must point to memory a pointer can be
// written to.
QraceStatus qrace_quantum_circuit_inverse(const struct QraceQuantumCircuit *circuit,
                                          struct QraceQuantumCircuit **inverse);

// Makes the circuit that does what another does where num_ctrl_qubits more qubits are all 1.
// They are its first qubits, in a register control. A circuit that measures, resets, sets a
// bit or has an if or a switch on a bit is QRACE_INVALID_INPUT.
//
// On success *controlled is a handle to free with qrace_quantum_circuit_free; on failure it
// is null.
//
// circuit must be a handle of a circuit, and controlled must point to memory a pointer can be
// written to.
QraceStatus qrace_quantum_circuit_control(const struct QraceQuantumCircuit *circuit,
                                          size_t num_ctrl_qubits,
                                          struct QraceQuantumCircuit **controlled);

// Makes the circuit that does another exponent times, or its inverse if that is below 0. One of
// more than 1,000,000 instructions is QRACE_UNSUPPORTED.
//
// On success *power is a handle to free with qrace_quantum_circuit_free; on failure it
// is null.
//
// circuit must be a handle of a circuit, and power must point to memory a pointer can be
// written to.
QraceStatus qrace_quantum_circuit_power(const struct QraceQuantumCircuit *circuit,
                                        int32_t exponent,
                                        struct QraceQuantumCircuit **power);

// Makes counts of keys from elsewhere, as those a device measured: values[i] is the count of
// keys[i]. They are drawn and asked of an observable as those of a simulation are.
//
// On success *counts is a handle to free with qrace_counts_free; on failure it is null. Keys
// and values that are not as many are QRACE_INVALID_INPUT, and so is a key given twice.
//
// keys must point to key_count pointers to zero-terminated text, values to value_count
// numbers, and counts to memory a pointer can be written to.
QraceStatus qrace_counts_from_list(const char *const *keys,
                                   size_t key_count,
                                   const uint64_t *values,
                                   size_t value_count,
                                   struct QraceCounts **counts);

// Writes to *count how many keys the counts have: how many values of the bits were
// measured, or how many operations of different names a circuit has.
//
// counts must be a handle of counts, and count must point to memory a size_t can be
// written to.
QraceStatus qrace_counts_get_count(const struct QraceCounts *counts, size_t *count);

// Writes to *entry the key at index, from 0, and its count. The keys are in their order
// as text: 00 before 01.
//
// counts must be a handle of counts, and entry must point to memory a QraceCount can be
// written to.
QraceStatus qrace_counts_get(const struct QraceCounts *counts,
                             size_t index,
                             struct QraceCount *entry);

// Frees counts. Passing null does nothing.
//
// counts must be null or a handle of counts that was not freed before.
void qrace_counts_free(struct QraceCounts *counts);

// Waits until the job has ended, and gets all that it measured: also at QRACE_MEAS_CLASSIFIED,
// the points that the bits were worked out from.
//
// On success *data is a handle to free with qrace_job_data_free; on failure it is null.
//
// job must be a handle of a job, and data must point to memory a pointer can be written to.
QraceStatus qrace_job_get_data(const struct QraceJob *job, struct QraceJobData **data);

// Waits until the job has ended, and saves the file of all that it measured, over any file at
// path. It is a .npz file, which qrace_job_data_read reads, and so does numpy.
//
// job must be a handle of a job, and path zero-terminated text.
QraceStatus qrace_job_save_data(const struct QraceJob *job, const char *path);

// Reads a file that qrace_job_save_data wrote.
//
// On success *data is a handle to free with qrace_job_data_free; on failure it is null.
//
// path must be zero-terminated text, and data must point to memory a pointer can be written
// to.
QraceStatus qrace_job_data_read(const char *path, struct QraceJobData **data);

// Writes to *info how the job was measured.
//
// data must be a handle of the data of a job, and info must point to memory a
// QraceJobDataInfo can be written to.
QraceStatus qrace_job_data_get_info(const struct QraceJobData *data, struct QraceJobDataInfo *info);

// Writes to *measurement what the measurement at index, from 0, was of. Those of the first
// circuit come first, in the order they were made.
//
// data must be a handle of the data of a job, and measurement must point to memory a
// QraceMeasurement can be written to.
QraceStatus qrace_job_data_get_measurement(const struct QraceJobData *data,
                                           size_t index,
                                           struct QraceMeasurement *measurement);

// Gives the points of the measurement at index, from 0: one for each shot, or only their mean;
// at QRACE_MEAS_RAW, the signal at each nanosecond.
//
// *points is an array of the data's, of *point_count points: do not free it. It is valid until
// the data are freed.
//
// data must be a handle of the data of a job, and points and point_count must point to
// memory a pointer and a size_t can be written to.
QraceStatus qrace_job_data_get_points(const struct QraceJobData *data,
                                      size_t index,
                                      const struct QraceComplex **points,
                                      size_t *point_count);

// Frees the data of a job. Passing null does nothing.
//
// data must be null or a handle of the data of a job that was not freed before.
void qrace_job_data_free(struct QraceJobData *data);

// Makes the options a drawing has unless told otherwise: lines of at most 80 characters.
//
// On success *options is a handle to free with qrace_draw_options_free; on failure it is
// null.
//
// options must point to memory a pointer can be written to.
QraceStatus qrace_draw_options_new(struct QraceDrawOptions **options);

// Sets the most characters a line has: a longer drawing goes on below, marked with » and
// «. A fold of -1 is for lines as long as the circuit.
//
// options must be a handle of draw options that nothing else is using.
QraceStatus qrace_draw_options_set_fold(struct QraceDrawOptions *options, int32_t fold);

// Draws a circuit as text for a terminal, as Qiskit draws one: a line a qubit, a double line
// a register of bits. Each line ends with a line break.
//
// options is null, or how to draw it. On success *drawing is text to free with
// qrace_free_string; on failure it is null. An if on what is measured is drawn
// with both its sides.
//
// circuit must be a handle of a circuit, options null or a handle of draw options, and
// drawing must point to memory a pointer can be written to.
QraceStatus qrace_draw(const struct QraceQuantumCircuit *circuit,
                       const struct QraceDrawOptions *options,
                       char **drawing);

// Frees draw options. Passing null does nothing.
//
// options must be null or a handle of draw options that was not freed before.
void qrace_draw_options_free(struct QraceDrawOptions *options);

// The message of the last failure on the calling thread, or an empty string if it has had
// none: the kind of the failure, its line and column if it is in a program, and what is wrong.
//
// The library owns the string: do not free it. It is valid until the next call of the calling
// thread that fails. Never null.
const char *qrace_last_error_message(void);

// The line of the program that the last failure on the calling thread is in, from 1, or 0 if
// the failure is not at a place in a program.
uint32_t qrace_last_error_line(void);

// The column of the program that the last failure on the calling thread is at, from 1 and in
// characters, or 0 as qrace_last_error_line is.
uint32_t qrace_last_error_column(void);

// Works out how fast the value of an observable that a circuit is expected to measure grows with
// each of its parameters, where the parameter names[i] has the value values[i]. Every
// parameter is given one.
//
// The circuit is one that qrace_get_statevector takes, whose gates change smoothly with its
// parameters: any other is QRACE_INVALID_INPUT. It is run once forward and once back, whatever
// the number of its parameters. On success *gradient is a handle to free with
// qrace_gradient_free; on failure it is null.
//
// circuit must be a handle of a circuit, names must point to name_count pointers to
// zero-terminated text, values to value_count doubles, observable must be a handle of an
// observable, and gradient must point to memory a pointer can be written to.
QraceStatus qrace_get_gradient(const struct QraceQuantumCircuit *circuit,
                               const char *const *names,
                               size_t name_count,
                               const double *values,
                               size_t value_count,
                               const struct QraceSparsePauliOp *observable,
                               struct QraceGradient **gradient);

// Writes to *values the numbers of a gradient, in the order of the circuit's parameters, and to
// *value_count how many there are. The array is the gradient's, and valid until the gradient is
// freed. On a failure neither is written.
//
// gradient must be a handle of a gradient, values must point to memory a pointer can be
// written to, and value_count to memory a size_t can be written to.
QraceStatus qrace_gradient_get_values(const struct QraceGradient *gradient,
                                      const double **values,
                                      size_t *value_count);

// Frees a gradient. Passing null does nothing.
//
// gradient must be null or a handle of a gradient that was not freed before.
void qrace_gradient_free(struct QraceGradient *gradient);

// Gives the instructions a circuit comes to: its loops are run, its definitions are opened down to
// the gates of stdgates.inc, and its angles are worked out.
//
// On success *instructions is a handle to free with qrace_instructions_free; on failure it is
// null. A circuit with parameters that have no value is QRACE_INVALID_INPUT, and one that decides
// anything but an if or a switch by what it measures is QRACE_UNSUPPORTED.
//
// circuit must be a handle of a circuit, and instructions must point to memory a pointer can be
// written to.
QraceStatus qrace_quantum_circuit_get_instructions(const struct QraceQuantumCircuit *circuit,
                                                   struct QraceInstructions **instructions);

// Writes to *count how many instructions there are.
//
// instructions must be a handle of instructions, and count must point to memory a size_t can
// be written to.
QraceStatus qrace_instructions_get_count(const struct QraceInstructions *instructions,
                                         size_t *count);

// Writes to *name what the instruction at index is called: the name of a gate, or gphase,
// measure, reset, barrier, delay, set_bit or if_else.
//
// It is zero-terminated text the instructions own, valid until they are freed.
//
// instructions must be a handle of instructions, and name must point to memory a pointer can be
// written to.
QraceStatus qrace_instructions_get_name(const struct QraceInstructions *instructions,
                                        size_t index,
                                        const char **name);

// Writes to *params the numbers of the instruction at index, and to *param_count how many
// there are: the angles of a gate or a phase in radians, the seconds of a delay, or the 0 or 1 that
// set_bit gives a bit.
//
// The array is the instructions', valid until they are freed.
//
// instructions must be a handle of instructions, params must point to memory a pointer can be
// written to, and param_count to memory a size_t can be written to.
QraceStatus qrace_instructions_get_params(const struct QraceInstructions *instructions,
                                          size_t index,
                                          const double **params,
                                          size_t *param_count);

// Writes to *qubits the qubits that the instruction at index is on, and to *qubit_count how
// many there are. The controls of a gate come first, and one of an if_else may come twice.
//
// The array is the instructions', valid until they are freed.
//
// instructions must be a handle of instructions, qubits must point to memory a pointer can be
// written to, and qubit_count to memory a size_t can be written to.
QraceStatus qrace_instructions_get_qubits(const struct QraceInstructions *instructions,
                                          size_t index,
                                          const size_t **qubits,
                                          size_t *qubit_count);

// Writes to *clbits the bits that the instruction at index writes, and to *clbit_count how
// many there are. Those an if_else reads come before them, and one may come twice.
//
// The array is the instructions', valid until they are freed.
//
// instructions must be a handle of instructions, clbits must point to memory a pointer can be
// written to, and clbit_count to memory a size_t can be written to.
QraceStatus qrace_instructions_get_clbits(const struct QraceInstructions *instructions,
                                          size_t index,
                                          const size_t **clbits,
                                          size_t *clbit_count);

// Writes to *clbits the bits that the if_else at index is decided by, and to *clbit_count
// how many there are: none for any other instruction.
//
// The array is the instructions', valid until they are freed.
//
// instructions must be a handle of instructions, clbits must point to memory a pointer can be
// written to, and clbit_count to memory a size_t can be written to.
QraceStatus qrace_instructions_get_condition_clbits(const struct QraceInstructions *instructions,
                                                    size_t index,
                                                    const size_t **clbits,
                                                    size_t *clbit_count);

// Writes to *values the numbers for which the if_else at index does its first block, and to
// *value_count how many there are. The first of the bits that decide is the lowest bit of a
// number. For any other number the else is done.
//
// The array is the instructions', valid until they are freed.
//
// instructions must be a handle of instructions, values must point to memory a pointer can be
// written to, and value_count to memory a size_t can be written to.
QraceStatus qrace_instructions_get_condition_values(const struct QraceInstructions *instructions,
                                                    size_t index,
                                                    const uint64_t **values,
                                                    size_t *value_count);

// Gives what the if_else at index does if its condition holds: no instructions for one that is
// no if_else.
//
// On success *block is a handle of its own, to free with qrace_instructions_free; on failure it
// is null.
//
// instructions must be a handle of instructions, and block must point to memory a pointer can be
// written to.
QraceStatus qrace_instructions_get_if_block(const struct QraceInstructions *instructions,
                                            size_t index,
                                            struct QraceInstructions **block);

// Gives what the if_else at index does if its condition does not hold: no instructions for one
// without an else, or for one that is no if_else.
//
// On success *block is a handle of its own, to free with qrace_instructions_free; on failure it
// is null.
//
// instructions must be a handle of instructions, and block must point to memory a pointer can be
// written to.
QraceStatus qrace_instructions_get_else_block(const struct QraceInstructions *instructions,
                                              size_t index,
                                              struct QraceInstructions **block);

// Frees instructions. Passing null does nothing.
//
// instructions must be null or a handle of instructions that was not freed before.
void qrace_instructions_free(struct QraceInstructions *instructions);

// Writes to *job_id the id that the server knows the job by, for qrace_provider_get_job.
//
// It is zero-terminated text the job owns: do not free it. It is valid until the job is freed.
//
// job must be a handle of a job, and job_id must point to memory a pointer can be written to.
QraceStatus qrace_job_get_id(const struct QraceJob *job, const char **job_id);

// Asks the server how far the job is, and writes it to *job_status.
//
// job must be a handle of a job, and job_status must point to memory a QraceJobStatus can be
// written to.
QraceStatus qrace_job_get_status(const struct QraceJob *job, enum QraceJobStatus *job_status);

// Waits until the job has ended, or for timeout seconds, and writes to *job_status how far it
// is then. A job that has not ended is no failure: it may be waited for again.
//
// job must be a handle of a job, and job_status must point to memory a QraceJobStatus can be
// written to.
QraceStatus qrace_job_wait(const struct QraceJob *job,
                           double timeout,
                           enum QraceJobStatus *job_status);

// Waits until the job has ended, and gives what its circuits measured. A job that failed or was
// cancelled is refused with the reason.
//
// On success *result is a handle to free with qrace_job_result_free; on failure it is null.
//
// job must be a handle of a job, and result must point to memory a pointer can be written to.
QraceStatus qrace_job_get_result(const struct QraceJob *job, struct QraceJobResult **result);

// Asks the backend to cancel the job.
//
// job must be a handle of a job.
QraceStatus qrace_job_cancel(const struct QraceJob *job);

// Writes to *count how many circuits the job had.
//
// result must be a handle of the result of a job, and count must point to memory a size_t
// can be written to.
QraceStatus qrace_job_result_get_circuit_count(const struct QraceJobResult *result, size_t *count);

// Gives how many shots gave each value of the bits of the circuit at index, from 0. There are
// counts at QRACE_MEAS_CLASSIFIED only.
//
// On success *counts is a handle to free with qrace_counts_free; on failure it is null.
//
// result must be a handle of the result of a job, and counts must point to memory a pointer
// can be written to.
QraceStatus qrace_job_result_get_counts(const struct QraceJobResult *result,
                                        size_t index,
                                        struct QraceCounts **counts);

// Gives the value of the bits of each shot of the circuit at index, from 0, as a line of text
// for each, in the order the shots were run. They are at QRACE_MEAS_CLASSIFIED only.
//
// On success *memory is text to free with qrace_free_string; on failure it is null.
//
// result must be a handle of the result of a job, and memory must point to memory a pointer
// can be written to.
QraceStatus qrace_job_result_get_memory(const struct QraceJobResult *result,
                                        size_t index,
                                        char **memory);

// Writes to *count how many bits of the circuit at index, from 0, have points: those that it
// measured. There are points at QRACE_MEAS_KERNELED and at QRACE_MEAS_RAW only.
//
// result must be a handle of the result of a job, and count must point to memory a size_t
// can be written to.
QraceStatus qrace_job_result_get_measured_bit_count(const struct QraceJobResult *result,
                                                    size_t index,
                                                    size_t *count);

// Gives the points of a measured bit of the circuit at index, both from 0, the lowest bit first:
// at QRACE_MEAS_KERNELED a point for each shot, or only their mean; at QRACE_MEAS_RAW the
// signal at each nanosecond.
//
// *points is an array of the result's, of *point_count points: do not free it. It is valid
// until the result is freed.
//
// result must be a handle of the result of a job, and points and point_count must point to
// memory a pointer and a size_t can be written to.
QraceStatus qrace_job_result_get_points(const struct QraceJobResult *result,
                                        size_t index,
                                        size_t measured_bit,
                                        const struct QraceComplex **points,
                                        size_t *point_count);

// Writes to *meas_level how far the backend worked out what it measured.
//
// result must be a handle of the result of a job, and meas_level must point to memory a
// QraceMeasLevel can be written to.
QraceStatus qrace_job_result_get_meas_level(const struct QraceJobResult *result,
                                            enum QraceMeasLevel *meas_level);

// Writes to *shots how many times each circuit was run.
//
// result must be a handle of the result of a job, and shots must point to memory a uint64_t
// can be written to.
QraceStatus qrace_job_result_get_shots(const struct QraceJobResult *result, uint64_t *shots);

// Frees a job, which goes on running. Passing null does nothing.
//
// job must be null or a handle of a job that was not freed before.
void qrace_job_free(struct QraceJob *job);

// Frees the result of a job. Passing null does nothing.
//
// result must be null or a handle of the result of a job that was not freed before.
void qrace_job_result_free(struct QraceJobResult *result);

// Makes the options a LaTeX drawing has unless told otherwise: rows of at most 25 columns.
//
// On success *options is a handle to free with qrace_latex_options_free; on failure it is
// null.
//
// options must point to memory a pointer can be written to.
QraceStatus qrace_latex_options_new(struct QraceLatexOptions **options);

// Sets the most columns of the circuit a row has: a longer drawing goes on in a row below,
// marked with …. A fold of -1 is for one row as long as the circuit.
//
// options must be a handle of LaTeX options that nothing else is using.
QraceStatus qrace_latex_options_set_fold(struct QraceLatexOptions *options, int32_t fold);

// Draws a circuit as the text of a LaTeX file, for a paper, with in each column what qrace_draw
// has in it. It uses the package quantikz, of version 1 or later.
//
// options is null, or how to draw it. On success *latex is text to free with
// qrace_free_string; on failure it is null. An if on what is measured is drawn with both its
// sides.
//
// circuit must be a handle of a circuit, options null or a handle of LaTeX options, and
// latex must point to memory a pointer can be written to.
QraceStatus qrace_draw_latex(const struct QraceQuantumCircuit *circuit,
                             const struct QraceLatexOptions *options,
                             char **latex);

// Frees LaTeX options. Passing null does nothing.
//
// options must be null or a handle of LaTeX options that was not freed before.
void qrace_latex_options_free(struct QraceLatexOptions *options);

// Makes measured bits with no bit in them.
//
// On success *measured is a handle to free with qrace_measured_bits_free; on failure it
// is null.
//
// measured must point to memory a pointer can be written to.
QraceStatus qrace_measured_bits_new(struct QraceMeasuredBits **measured);

// Sets what a bit was measured as: under its name, c[0], a 0 or a 1 for every measurement into
// it, shot by shot, as qrace-control gives it. The bits take a copy.
//
// measured must be a handle of measured bits that nothing else is using, name zero-terminated
// text, and values must point to value_count numbers.
QraceStatus qrace_measured_bits_set(struct QraceMeasuredBits *measured,
                                    const char *name,
                                    const double *values,
                                    size_t value_count);

// Counts what the bits of a circuit were at the end of each shot, under the keys a simulation
// counts them under. The circuit is the one that ran: that of a fitted circuit.
//
// On success *counts is a handle to free with qrace_counts_free; on failure it is null. A bit
// that is measured into and has no values, or not as many as the others, is
// QRACE_INVALID_INPUT. A circuit that measures into a bit, or sets one, in an if on what it
// measures is QRACE_UNSUPPORTED.
//
// circuit must be a handle of a circuit, measured one of measured bits, and counts must
// point to memory a pointer can be written to.
QraceStatus qrace_get_counts_of_shots(const struct QraceQuantumCircuit *circuit,
                                      const struct QraceMeasuredBits *measured,
                                      struct QraceCounts **counts);

// Frees measured bits. Passing null does nothing.
//
// measured must be null or a handle of measured bits that was not freed before.
void qrace_measured_bits_free(struct QraceMeasuredBits *measured);

// Makes a noise model without noise, to set the noise of.
//
// On success *noise is a handle to free with qrace_noise_model_free; on failure it is null.
//
// noise must point to memory a pointer can be written to.
QraceStatus qrace_noise_model_new(struct QraceNoiseModel **noise);

// Sets the chance that a gate flips a qubit it is on: an X after it.
//
// noise must be a handle of a noise model that nothing else is using.
QraceStatus qrace_noise_model_set_bit_flip(struct QraceNoiseModel *noise, double chance);

// Sets the chance that a gate flips the phase of a qubit it is on: a Z after it.
//
// noise must be a handle of a noise model that nothing else is using.
QraceStatus qrace_noise_model_set_phase_flip(struct QraceNoiseModel *noise, double chance);

// Sets the chance that a gate on one qubit is followed by an X, a Y or a Z, each as likely.
//
// noise must be a handle of a noise model that nothing else is using.
QraceStatus qrace_noise_model_set_depolarizing(struct QraceNoiseModel *noise, double chance);

// Sets the same chance as qrace_noise_model_set_depolarizing for a gate on two qubits or more,
// for each of its qubits.
//
// noise must be a handle of a noise model that nothing else is using.
QraceStatus qrace_noise_model_set_depolarizing_two_qubit(struct QraceNoiseModel *noise,
                                                         double chance);

// Sets the chance that a gate on two qubits is followed by an error on the pair: an X, a Y, a Z or
// nothing on each, and not nothing on both. Each of these 15 is as likely.
//
// noise must be a handle of a noise model that nothing else is using.
QraceStatus qrace_noise_model_set_depolarizing_pair(struct QraceNoiseModel *noise, double chance);

// Sets the chance that a qubit at 0 is read as 1.
//
// noise must be a handle of a noise model that nothing else is using.
QraceStatus qrace_noise_model_set_readout_0_as_1(struct QraceNoiseModel *noise, double chance);

// Sets the chance that a qubit at 1 is read as 0.
//
// noise must be a handle of a noise model that nothing else is using.
QraceStatus qrace_noise_model_set_readout_1_as_0(struct QraceNoiseModel *noise, double chance);

// Sets how a qubit loses its state as time passes, during a delay and during each gate. All
// three times are in seconds.
//
// t1 is how long a qubit at 1 takes to have fallen to 0 with a chance of 63%, t2 how long
// the phase between 0 and 1 takes to fade to 37%, at most twice t1, and gate_seconds how
// long a gate lasts, 0 for gates that take no time. A qubit keeps its state unless this is set.
//
// noise must be a handle of a noise model that nothing else is using.
QraceStatus qrace_noise_model_set_relaxation(struct QraceNoiseModel *noise,
                                             double t1,
                                             double t2,
                                             double gate_seconds);

// Gives some gates or qubits noise of their own, in place of that of the model. Of several that fit,
// the one added last counts.
//
// gate is the name of the gates it is for, such as cx, or null for every gate and for qubits
// that wait or are read. It is for every qubit if qubit_count is 0, for that qubit if it is 1, and
// for the gates on exactly those qubits if it is more. The model takes a copy of local, which has
// no local noise of its own.
//
// noise must be a handle of a noise model that nothing else is using, and local a handle of
// another. gate must be null or zero-terminated text, and qubits must point to qubit_count
// numbers.
QraceStatus qrace_noise_model_add_local(struct QraceNoiseModel *noise,
                                        const char *gate,
                                        const size_t *qubits,
                                        size_t qubit_count,
                                        const struct QraceNoiseModel *local);

// Frees a noise model. Passing null does nothing.
//
// noise must be null or a handle of a noise model that was not freed before.
void qrace_noise_model_free(struct QraceNoiseModel *noise);

// Makes the sum of some Pauli strings: labels[i] is multiplied by coefficients[i].
//
// The strings are as long as one another, of 1 to 10,000 letters. On success *observable is a
// handle to free with qrace_sparse_pauli_op_free; on failure it is null.
//
// labels must point to label_count pointers to zero-terminated text, coefficients to
// coefficient_count doubles, and observable to memory a pointer can be written to.
QraceStatus qrace_sparse_pauli_op_from_list(const char *const *labels,
                                            size_t label_count,
                                            const double *coefficients,
                                            size_t coefficient_count,
                                            struct QraceSparsePauliOp **observable);

// Makes an observable that is the same as another, and apart from it: a gradient or an
// expectation value may be worked out with one on a thread while the other is used, or freed.
//
// On success *copy is a handle to free with qrace_sparse_pauli_op_free; on failure it is null.
//
// observable must be a handle of an observable, and copy must point to memory a pointer can
// be written to.
QraceStatus qrace_sparse_pauli_op_copy(const struct QraceSparsePauliOp *observable,
                                       struct QraceSparsePauliOp **copy);

// Writes to *num_qubits how many qubits the observable is on: how many letters each of its
// strings has.
//
// observable must be a handle of an observable, and num_qubits must point to memory a
// size_t can be written to.
QraceStatus qrace_sparse_pauli_op_num_qubits(const struct QraceSparsePauliOp *observable,
                                             size_t *num_qubits);

// Writes to *count how many Pauli strings the observable is the sum of.
//
// observable must be a handle of an observable, and count must point to memory a size_t
// can be written to.
QraceStatus qrace_sparse_pauli_op_get_term_count(const struct QraceSparsePauliOp *observable,
                                                 size_t *count);

// Writes to *term the Pauli string at index, from 0, and its number. They are in the order
// they were given in.
//
// observable must be a handle of an observable, and term must point to memory a
// QracePauliTerm can be written to.
QraceStatus qrace_sparse_pauli_op_get_term(const struct QraceSparsePauliOp *observable,
                                           size_t index,
                                           struct QracePauliTerm *term);

// Frees an observable. Passing null does nothing.
//
// observable must be null or a handle of an observable that was not freed before.
void qrace_sparse_pauli_op_free(struct QraceSparsePauliOp *observable);

// Writes to *value what a state is expected to measure of an observable: its mean over many
// shots. An observable that is not on as many qubits as the state is QRACE_INVALID_INPUT.
//
// statevector must be a handle of a state, observable a handle of an observable, and
// value must point to memory a double can be written to.
QraceStatus qrace_statevector_expectation_value(const struct QraceStatevector *statevector,
                                                const struct QraceSparsePauliOp *observable,
                                                double *value);

// Writes to *value what an observable is expected to measure of the state a circuit leaves: its
// mean over many shots, exactly.
//
// The circuit is one that qrace_get_statevector takes, or one of Clifford gates alone, as h, s
// and cx are, on up to 10,000 qubits. The observable is on every qubit of the circuit.
//
// circuit must be a handle of a circuit, observable a handle of an observable, and value
// must point to memory a double can be written to.
QraceStatus qrace_get_expectation_value(const struct QraceQuantumCircuit *circuit,
                                        const struct QraceSparsePauliOp *observable,
                                        double *value);

// Writes to *value what an observable is expected to measure of the state a circuit leaves on the
// noisy qubits of the options: the mean of what each of their shots leaves, which is as close as
// they are many.
//
// options is null, or what is asked of the run. The circuit may measure and reset as it goes, and
// what it leaves is then the state after that. The observable is on every qubit of the circuit.
//
// circuit must be a handle of a circuit, observable a handle of an observable, options null
// or a handle of simulation options, and value must point to memory a double can be written to.
QraceStatus qrace_estimate_expectation_value(const struct QraceQuantumCircuit *circuit,
                                             const struct QraceSparsePauliOp *observable,
                                             const struct QraceSimulationOptions *options,
                                             double *value);

// Writes to *value the mean of an observable over the shots that were counted.
//
// The observable is of I and Z only, since a count says what each qubit was and nothing of
// its phase: one with an X or a Y is QRACE_INVALID_INPUT. The last character of a key is
// the bit of qubit 0, so qubit i is to be measured into bit i.
//
// counts must be a handle of counts, observable a handle of an observable, and value
// must point to memory a double can be written to.
QraceStatus qrace_get_expectation_value_of_counts(const struct QraceCounts *counts,
                                                  const struct QraceSparsePauliOp *observable,
                                                  double *value);

// Writes to *count how many parameters the circuit has: the inputs of its program that are
// yet to be given a value, as input float theta;.
//
// circuit must be a handle of a circuit, and count must point to memory a size_t can be
// written to.
QraceStatus qrace_quantum_circuit_get_parameter_count(const struct QraceQuantumCircuit *circuit,
                                                      size_t *count);

// Writes to *name the name of the parameter at index, from 0. The parameters are in the
// order the program declares them.
//
// The name is zero-terminated text the circuit owns: do not free it. It is valid until the
// circuit is freed.
//
// circuit must be a handle of a circuit, and name must point to memory a pointer can be
// written to.
QraceStatus qrace_quantum_circuit_get_parameter(const struct QraceQuantumCircuit *circuit,
                                                size_t index,
                                                const char **name);

// Makes the circuit with parameters given values: values[i] is for the parameter
// names[i]. The parameters it is not given stay parameters, and circuit is not changed.
//
// An integer is given as a whole number, and a bool or a bit as 0 or 1. On success
// *assigned is a handle to free with qrace_quantum_circuit_free; on failure it is null. A
// name that is no parameter of the circuit is QRACE_INVALID_INPUT, and so are names and values
// that are not as many.
//
// circuit must be a handle of a circuit, names must point to name_count pointers to
// zero-terminated text, values to value_count doubles, and assigned to memory a pointer
// can be written to.
QraceStatus qrace_quantum_circuit_assign_parameters(const struct QraceQuantumCircuit *circuit,
                                                    const char *const *names,
                                                    size_t name_count,
                                                    const double *values,
                                                    size_t value_count,
                                                    struct QraceQuantumCircuit **assigned);

// Asks the cloud for the projects of the token's user, by name. The token must be for no project.
//
// On success *projects is a handle to free with qrace_projects_free; on failure it is null.
//
// provider must be a handle of a provider, and projects must point to memory a pointer can be
// written to.
QraceStatus qrace_provider_get_projects(const struct QraceProvider *provider,
                                        struct QraceProjects **projects);

// Asks the cloud for what the token's user asked for, the newest first, with the answers. The token
// must be for no project.
//
// On success *requests is a handle to free with qrace_requests_free; on failure it is null.
//
// provider must be a handle of a provider, and requests must point to memory a pointer can be
// written to.
QraceStatus qrace_provider_get_requests(const struct QraceProvider *provider,
                                        struct QraceRequests **requests);

// Asks the administrators of the cloud for qpu_seconds more for a project, for a reason that they
// read. Their answer is in qrace_provider_get_requests, once they have decided. The token must be
// for no project.
//
// On success *request_id is the id of the request, text to free with qrace_free_string; on
// failure it is null.
//
// provider must be a handle of a provider, project_id and reason zero-terminated text, and
// request_id must point to memory a pointer can be written to.
QraceStatus qrace_provider_create_time_request(const struct QraceProvider *provider,
                                               const char *project_id,
                                               double qpu_seconds,
                                               const char *reason,
                                               char **request_id);

// Writes to *count how many projects there are.
//
// projects must be a handle of projects, and count must point to memory a size_t can be
// written to.
QraceStatus qrace_projects_get_count(const struct QraceProjects *projects, size_t *count);

// Writes to *project the project at index, from 0.
//
// projects must be a handle of projects, and project must point to memory a QraceProject can
// be written to.
QraceStatus qrace_projects_get_project(const struct QraceProjects *projects,
                                       size_t index,
                                       struct QraceProject *project);

// Writes to *count how many requests there are.
//
// requests must be a handle of requests, and count must point to memory a size_t can be
// written to.
QraceStatus qrace_requests_get_count(const struct QraceRequests *requests, size_t *count);

// Writes to *request the request at index, from 0.
//
// requests must be a handle of requests, and request must point to memory a QraceRequest can
// be written to.
QraceStatus qrace_requests_get_request(const struct QraceRequests *requests,
                                       size_t index,
                                       struct QraceRequest *request);

// Frees projects. Passing null does nothing.
//
// projects must be null or a handle of projects that was not freed before.
void qrace_projects_free(struct QraceProjects *projects);

// Frees requests. Passing null does nothing.
//
// requests must be null or a handle of requests that was not freed before.
void qrace_requests_free(struct QraceRequests *requests);

// Makes a provider of the cloud at url, such as https://cloud.example.com/api/v1. token is one
// that its page Tokens gave. Nothing is sent yet.
//
// On success *provider is a handle to free with qrace_provider_free; on failure it is null.
//
// url and token must be zero-terminated text, and provider must point to memory a pointer can be written to.
QraceStatus qrace_provider_new(const char *url,
                               const char *token,
                               struct QraceProvider **provider);

// Makes a provider of the runner at url, such as http://192.168.1.20:8010, with no cloud in
// between. The admin of the runner must have registered the public key of client; key_file
// is the path of the PEM file of its private key: RSA, of 3072 to 4096 bits, without a password,
// that not every user of this computer can read. The key signs each request and is never sent.
// Nothing is sent yet.
//
// On success *provider is a handle to free with qrace_provider_free; on failure it is null.
//
// url, client and key_file must be zero-terminated text, and provider must point to memory
// a pointer can be written to.
QraceStatus qrace_provider_new_with_key(const char *url,
                                        const char *client,
                                        const char *key_file,
                                        struct QraceProvider **provider);

// Gives the same runner as a provider for one of the client's own users: the jobs that it sends and
// finds are that user's alone. It is for a program that sends jobs for others, as a server does.
// provider must have been made with a key.
//
// On success *user_provider is a handle to free with qrace_provider_free; on failure it is null.
//
// provider must be a handle of a provider, user zero-terminated text, and user_provider must
// point to memory a pointer can be written to.
QraceStatus qrace_provider_get_for_user(const struct QraceProvider *provider,
                                        const char *user,
                                        struct QraceProvider **user_provider);

// Asks the server for the quantum computers it knows, those that are offline too.
//
// On success *backends is a handle to free with qrace_backends_free; on failure it is null.
//
// provider must be a handle of a provider, and backends must point to memory a pointer can be
// written to.
QraceStatus qrace_provider_get_backends(const struct QraceProvider *provider,
                                        struct QraceBackends **backends);

// Asks the server for the quantum computer of a name.
//
// On success *backend is a handle to free with qrace_backend_free; on failure it is null.
//
// provider must be a handle of a provider, name zero-terminated text, and backend must point
// to memory a pointer can be written to.
QraceStatus qrace_provider_get_backend(const struct QraceProvider *provider,
                                       const char *name,
                                       struct QraceBackend **backend);

// Asks the server for a job that was sent before, by its id, from this program or another. The
// bits of its counts are in one register, as the server does not know the names of others.
//
// On success *job is a handle to free with qrace_job_free; on failure it is null.
//
// provider must be a handle of a provider, job_id zero-terminated text, and job must point
// to memory a pointer can be written to.
QraceStatus qrace_provider_get_job(const struct QraceProvider *provider,
                                   const char *job_id,
                                   struct QraceJob **job);

// Writes to *count how many backends there are.
//
// backends must be a handle of backends, and count must point to memory a size_t can be
// written to.
QraceStatus qrace_backends_get_count(const struct QraceBackends *backends, size_t *count);

// Gives the backend at index, from 0, as a handle of its own.
//
// On success *backend is a handle to free with qrace_backend_free; on failure it is null.
//
// backends must be a handle of backends, and backend must point to memory a pointer can be
// written to.
QraceStatus qrace_backends_get_backend(const struct QraceBackends *backends,
                                       size_t index,
                                       struct QraceBackend **backend);

// Frees a provider. What it gave stays as it is. Passing null does nothing.
//
// provider must be null or a handle of a provider that was not freed before.
void qrace_provider_free(struct QraceProvider *provider);

// Frees backends. Passing null does nothing.
//
// backends must be null or a handle of backends that was not freed before.
void qrace_backends_free(struct QraceBackends *backends);

// Writes a program the one way the library writes OpenQASM 3: a statement a line, blocks
// indented by four spaces. Comments are kept. An OpenQASM 2 program is written as
// OpenQASM 3.
//
// On success *formatted is text to free with qrace_free_string; on failure it is null.
//
// qasm must be zero-terminated text, and formatted must point to memory a pointer can be
// written to.
QraceStatus qrace_format_qasm(const char *qasm, char **formatted);

// Writes an OpenQASM 2 program as OpenQASM 3, each statement on the line it was on: the version
// becomes 3.0, and qelib1.inc becomes stdgates.inc with definitions of the gates that file
// lacks and the program uses.
//
// On success *converted is text to free with qrace_free_string; on failure it is null. A
// program that does not say it is OpenQASM 2 is QRACE_INVALID_INPUT, and one with an opaque
// gate QRACE_UNSUPPORTED.
//
// qasm must be zero-terminated text, and converted must point to memory a pointer can be
// written to.
QraceStatus qrace_convert_qasm2(const char *qasm, char **converted);

// Writes to *count how many quantum registers the circuit has.
//
// circuit must be a handle of a circuit, and count must point to memory a size_t can be
// written to.
QraceStatus qrace_quantum_circuit_get_qreg_count(const struct QraceQuantumCircuit *circuit,
                                                 size_t *count);

// Writes to *qreg the quantum register at index, from 0. The registers are in the order
// of their qubits: those of a program that names hardware qubits come first, $0 and up.
//
// circuit must be a handle of a circuit, and qreg must point to memory a QraceRegister
// can be written to.
QraceStatus qrace_quantum_circuit_get_qreg(const struct QraceQuantumCircuit *circuit,
                                           size_t index,
                                           struct QraceRegister *qreg);

// Writes to *count how many classical registers the circuit has.
//
// circuit must be a handle of a circuit, and count must point to memory a size_t can be
// written to.
QraceStatus qrace_quantum_circuit_get_creg_count(const struct QraceQuantumCircuit *circuit,
                                                 size_t *count);

// Writes to *creg the classical register at index, from 0. The registers are in the order
// of their bits.
//
// circuit must be a handle of a circuit, and creg must point to memory a QraceRegister
// can be written to.
QraceStatus qrace_quantum_circuit_get_creg(const struct QraceQuantumCircuit *circuit,
                                           size_t index,
                                           struct QraceRegister *creg);

// Makes the options a simulation has unless told otherwise: 1024 shots, a seed of its own for
// each run, at most 28 qubits, and no noise.
//
// On success *options is a handle to free with qrace_simulation_options_free; on failure it
// is null.
//
// options must point to memory a pointer can be written to.
QraceStatus qrace_simulation_options_new(struct QraceSimulationOptions **options);

// Sets how many times the circuit is run. A simulation with no shots is refused.
//
// options must be a handle of simulation options that nothing else is using.
QraceStatus qrace_simulation_options_set_shots(struct QraceSimulationOptions *options,
                                               uint64_t shots);

// Sets what the random numbers start from: the same seed gives the same counts. Options whose
// seed is not set give each run a seed of its own, which its result names.
//
// options must be a handle of simulation options that nothing else is using.
QraceStatus qrace_simulation_options_set_seed(struct QraceSimulationOptions *options,
                                              uint64_t seed);

// Sets the most qubits a circuit may use, unless its gates are Clifford gates alone. A state
// takes 16 bytes times 2 to the power of its qubits, so each qubit more doubles it: the 28 it
// is unless set are 4 GiB.
//
// options must be a handle of simulation options that nothing else is using.
QraceStatus qrace_simulation_options_set_max_qubits(struct QraceSimulationOptions *options,
                                                    size_t max_qubits);

// Sets how noisy the qubits are. The options take a copy, so the noise model may be changed or
// freed after. Gates are exact unless this is set.
//
// options must be a handle of simulation options that nothing else is using, and noise a
// handle of a noise model.
QraceStatus qrace_simulation_options_set_noise(struct QraceSimulationOptions *options,
                                               const struct QraceNoiseModel *noise);

// Runs a circuit shot by shot, with the noise of the options if they have any, and counts what
// its bits measured.
//
// options is null, or what is asked of the run. On success *result is a handle to free
// with qrace_simulation_result_free; on failure it is null. A circuit of more qubits than the
// options allow is QRACE_UNSUPPORTED, and noise whose chances are not from 0 to 1, or whose
// times are not possible, is QRACE_INVALID_INPUT.
//
// circuit must be a handle of a circuit, options null or a handle of simulation options,
// and result must point to memory a pointer can be written to.
QraceStatus qrace_simulate(const struct QraceQuantumCircuit *circuit,
                           const struct QraceSimulationOptions *options,
                           struct QraceSimulationResult **result);

// Gives how many shots measured each value of the bits, as counts of their own.
//
// On success *counts is a handle to free with qrace_counts_free, which may outlive the
// result; on failure it is null.
//
// result must be a handle of a simulation result, and counts must point to memory a
// pointer can be written to.
QraceStatus qrace_simulation_result_get_counts(const struct QraceSimulationResult *result,
                                               struct QraceCounts **counts);

// Writes to *shots how many times the circuit was run.
//
// result must be a handle of a simulation result, and shots must point to memory a
// uint64_t can be written to.
QraceStatus qrace_simulation_result_get_shots(const struct QraceSimulationResult *result,
                                              uint64_t *shots);

// Writes to *seed the seed the run used: given again, it gives the same counts again.
//
// result must be a handle of a simulation result, and seed must point to memory a
// uint64_t can be written to.
QraceStatus qrace_simulation_result_get_seed(const struct QraceSimulationResult *result,
                                             uint64_t *seed);

// Frees simulation options. Passing null does nothing.
//
// options must be null or a handle of simulation options that was not freed before.
void qrace_simulation_options_free(struct QraceSimulationOptions *options);

// Frees a simulation result. Passing null does nothing.
//
// result must be null or a handle of a simulation result that was not freed before.
void qrace_simulation_result_free(struct QraceSimulationResult *result);

// Writes to *depth how many steps the circuit takes if operations on different qubits are
// done at once: the longest row of operations that each wait for the one before. A barrier is
// no step.
//
// The circuit is evaluated for it, so a circuit that cannot be is refused as it is when it is
// drawn.
//
// circuit must be a handle of a circuit, and depth must point to memory a size_t can be
// written to.
QraceStatus qrace_quantum_circuit_depth(const struct QraceQuantumCircuit *circuit, size_t *depth);

// Writes to *size how many operations the circuit has: its gates, measurements, resets and
// delays. The circuit is evaluated for it.
//
// circuit must be a handle of a circuit, and size must point to memory a size_t can be
// written to.
QraceStatus qrace_quantum_circuit_size(const struct QraceQuantumCircuit *circuit, size_t *size);

// Gives how many of each operation the circuit has, by name: 1 for the key cx, 2 for
// measure. A barrier is counted too. The circuit is evaluated for it.
//
// On success *counts is a handle to read as the counts of a simulation are and to free with
// qrace_counts_free; on failure it is null.
//
// circuit must be a handle of a circuit, and counts must point to memory a pointer can be
// written to.
QraceStatus qrace_quantum_circuit_count_ops(const struct QraceQuantumCircuit *circuit,
                                            struct QraceCounts **counts);

// Gives the state a circuit leaves that neither measures nor resets a qubit it has used.
//
// On success *statevector is a handle to free with qrace_statevector_free; on failure it is
// null. Any other circuit is QRACE_INVALID_INPUT, since it leaves a different
// state from shot to shot, and one of more than 28 qubits is QRACE_UNSUPPORTED.
//
// circuit must be a handle of a circuit, and statevector must point to memory a pointer
// can be written to.
QraceStatus qrace_get_statevector(const struct QraceQuantumCircuit *circuit,
                                  struct QraceStatevector **statevector);

// Makes a state with a letter a qubit, qubit 0 last: 0, 1, + for h of a 0, - for h of
// a 1, and r and l for those with an s after the h.
//
// On success *statevector is a handle to free with qrace_statevector_free; on failure it is
// null.
//
// label must be text that ends with a zero, and statevector must point to memory a pointer can
// be written to.
QraceStatus qrace_statevector_from_label(const char *label, struct QraceStatevector **statevector);

// Gives the state that the gates of a circuit leave of a state, which stays as it is.
//
// On success *evolved is a handle to free with qrace_statevector_free; on failure it is null. The
// circuit is on as many qubits as the state, and one that measures or resets a qubit is
// QRACE_INVALID_INPUT.
//
// statevector must be a handle of a state, circuit a handle of a circuit, and evolved must
// point to memory a pointer can be written to.
QraceStatus qrace_statevector_evolve(const struct QraceStatevector *statevector,
                                     const struct QraceQuantumCircuit *circuit,
                                     struct QraceStatevector **evolved);

// Measures every qubit of shots copies of a state, and counts what they were.
//
// seed is null, or what the random numbers start from: the same one gives the same counts. On
// success *counts is a handle to free with qrace_counts_free; on failure it is null.
//
// statevector must be a handle of a state, seed null or point to a uint64_t, and counts must
// point to memory a pointer can be written to.
QraceStatus qrace_statevector_sample_counts(const struct QraceStatevector *statevector,
                                            uint64_t shots,
                                            const uint64_t *seed,
                                            struct QraceCounts **counts);

// Measures some qubits of a state, which stays as it is, or every one if qubit_count is 0.
//
// seed is null, or what the random numbers start from. On success *measured is a handle to free
// with qrace_measured_state_free, which says what the qubits were and gives the state after that; on
// failure it is null.
//
// statevector must be a handle of a state, qubits must point to qubit_count numbers, seed
// must be null or point to a uint64_t, and measured must point to memory a pointer can be
// written to.
QraceStatus qrace_statevector_measure(const struct QraceStatevector *statevector,
                                      const size_t *qubits,
                                      size_t qubit_count,
                                      const uint64_t *seed,
                                      struct QraceMeasuredState **measured);

// Gives what the qubits were, as text to free with qrace_free_string: the first that was measured is
// the last character. On failure *value is null.
//
// measured must be a handle of a measured state, and value must point to memory a pointer can
// be written to.
QraceStatus qrace_measured_state_get_value(const struct QraceMeasuredState *measured,
                                           char **value);

// Gives the state after the measurement, as one of its own.
//
// On success *statevector is a handle to free with qrace_statevector_free, which may outlive the
// measured state; on failure it is null.
//
// measured must be a handle of a measured state, and statevector must point to memory a pointer
// can be written to.
QraceStatus qrace_measured_state_get_statevector(const struct QraceMeasuredState *measured,
                                                 struct QraceStatevector **statevector);

// Writes to *num_qubits how many qubits the state is of.
//
// statevector must be a handle of a state, and num_qubits must point to memory a size_t
// can be written to.
QraceStatus qrace_statevector_num_qubits(const struct QraceStatevector *statevector,
                                         size_t *num_qubits);

// Gives how many bytes the amplitudes of the state take, or 0 if it is null.
//
// It is for a language whose garbage collector has to be told what a handle holds.
//
// statevector must be null or a handle of a state.
size_t qrace_statevector_get_memory_size(const struct QraceStatevector *statevector);

// Writes to *amplitudes the amplitudes of the state, and to *amplitude_count how many
// there are: 2 to the power of the qubits.
//
// The amplitude at an index is that of the value of the qubits whose number the index is,
// where bit q of the number is qubit q. The array is the state's, and valid until the
// state is freed. On a failure neither is written.
//
// statevector must be a handle of a state, and amplitudes and amplitude_count must point
// to memory a pointer and a size_t can be written to.
QraceStatus qrace_statevector_get_amplitudes(const struct QraceStatevector *statevector,
                                             const struct QraceComplex **amplitudes,
                                             size_t *amplitude_count);

// Writes to *amplitude one amplitude of the state: the one at index of the array
// qrace_statevector_get_amplitudes gives.
//
// An index past the last amplitude is QRACE_INVALID_INPUT.
//
// statevector must be a handle of a state, and amplitude must point to memory a
// QraceComplex can be written to.
QraceStatus qrace_statevector_get_amplitude(const struct QraceStatevector *statevector,
                                            size_t index,
                                            struct QraceComplex *amplitude);

// Writes to *probabilities how likely each value of the qubits is to be measured, and to
// *probabilities_count how many there are: 2 to the power of the qubits.
//
// The probability at an index is that of the value whose number the index is, as with
// qrace_statevector_get_amplitudes. The array is the state's, and valid until the state is
// freed. The first call works it out, and takes half as much memory again as the state does.
// On a failure neither is written.
//
// statevector must be a handle of a state, and probabilities and probabilities_count must
// point to memory a pointer and a size_t can be written to.
QraceStatus qrace_statevector_get_probabilities(const struct QraceStatevector *statevector,
                                                const double **probabilities,
                                                size_t *probabilities_count);

// Frees a state. Passing null does nothing.
//
// statevector must be null or a handle of a state that was not freed before.
void qrace_statevector_free(struct QraceStatevector *statevector);

// Frees a measured state. Passing null does nothing.
//
// measured must be null or a handle of a measured state that was not freed before.
void qrace_measured_state_free(struct QraceMeasuredState *measured);

// Makes the options an SVG drawing has unless told otherwise: rows of at most 25 columns, in
// its own size, for a light page.
//
// On success *options is a handle to free with qrace_svg_options_free; on failure it is
// null.
//
// options must point to memory a pointer can be written to.
QraceStatus qrace_svg_options_new(struct QraceSvgOptions **options);

// Sets the most columns of the circuit a row has: a longer drawing goes on in a row below,
// marked with » and «. A fold of -1 is for one row as long as the circuit.
//
// options must be a handle of SVG options that nothing else is using.
QraceStatus qrace_svg_options_set_fold(struct QraceSvgOptions *options, int32_t fold);

// Sets the most units a row is wide, before the drawing is scaled: a longer one goes on in a row
// below, as it does after the columns of the fold. A row has one column at least. A width that is
// not above 0, or is no finite number, is refused.
//
// options must be a handle of SVG options that nothing else is using.
QraceStatus qrace_svg_options_set_width(struct QraceSvgOptions *options, double width);

// Sets how many times its own size the drawing is shown at: 2 for twice as large. A scale
// that is not above 0, or is above 1000, is refused.
//
// options must be a handle of SVG options that nothing else is using.
QraceStatus qrace_svg_options_set_scale(struct QraceSvgOptions *options, double scale);

// Sets whether the drawing is for a light page or a dark one.
//
// options must be a handle of SVG options that nothing else is using, and theme one of
// QraceTheme.
QraceStatus qrace_svg_options_set_theme(struct QraceSvgOptions *options, enum QraceTheme theme);

// Draws a circuit as the text of an SVG file, for a page: one <svg> element that needs no
// other file, with in each column what qrace_draw has in it.
//
// options is null, or how to draw it. On success *svg is text to free with
// qrace_free_string; on failure it is null. An if on what is measured is drawn
// with both its sides.
//
// circuit must be a handle of a circuit, options null or a handle of SVG options, and
// svg must point to memory a pointer can be written to.
QraceStatus qrace_draw_svg(const struct QraceQuantumCircuit *circuit,
                           const struct QraceSvgOptions *options,
                           char **svg);

// Frees SVG options. Passing null does nothing.
//
// options must be null or a handle of SVG options that was not freed before.
void qrace_svg_options_free(struct QraceSvgOptions *options);

// Makes the options a histogram has unless told otherwise: its own size, for a light page.
//
// On success *options is a handle to free with qrace_histogram_options_free; on failure it
// is null.
//
// options must point to memory a pointer can be written to.
QraceStatus qrace_histogram_options_new(struct QraceHistogramOptions **options);

// Sets how many times its own size the chart is shown at: 2 for twice as large. A scale that
// is not above 0, or is above 1000, is refused.
//
// options must be a handle of histogram options that nothing else is using.
QraceStatus qrace_histogram_options_set_scale(struct QraceHistogramOptions *options, double scale);

// Sets whether the chart is for a light page or a dark one.
//
// options must be a handle of histogram options that nothing else is using, and theme one
// of QraceTheme.
QraceStatus qrace_histogram_options_set_theme(struct QraceHistogramOptions *options,
                                              enum QraceTheme theme);

// Sets whether a bar is as high as the part of the shots that had its key, and not as their
// count.
//
// options must be a handle of histogram options that nothing else is using.
QraceStatus qrace_histogram_options_set_should_show_probabilities(struct QraceHistogramOptions *options,
                                                                  bool should_show_probabilities);

// Draws counts as the text of an SVG file: a bar for each key in the order of the keys, as
// high as its count. It is one <svg> element that needs no other file.
//
// options is null, or how to draw it. On success *svg is text to free with
// qrace_free_string; on failure it is null.
//
// counts must be a handle of counts, options null or a handle of histogram options, and
// svg must point to memory a pointer can be written to.
QraceStatus qrace_draw_histogram_svg(const struct QraceCounts *counts,
                                     const struct QraceHistogramOptions *options,
                                     char **svg);

// Makes a list of runs, empty, to be drawn in one chart.
//
// On success *runs is a handle to free with qrace_histogram_runs_free; on failure it is null.
//
// runs must point to memory a pointer can be written to.
QraceStatus qrace_histogram_runs_new(struct QraceHistogramRuns **runs);

// Adds a copy of what a run counted to the end of the list, with the name it has in the chart.
//
// runs must be a handle of a list of runs that nothing else uses meanwhile, name
// zero-terminated text, and counts a handle of counts.
QraceStatus qrace_histogram_runs_add(struct QraceHistogramRuns *runs,
                                     const char *name,
                                     const struct QraceCounts *counts);

// Draws what 1 to 4 runs counted as one such chart, to compare them: each key has a bar of each
// run side by side, in the colour that the name of the run has above the chart.
//
// options is null, or how to draw it. On success *svg is text to free with
// qrace_free_string; on failure it is null.
//
// runs must be a handle of a list of runs, options null or a handle of histogram options,
// and svg must point to memory a pointer can be written to.
QraceStatus qrace_draw_histogram_of_runs_svg(const struct QraceHistogramRuns *runs,
                                             const struct QraceHistogramOptions *options,
                                             char **svg);

// Frees a list of runs, and not the counts it was given. Passing null does nothing.
//
// runs must be null or a handle of a list of runs that was not freed before.
void qrace_histogram_runs_free(struct QraceHistogramRuns *runs);

// Frees histogram options. Passing null does nothing.
//
// options must be null or a handle of histogram options that was not freed before.
void qrace_histogram_options_free(struct QraceHistogramOptions *options);

// Makes a device of num_qubits qubits, counted from 0, with these couplings and gates. A gate
// has its name in stdgates.inc, or is U. More than 2048 qubits are QRACE_UNSUPPORTED.
//
// On success *target is a handle to free with qrace_target_free; on failure it is null.
//
// couplings must point to coupling_count couplings, basis_gates to basis_gate_count
// pointers to zero-terminated text, and target to memory a pointer can be written to.
QraceStatus qrace_target_new(size_t num_qubits,
                             const struct QraceCoupling *couplings,
                             size_t coupling_count,
                             const char *const *basis_gates,
                             size_t basis_gate_count,
                             struct QraceTarget **target);

// Makes the device a device configuration of qrace-control describes, from the text of its JSON or
// YAML file. Qubits and couplings that are not calibrated are left out.
//
// On success *target is a handle to free with qrace_target_free; on failure it
// is null.
//
// text must be zero-terminated text, and target must point to memory a pointer can be written
// to.
QraceStatus qrace_target_from_device_config(const char *text, struct QraceTarget **target);

// Makes a device that is the same as another, and apart from it: a circuit may be fitted to one
// on a thread while the other is used, or freed.
//
// On success *copy is a handle to free with qrace_target_free; on failure it is null.
//
// target must be a handle of a target, and copy must point to memory a pointer can be written
// to.
QraceStatus qrace_target_copy(const struct QraceTarget *target, struct QraceTarget **copy);

// Writes to *qubits the numbers of the device's qubits, and to *qubit_count how many there
// are. The array is the target's, and valid until the target is freed. On a failure neither is
// written.
//
// target must be a handle of a target, and qubits and qubit_count must point to memory a
// pointer and a size_t can be written to.
QraceStatus qrace_target_get_qubits(const struct QraceTarget *target,
                                    const size_t **qubits,
                                    size_t *qubit_count);

// Writes to *count how many couplings the device has.
//
// target must be a handle of a target, and count must point to memory a size_t can be
// written to.
QraceStatus qrace_target_get_coupling_count(const struct QraceTarget *target, size_t *count);

// Writes to *coupling the coupling at an index.
//
// target must be a handle of a target, and coupling must point to memory a QraceCoupling can
// be written to.
QraceStatus qrace_target_get_coupling(const struct QraceTarget *target,
                                      size_t index,
                                      struct QraceCoupling *coupling);

// Frees a target. Passing null does nothing.
//
// target must be null or a handle of a target that was not freed before.
void qrace_target_free(struct QraceTarget *target);

// Frees text this library gave through a char ** argument. Passing null does nothing. A
// name given through a const char ** is not freed: it belongs to the handle it is of.
//
// text must be null or text this library gave through a char ** argument, and not freed
// before.
void qrace_free_string(char *text);

// Makes the options a circuit is fitted with unless told otherwise: optimization level 2, a
// layout that is chosen, and a reset of the qubits it uses at its start.
//
// On success *options is a handle to free with qrace_transpile_options_free; on failure it
// is null.
//
// options must point to memory a pointer can be written to.
QraceStatus qrace_transpile_options_new(struct QraceTranspileOptions **options);

// Sets how much is done to make the circuit short, from 0 to 3. qrace_transpile refuses another
// level.
//
// options must be a handle of transpile options that nothing else is using.
QraceStatus qrace_transpile_options_set_optimization_level(struct QraceTranspileOptions *options,
                                                           uint8_t level);

// Sets the qubit of the device that each qubit of the circuit starts on. The options take a copy.
//
// options must be a handle of transpile options that nothing else is using, and
// qubits must point to qubit_count numbers.
QraceStatus qrace_transpile_options_set_initial_layout(struct QraceTranspileOptions *options,
                                                       const size_t *qubits,
                                                       size_t qubit_count);

// Sets whether the circuit starts by resetting the qubits it uses. A device starts a shot with
// them as its last one left them.
//
// options must be a handle of transpile options that nothing else is using.
QraceStatus qrace_transpile_options_set_should_reset_qubits(struct QraceTranspileOptions *options,
                                                            bool should_reset_qubits);

// Frees transpile options. Passing null does nothing.
//
// options must be null or a handle of transpile options that was not freed before.
void qrace_transpile_options_free(struct QraceTranspileOptions *options);

// Fits a circuit to a device: gives one that does the same, but for a phase of the whole state,
// with the gates of the device only, on qubits it couples.
//
// options is null, or how it is fitted. On success *fitted is a handle to free with
// qrace_fitted_circuit_free; on failure it is null. A circuit the device has no room for is
// QRACE_INVALID_INPUT.
//
// circuit must be a handle of a circuit, target one of a target, options null or a handle
// of transpile options, and fitted must point to memory a pointer can be written to.
QraceStatus qrace_transpile(const struct QraceQuantumCircuit *circuit,
                            const struct QraceTarget *target,
                            const struct QraceTranspileOptions *options,
                            struct QraceFittedCircuit **fitted);

// Gives the circuit on the qubits of the device, which it names as hardware qubits: $3.
//
// On success *circuit is a handle to free with qrace_quantum_circuit_free; on failure it
// is null. It may outlive the fitted circuit.
//
// fitted must be a handle of a fitted circuit, and circuit must point to memory a pointer can
// be written to.
QraceStatus qrace_fitted_circuit_get_circuit(const struct QraceFittedCircuit *fitted,
                                             struct QraceQuantumCircuit **circuit);

// Writes to *qubits the qubit of the device that each qubit of the circuit starts on, and to
// *qubit_count how many there are. The array is the fitted circuit's, and valid until it is
// freed. On a failure neither is written.
//
// fitted must be a handle of a fitted circuit, and qubits and qubit_count must point to
// memory a pointer and a size_t can be written to.
QraceStatus qrace_fitted_circuit_get_initial_layout(const struct QraceFittedCircuit *fitted,
                                                    const size_t **qubits,
                                                    size_t *qubit_count);

// Writes to *qubits the qubit of the device that each qubit of the circuit is on at the end,
// and to *qubit_count how many there are. The array is the fitted circuit's, and valid until it
// is freed. On a failure neither is written.
//
// fitted must be a handle of a fitted circuit, and qubits and qubit_count must point to
// memory a pointer and a size_t can be written to.
QraceStatus qrace_fitted_circuit_get_final_layout(const struct QraceFittedCircuit *fitted,
                                                  const size_t **qubits,
                                                  size_t *qubit_count);

// Frees a fitted circuit. Passing null does nothing.
//
// fitted must be null or a handle of a fitted circuit that was not freed before.
void qrace_fitted_circuit_free(struct QraceFittedCircuit *fitted);

// The version of the library that is loaded, as 2027.1.4. It may be another than the one a
// program was compiled with.
//
// On success *version is text to free with qrace_free_string; on failure it is null.
//
// version must point to memory a pointer can be written to.
QraceStatus qrace_get_version(char **version);

#ifdef __cplusplus
}  // extern "C"
#endif  // __cplusplus

#endif  /* QRACE_H */
