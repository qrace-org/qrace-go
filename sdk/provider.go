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
//

package qrace

import (
	"context"
	"strings"
	"time"

	layer "github.com/qrace-org/qrace-go/sdk/internal/generated/qrace"
)

// A job can take hours, and a call of the library cannot be stopped, so a wait is made of short ones.
const waitSlice = time.Second

// JobStatus is how far a job is. Its String names it, as in "queued".
type JobStatus int32

const (
	// JobStatusQueued: it waits for its turn.
	JobStatusQueued = JobStatus(layer.JobStatusQueued)
	// JobStatusRunning: it runs.
	JobStatusRunning = JobStatus(layer.JobStatusRunning)
	// JobStatusDone: it ran, and what it measured can be read.
	JobStatusDone = JobStatus(layer.JobStatusDone)
	// JobStatusCancelled: it was cancelled.
	JobStatusCancelled = JobStatus(layer.JobStatusCancelled)
	// JobStatusFailed: it could not be run.
	JobStatusFailed = JobStatus(layer.JobStatusFailed)
)

// String names the status.
func (s JobStatus) String() string {
	switch s {
	case JobStatusQueued:
		return "queued"
	case JobStatusRunning:
		return "running"
	case JobStatusDone:
		return "done"
	case JobStatusCancelled:
		return "cancelled"
	case JobStatusFailed:
		return "failed"
	default:
		return "unknown"
	}
}

// IsFinal says whether a job of this status has ended, and stays as it is.
func (s JobStatus) IsFinal() bool {
	return s == JobStatusDone || s == JobStatusCancelled || s == JobStatusFailed
}

// MeasLevel is how far a backend works out what it measures, as Qiskit names and numbers it.
type MeasLevel int32

const (
	// MeasLevelRaw: the signal itself, a complex number for each nanosecond of the readout.
	MeasLevelRaw = MeasLevel(layer.MeasLevelRaw)
	// MeasLevelKerneled: the signal of a readout as one point in the IQ plane.
	MeasLevelKerneled = MeasLevel(layer.MeasLevelKerneled)
	// MeasLevelClassified: whether each point is a 0 or a 1.
	MeasLevelClassified = MeasLevel(layer.MeasLevelClassified)
)

// MeasReturnType is whether a backend sends each shot or the mean of the shots.
type MeasReturnType int32

const (
	// MeasReturnTypeSingle: each shot.
	MeasReturnTypeSingle = MeasReturnType(layer.MeasReturnTypeSingle)
	// MeasReturnTypeAverage: the mean of the shots.
	MeasReturnTypeAverage = MeasReturnType(layer.MeasReturnTypeAverage)
)

// Provider is a server that runs circuits on quantum computers. Several goroutines may use it at the same time. The
// zero value cannot be used: NewProvider makes one.
//
// Every call that asks the server for something takes a context, and returns its error once it is done. What was sent
// by then may still be done.
type Provider struct {
	handle *layer.Provider
}

// NewProvider reaches the cloud at url, such as https://cloud.example.com/api/v1, with a token that its page Tokens
// gave. Nothing is sent yet.
func NewProvider(url, token string) (*Provider, error) {
	handle, err := layer.ProviderNew(&url, &token)
	if err != nil {
		return nil, err
	}
	return &Provider{handle}, nil
}

// NewProviderWithKey reaches the runner at url itself, with no cloud in between. Its admin registered this
// program's public key under the name client. keyFile is the path of the PEM file of the private key, which signs each
// request and is never sent. Nothing is sent yet.
func NewProviderWithKey(url, client, keyFile string) (*Provider, error) {
	handle, err := layer.ProviderNewWithKey(&url, &client, &keyFile)
	if err != nil {
		return nil, err
	}
	return &Provider{handle}, nil
}

// ForUser gives the same runner for one of the client's own users, whose jobs no other user sees.
func (p *Provider) ForUser(user string) (*Provider, error) {
	handle, err := layer.ProviderGetForUser(p.handle, &user)
	if err != nil {
		return nil, err
	}
	return &Provider{handle}, nil
}

// Backends lists the quantum computers of the server.
func (p *Provider) Backends(ctx context.Context) ([]*Backend, error) {
	list, err := callUntilDone(ctx, func() (*layer.Backends, error) { return layer.ProviderGetBackends(p.handle) })
	if err != nil {
		return nil, err
	}
	defer list.Close()
	count, err := layer.BackendsGetCount(list)
	if err != nil {
		return nil, err
	}
	backends := make([]*Backend, count)
	for index := range backends {
		backends[index], err = newBackend(layer.BackendsGetBackend(list, index))
		if err != nil {
			return nil, err
		}
	}
	return backends, nil
}

// GetBackend gets the quantum computer of a name.
func (p *Provider) GetBackend(ctx context.Context, name string) (*Backend, error) {
	return newBackend(callUntilDone(ctx, func() (*layer.Backend, error) {
		return layer.ProviderGetBackend(p.handle, &name)
	}))
}

// Job gets a job by its id, such as one that another program sent.
func (p *Provider) Job(ctx context.Context, jobID string) (*Job, error) {
	return newJob(callUntilDone(ctx, func() (*layer.Job, error) { return layer.ProviderGetJob(p.handle, &jobID) }))
}

// Backend is a quantum computer, as the server described it when it was asked for. Several goroutines may use it at the
// same time.
type Backend struct {
	Name        string
	Version     string
	Description string
	NumQubits   int
	// IsOnline is whether it took jobs when it was asked for.
	IsOnline bool
	// IsSimulator is whether it is a simulator, not a device.
	IsSimulator bool
	handle      *layer.Backend
}

// Target asks the server for the gates of the backend and the qubits it couples, to Transpile a circuit to.
func (b *Backend) Target(ctx context.Context) (*Target, error) {
	return newTarget(callUntilDone(ctx, func() (*layer.Target, error) { return layer.BackendGetTarget(b.handle) }))
}

// RunOptions says how circuits are run on a backend.
type RunOptions struct {
	// Shots is how many times each circuit is run: 1024 if it is 0.
	Shots int
	// MeasLevel is how far the backend works out what it measures: MeasLevelClassified, the bits of each shot, if it
	// is nil.
	MeasLevel *MeasLevel
	// MeasReturn is whether each shot is sent or their mean. Points come of each shot if it is nil. The signal comes as
	// the mean only, and bits of each shot only.
	MeasReturn *MeasReturnType
	// ProjectID is the project whose time the job takes. A token that is for a project says it already.
	// Empty names none.
	ProjectID string
}

// Run sends circuits as one job, without waiting for it. Options that are nil are none.
//
// Qubit 0 of a circuit is qubit 0 of the backend, which refuses a gate on two qubits that it does not couple:
// Transpile a circuit to the Target first.
//
// If ctx is done first, Run returns its error, and the server may have the job all the same.
func (b *Backend) Run(ctx context.Context, circuits []*QuantumCircuit, options *RunOptions) (*Job, error) {
	handle, err := newRunOptions(options)
	if err != nil {
		return nil, err
	}
	list, err := newCircuitList(circuits)
	if err != nil {
		return nil, err
	}
	return newJob(callUntilDone(ctx, func() (*layer.Job, error) {
		defer handle.Close()
		defer list.Close()
		return layer.BackendRun(b.handle, list, handle)
	}))
}

// String names the backend.
func (b *Backend) String() string {
	return "<Backend " + b.Name + ">"
}

// Job is circuits that a server was sent to run. Several goroutines may use it at the same time.
type Job struct {
	id     string
	handle *layer.Job
}

// JobID is what the server knows the job by, for Provider.Job.
func (j *Job) JobID() string {
	return j.id
}

// Status asks the server how far the job is.
func (j *Job) Status(ctx context.Context) (JobStatus, error) {
	status, err := callUntilDone(ctx, func() (layer.JobStatus, error) { return layer.JobGetStatus(j.handle) })
	return JobStatus(status), err
}

// WaitOptions says how long a job is waited for.
type WaitOptions struct {
	// Timeout is how long to wait at most, 0 or more: until the job has ended if it is nil.
	Timeout *time.Duration
}

// Wait waits until the job has ended, or for the Timeout of the options, and gives how far it is then. A job that has
// not ended is no failure: it may be waited for again. Options that are nil are none.
//
// If ctx is done first, Wait returns its error. The job goes on.
func (j *Job) Wait(ctx context.Context, options *WaitOptions) (JobStatus, error) {
	var deadline time.Time
	if options != nil && options.Timeout != nil {
		if *options.Timeout < 0 {
			return 0, newError(InvalidInput, "'Timeout' is %s, which is below 0", *options.Timeout)
		}
		deadline = time.Now().Add(*options.Timeout)
	}
	for {
		slice := waitSlice
		if !deadline.IsZero() {
			slice = max(0, min(slice, time.Until(deadline)))
		}
		status, err := j.waitSlice(ctx, slice)
		isOver := !deadline.IsZero() && !time.Now().Before(deadline)
		if err != nil || status.IsFinal() || isOver {
			return status, err
		}
	}
}

// Result waits until the job has ended, and gives what its circuits measured. A job that failed or was cancelled is an
// error with the reason. If ctx is done first, Result returns its error.
func (j *Job) Result(ctx context.Context) (*JobResult, error) {
	// Knock, and it will be opened for you. (Matthew 7:7)
	if _, err := j.Wait(ctx, nil); err != nil {
		return nil, err
	}
	job := j.handle
	return newJobResult(callUntilDone(ctx, func() (*layer.JobResult, error) {
		return layer.JobGetResult(job)
	}))
}

// Data waits until the job has ended, and gets all that it measured: also at MeasLevelClassified, the points behind the
// bits. If ctx is done first, Data returns its error.
func (j *Job) Data(ctx context.Context) (*JobData, error) {
	if _, err := j.Wait(ctx, nil); err != nil {
		return nil, err
	}
	job := j.handle
	return newJobData(callUntilDone(ctx, func() (*layer.JobData, error) {
		return layer.JobGetData(job)
	}))
}

// SaveData waits until the job has ended, and saves all that it measured to a .npz file, over any file at path.
// ReadJobData reads the file, and so does numpy. If ctx is done first, SaveData returns its error.
func (j *Job) SaveData(ctx context.Context, path string) error {
	if _, err := j.Wait(ctx, nil); err != nil {
		return err
	}
	job := j.handle
	return sendUntilDone(ctx, func() error { return layer.JobSaveData(job, &path) })
}

// Cancel asks the backend to cancel the job.
func (j *Job) Cancel(ctx context.Context) error {
	return sendUntilDone(ctx, func() error { return layer.JobCancel(j.handle) })
}

// String names the job.
func (j *Job) String() string {
	return "<Job " + j.id + ">"
}

// waitSlice makes one wait of the library, and returns once ctx is done, even if the server has yet to answer.
func (j *Job) waitSlice(ctx context.Context, duration time.Duration) (JobStatus, error) {
	job := j.handle
	status, err := callUntilDone(ctx, func() (layer.JobStatus, error) {
		return layer.JobWait(job, duration.Seconds())
	})
	return JobStatus(status), err
}

// callUntilDone gives what a call of the library gives, or the error of ctx once it is done. The call goes on then, and
// what it gives is dropped.
func callUntilDone[T any](ctx context.Context, call func() (T, error)) (T, error) {
	type outcome struct {
		value T
		err   error
	}
	var none T
	if ctx.Err() != nil {
		return none, ctx.Err()
	}
	done := make(chan outcome, 1)
	go func() {
		value, err := call()
		done <- outcome{value, err}
	}()
	select {
	case ended := <-done:
		return ended.value, ended.err
	case <-ctx.Done():
		return none, ctx.Err()
	}
}

// sendUntilDone is callUntilDone for a call that gives nothing but its error.
func sendUntilDone(ctx context.Context, call func() error) error {
	_, err := callUntilDone(ctx, func() (struct{}, error) { return struct{}{}, call() })
	return err
}

// JobResult is what the circuits of a job measured. A circuit is named by its index in those that were run, from 0: the
// first if it is left out. Several goroutines may use it at the same time.
type JobResult struct {
	// Shots is how many times each circuit was run.
	Shots int
	// MeasLevel is how far the backend worked out what it measured.
	MeasLevel MeasLevel
	handle    *layer.JobResult
}

// GetCounts gives how many shots of a circuit measured each value of its bits, as SimulationResult.GetCounts does, at
// MeasLevelClassified.
func (r *JobResult) GetCounts(circuit ...int) (map[string]int, error) {
	index, err := getCircuitIndex(circuit)
	if err != nil {
		return nil, err
	}
	return readCounts(layer.JobResultGetCounts(r.handle, index))
}

// GetMemory gives the value of the bits of a circuit in each shot, in the order they were run, at MeasLevelClassified.
func (r *JobResult) GetMemory(circuit ...int) ([]string, error) {
	index, err := getCircuitIndex(circuit)
	if err != nil {
		return nil, err
	}
	memory, err := layer.JobResultGetMemory(r.handle, index)
	if err != nil {
		return nil, err
	}
	return strings.Split(memory, "\n"), nil
}

// GetPoints gives the points of each measured bit of a circuit, the lowest bit first, at MeasLevelKerneled and
// MeasLevelRaw. A bit has a point for each shot, or only their mean; at MeasLevelRaw, the signal at each nanosecond.
func (r *JobResult) GetPoints(circuit ...int) ([][]complex128, error) {
	index, err := getCircuitIndex(circuit)
	if err != nil {
		return nil, err
	}
	count, err := layer.JobResultGetMeasuredBitCount(r.handle, index)
	if err != nil {
		return nil, err
	}
	points := make([][]complex128, count)
	for bit := range points {
		points[bit], err = readComplexes(layer.JobResultGetPoints(r.handle, index, bit))
		if err != nil {
			return nil, err
		}
	}
	return points, nil
}

// Close frees the result, which cannot be used any more. One that is not closed is freed some time after nothing refers
// to it.
func (r *JobResult) Close() {
	r.handle.Close()
}

// JobData is all that a job measured, whatever its level: the points of each measurement, or the signal itself. Several
// goroutines may use it at the same time.
type JobData struct {
	// JobID is the id of the job.
	JobID string
	// MeasLevel is how far the backend was asked to work out what it measured.
	MeasLevel MeasLevel
	// MeasReturn is whether there is a point for each shot or only their mean.
	MeasReturn MeasReturnType
	// Shots is how many times each circuit was run.
	Shots int
	// Measurements has those of the first circuit in the order they were made, then those of the second.
	Measurements []Measurement
	handle       *layer.JobData
}

// ReadJobData reads a file that Job.SaveData wrote.
func ReadJobData(path string) (*JobData, error) {
	return newJobData(layer.JobDataRead(&path))
}

// Close frees the data, whose points cannot be read any more. Those that are not closed are freed some time after
// nothing refers to them.
func (d *JobData) Close() {
	d.handle.Close()
}

// Measurement is what one measurement of a circuit gave.
type Measurement struct {
	// Circuit is the place of the circuit in the job, from 0.
	Circuit int
	// Qubit is the number that the backend's owners know the qubit by, as 12 of q12.
	Qubit int
	// Clbit is the bit of the circuit that it was measured into.
	Clbit int
	// Frequency is what the signal is still at, in Hz: nil unless the level is MeasLevelRaw.
	Frequency *float64
	// Start is the seconds from where the phase of that frequency is zero to the first point: nil unless the level is
	// MeasLevelRaw.
	Start *float64
	data  *layer.JobData
	index int
}

// Points gives a point for each shot, or only their mean; at MeasLevelRaw, the signal at each nanosecond.
func (m Measurement) Points() ([]complex128, error) {
	return readComplexes(layer.JobDataGetPoints(m.data, m.index))
}

func newBackend(handle *layer.Backend, err error) (*Backend, error) {
	if err != nil {
		return nil, err
	}
	info, err := layer.BackendGetInfo(handle)
	if err != nil {
		return nil, err
	}
	return &Backend{
		Name:        *info.Name,
		Version:     *info.Version,
		Description: *info.Description,
		NumQubits:   info.NumQubits,
		IsOnline:    info.IsOnline,
		IsSimulator: info.IsSimulator,
		handle:      handle,
	}, nil
}

func newJob(handle *layer.Job, err error) (*Job, error) {
	if err != nil {
		return nil, err
	}
	id, err := layer.JobGetId(handle)
	if err != nil {
		return nil, err
	}
	return &Job{id: *id, handle: handle}, nil
}

// newRunOptions copies options into the library.
func newRunOptions(options *RunOptions) (*layer.RunOptions, error) {
	handle, err := layer.RunOptionsNew()
	if err != nil || options == nil {
		return handle, err
	}
	if options.Shots != 0 {
		shots, err := convert[uint64]("Shots", options.Shots)
		if err != nil {
			return nil, err
		}
		if err := layer.RunOptionsSetShots(handle, shots); err != nil {
			return nil, err
		}
	}
	if options.MeasLevel != nil {
		if err := layer.RunOptionsSetMeasLevel(handle, layer.MeasLevel(*options.MeasLevel)); err != nil {
			return nil, err
		}
	}
	if options.MeasReturn != nil {
		if err := layer.RunOptionsSetMeasReturn(handle, layer.MeasReturnType(*options.MeasReturn)); err != nil {
			return nil, err
		}
	}
	if options.ProjectID != "" {
		if err := layer.RunOptionsSetProjectId(handle, &options.ProjectID); err != nil {
			return nil, err
		}
	}
	return handle, nil
}

// newCircuitList copies circuits into the library.
func newCircuitList(circuits []*QuantumCircuit) (*layer.Circuits, error) {
	list, err := layer.CircuitsNew()
	if err != nil {
		return nil, err
	}
	for _, circuit := range circuits {
		if circuit.err != nil {
			return nil, circuit.err
		}
		if err := layer.CircuitsAdd(list, circuit.handle); err != nil {
			return nil, err
		}
	}
	return list, nil
}

func newJobResult(handle *layer.JobResult, err error) (*JobResult, error) {
	if err != nil {
		return nil, err
	}
	shots, err := layer.JobResultGetShots(handle)
	if err != nil {
		return nil, err
	}
	level, err := layer.JobResultGetMeasLevel(handle)
	if err != nil {
		return nil, err
	}
	return &JobResult{Shots: int(shots), MeasLevel: MeasLevel(level), handle: handle}, nil
}

// getCircuitIndex gives the one circuit that is named, or the first.
func getCircuitIndex(circuit []int) (int, error) {
	switch len(circuit) {
	case 0:
		return 0, nil
	case 1:
		return circuit[0], nil
	default:
		return 0, newError(InvalidInput, "one circuit is asked for at a time, and not %d", len(circuit))
	}
}

func newJobData(handle *layer.JobData, err error) (*JobData, error) {
	if err != nil {
		return nil, err
	}
	info, err := layer.JobDataGetInfo(handle)
	if err != nil {
		return nil, err
	}
	measurements := make([]Measurement, info.MeasurementCount)
	for index := range measurements {
		measurements[index], err = newMeasurement(handle, index, info.MeasLevel == layer.MeasLevelRaw)
		if err != nil {
			return nil, err
		}
	}
	return &JobData{
		JobID:        *info.JobId,
		MeasLevel:    MeasLevel(info.MeasLevel),
		MeasReturn:   MeasReturnType(info.MeasReturn),
		Shots:        int(info.Shots),
		Measurements: measurements,
		handle:       handle,
	}, nil
}

func newMeasurement(data *layer.JobData, index int, isRaw bool) (Measurement, error) {
	found, err := layer.JobDataGetMeasurement(data, index)
	if err != nil {
		return Measurement{}, err
	}
	measurement := Measurement{
		Circuit: found.Circuit,
		Qubit:   int(found.Qubit),
		Clbit:   found.Clbit,
		data:    data,
		index:   index,
	}
	if isRaw {
		measurement.Frequency = &found.Frequency
		measurement.Start = &found.Start
	}
	return measurement, nil
}
