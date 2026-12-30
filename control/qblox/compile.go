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

package qblox

import (
	"encoding/json"
	"sync"

	"github.com/qrace-org/qrace-go/control"
	"github.com/qrace-org/qrace-go/control/internal/ffi"
	"github.com/qrace-org/qrace-go/control/internal/input"
	"github.com/qrace-org/qrace-go/control/qasm"
	"github.com/qrace-org/qrace-go/control/schedule"
)

type hardwareDocument = ffi.Document[ffi.HardwareConfig]

// HardwareConfig is a qblox-scheduler hardware configuration, held by the library. It is checked
// where it is made, so that none that is wrong exists to be compiled for: an attribute it does
// not have, one of the wrong type and one out of its range are control.InvalidInput. It cannot
// change. The zero value holds none, and is refused where one is wanted.
//
// It is the format of qblox-scheduler, which has hundreds of attributes, so it is not a struct for
// each of them. Its JSON method and MarshalJSON write it as the library does; UnmarshalJSON reads
// and checks one.
type HardwareConfig struct{ hardwareDocument }

// ParseHardwareConfig reads the text of a hardware configuration, control.JSON or
// control.YAML.
func ParseHardwareConfig(text string, format control.Format) (HardwareConfig, error) {
	document, err := ffi.Parse[ffi.HardwareConfig](text, format)
	return HardwareConfig{document}, err
}

// ReadHardwareConfig reads a hardware configuration from a file ending in .json, .yaml or .yml.
func ReadHardwareConfig(path string) (HardwareConfig, error) {
	document, err := ffi.Read[ffi.HardwareConfig](path)
	return HardwareConfig{document}, err
}

// Compile compiles a timed schedule for the Qblox clusters of a hardware configuration, and
// returns each cluster's instructions by cluster name, with the settings of the local
// oscillators outside the clusters.
//
// It fails with control.InvalidInput if the schedule cannot be played on the hardware, or if
// either is the zero value, and with control.Unsupported if it needs what qrace-control does not
// do yet.
func Compile(timed schedule.TimedSchedule, hardwareConfig HardwareConfig) (CompiledInstructions, error) {
	compiled, err := ffi.QbloxCompile(timed.Document(), hardwareConfig.Document())
	if err != nil {
		return CompiledInstructions{}, err
	}
	return readCompiled(compiled)
}

// CompileProgram compiles an OpenQASM 3 program for the Qblox clusters of a hardware
// configuration, to be run repetitions times, and returns each cluster's instructions by
// cluster name.
//
// It fails with control.InvalidInput if the program does not make sense or cannot be played
// on the hardware, and with control.Unsupported if it needs what qrace-control does not do yet.
// An error of the conversion names the line and the column of the program. One of a later
// stage has neither: it names an operation by its position in the timed schedule.
func CompileProgram(
	program string, deviceConfig schedule.DeviceConfig, hardwareConfig HardwareConfig, repetitions uint32,
) (CompiledInstructions, error) {
	return CompileProgramWith(program, deviceConfig, hardwareConfig, repetitions, qasm.Options{})
}

// CompileProgramWith compiles an OpenQASM 3 program as CompileProgram does, with the values
// of its inputs and the files it includes.
func CompileProgramWith(
	program string,
	deviceConfig schedule.DeviceConfig,
	hardwareConfig HardwareConfig,
	repetitions uint32,
	options qasm.Options,
) (CompiledInstructions, error) {
	given, err := options.Build()
	if err != nil {
		return CompiledInstructions{}, err
	}
	compiled, err := ffi.Compile(
		program, deviceConfig.Document(), hardwareConfig.Document(), repetitions, given,
	)
	if err != nil {
		return CompiledInstructions{}, err
	}
	return readCompiled(compiled)
}

// readCompiled has each cluster's instructions held by the library, as compiled.
func readCompiled(compiled ffi.Document[ffi.CompiledInstructions]) (CompiledInstructions, error) {
	names, err := ffi.ClusterNames(compiled)
	if err != nil {
		return CompiledInstructions{}, err
	}
	instructions := CompiledInstructions{Clusters: make(map[string]ClusterInstructions, len(names))}
	if instructions.Generic, err = ffi.Generic(compiled); err != nil {
		return CompiledInstructions{}, err
	}
	for _, name := range names {
		document, err := ffi.Cluster(compiled, name)
		if err != nil {
			return CompiledInstructions{}, err
		}
		instructions.Clusters[name] = newInstructions(document)
	}
	return instructions, nil
}

// CompiledInstructions is everything needed to run a schedule.
type CompiledInstructions struct {
	// Clusters is each cluster's instructions, by cluster name.
	Clusters map[string]ClusterInstructions
	// Generic is what to set the local oscillators outside the clusters to, which qrace-control
	// does not drive: by the name of the oscillator, a dot, and what is set, such as
	// "lo0.frequency" in hertz and "lo0.power". It is empty if no port is wired through one.
	Generic map[string]float64
}

// genericName is what the settings of the instruments qrace-control does not drive are under.
const genericName = "generic"

// MarshalJSON writes the instructions as the library does: the clusters by name, and beside
// them "generic", if there are such settings.
func (compiled CompiledInstructions) MarshalJSON() ([]byte, error) {
	written := make(map[string]any, len(compiled.Clusters)+1)
	for name, cluster := range compiled.Clusters {
		written[name] = cluster
	}
	if len(compiled.Generic) > 0 {
		written[genericName] = compiled.Generic
	}
	return json.Marshal(written)
}

// UnmarshalJSON reads the instructions as the library writes them, each cluster's read and
// checked by the library.
func (compiled *CompiledInstructions) UnmarshalJSON(text []byte) error {
	var entries map[string]json.RawMessage
	if err := json.Unmarshal(text, &entries); err != nil {
		return err
	}
	read := CompiledInstructions{
		Clusters: make(map[string]ClusterInstructions, len(entries)),
		Generic:  map[string]float64{},
	}
	for name, entry := range entries {
		if name == genericName {
			if err := input.DecodeInto(entry, &read.Generic); err != nil {
				return err
			}
			continue
		}
		var cluster ClusterInstructions
		if err := cluster.UnmarshalJSON(entry); err != nil {
			return err
		}
		read.Clusters[name] = cluster
	}
	*compiled = read
	return nil
}

// ClusterInstructions is everything one cluster needs to run a schedule, held by the library,
// which the Cluster's Prepare, Start, WaitDone and GetResults take as it is. It is made by
// compiling, or by ParseClusterInstructions, ReadClusterInstructions or NewClusterInstructions,
// which check it. It cannot change; View shows what it holds. The zero value holds none.
type ClusterInstructions struct{ state *instructionsState }

// instructionsState is behind a pointer, so that copies of the instructions share it.
type instructionsState struct {
	document ffi.Document[ffi.ClusterInstructions]
	// once reads the view, and err of reading it, the first time one is asked for, and makes
	// other goroutines that ask meanwhile wait.
	once sync.Once
	view ClusterView
	err  error
}

func newInstructions(document ffi.Document[ffi.ClusterInstructions]) ClusterInstructions {
	return ClusterInstructions{&instructionsState{document: document}}
}

// ParseClusterInstructions reads one cluster's instructions from JSON, as JSON writes them.
func ParseClusterInstructions(text string, format control.Format) (ClusterInstructions, error) {
	document, err := ffi.Parse[ffi.ClusterInstructions](text, format)
	if err != nil {
		return ClusterInstructions{}, err
	}
	return newInstructions(document), nil
}

// ReadClusterInstructions reads one cluster's instructions from a file ending in .json.
func ReadClusterInstructions(path string) (ClusterInstructions, error) {
	document, err := ffi.Read[ffi.ClusterInstructions](path)
	if err != nil {
		return ClusterInstructions{}, err
	}
	return newInstructions(document), nil
}

// NewClusterInstructions makes instructions of a view: of a View that was changed, say. The
// library reads and checks it as it does a file.
func NewClusterInstructions(view ClusterView) (ClusterInstructions, error) {
	document, err := ffi.New[ffi.ClusterInstructions](view)
	if err != nil {
		return ClusterInstructions{}, err
	}
	return newInstructions(document), nil
}

// View is what the instructions hold, as Go types. It is read from the library once, the first
// time it is asked for, and every copy of the instructions shares it: change it only to make
// new instructions with NewClusterInstructions, which does not change these.
func (instructions ClusterInstructions) View() (ClusterView, error) {
	state := instructions.state
	if state == nil {
		return ClusterView{}, input.Invalid("the zero qblox.ClusterInstructions holds none")
	}
	state.once.Do(func() {
		var text string
		if text, state.err = state.document.JSON(); state.err == nil {
			state.view, state.err = input.Decode[ClusterView]([]byte(text))
		}
	})
	return state.view, state.err
}

// JSON is the instructions as the library writes them.
func (instructions ClusterInstructions) JSON() (string, error) {
	return instructions.document().JSON()
}

// MarshalJSON writes the instructions as the library does.
func (instructions ClusterInstructions) MarshalJSON() ([]byte, error) {
	return instructions.document().MarshalJSON()
}

// UnmarshalJSON has the library read and check instructions.
func (instructions *ClusterInstructions) UnmarshalJSON(text []byte) error {
	read, err := ParseClusterInstructions(string(text), control.JSON)
	*instructions = read
	return err
}

// document is the library's instructions; the zero Document for the zero value.
func (instructions ClusterInstructions) document() ffi.Document[ffi.ClusterInstructions] {
	if instructions.state == nil {
		return ffi.Document[ffi.ClusterInstructions]{}
	}
	return instructions.state.document
}

// ClusterView is what one cluster's instructions hold. It is a view of them: it is read from
// the library's JSON of the instructions, once.
type ClusterView struct {
	// Repetitions is how many times the schedule is run.
	Repetitions uint32          `json:"repetitions"`
	Settings    ClusterSettings `json:"settings"`
	// Modules is by slot.
	Modules map[uint32]ModuleInstructions `json:"modules"`
}

type ClusterSettings struct {
	ReferenceSource ReferenceSource `json:"reference_source"`
}

type ModuleInstructions struct {
	InstrumentType ModuleType     `json:"instrument_type"`
	Settings       ModuleSettings `json:"settings"`
	// Sequencers is by sequencer index.
	Sequencers map[uint32]SequencerInstructions `json:"sequencers"`
}

// ModuleSettings are named as in qblox-scheduler. A setting that is nil is left as it is on
// the module.
type ModuleSettings struct {
	// Offsets are in volts on a baseband module and in millivolts on an RF module.
	OffsetCh0PathI *float64 `json:"offset_ch0_path_I"`
	OffsetCh0PathQ *float64 `json:"offset_ch0_path_Q"`
	OffsetCh1PathI *float64 `json:"offset_ch1_path_I"`
	OffsetCh1PathQ *float64 `json:"offset_ch1_path_Q"`
	// Gains and attenuations are in decibels.
	In0Gain *int64 `json:"in0_gain"`
	In1Gain *int64 `json:"in1_gain"`
	// Local oscillator frequencies are in hertz.
	Lo0Freq *float64 `json:"lo0_freq"`
	Lo1Freq *float64 `json:"lo1_freq"`
	Out0Att *int64   `json:"out0_att"`
	Out1Att *int64   `json:"out1_att"`
	In0Att  *int64   `json:"in0_att"`
	// When the module calibrates the leakage of the local oscillator of an output by itself.
	Out0LoFreqCalTypeDefault LoCalibration `json:"out0_lo_freq_cal_type_default"`
	Out1LoFreqCalTypeDefault LoCalibration `json:"out1_lo_freq_cal_type_default"`
}

type SequencerInstructions struct {
	Settings SequencerSettings `json:"settings"`
	Sequence SequenceView      `json:"sequence"`
	// AcqHardwareMapping says where each acquisition of the schedule is on the sequencer.
	AcqHardwareMapping []AcquisitionMapping `json:"acq_hardware_mapping"`
}

// SequencerSettings are named as in qblox-scheduler.
type SequencerSettings struct {
	Port   string `json:"port"`
	Clock  string `json:"clock"`
	SyncEn bool   `json:"sync_en"`
	// ChannelName is the module channel the port is wired to, for example "complex_output_0".
	ChannelName string `json:"channel_name"`
	// ChannelNameMeasure is the input channel of a sequencer that acquires.
	ChannelNameMeasure     *string  `json:"channel_name_measure"`
	ConnectedOutputIndices []uint32 `json:"connected_output_indices"`
	ConnectedInputIndices  []uint32 `json:"connected_input_indices"`
	DefaultMarkers         uint32   `json:"default_markers"`
	NcoEn                  bool     `json:"nco_en"`
	// ModulationFreq is in hertz.
	ModulationFreq     *float64 `json:"modulation_freq"`
	InitOffsetAwgPathI float64  `json:"init_offset_awg_path_I"`
	InitOffsetAwgPathQ float64  `json:"init_offset_awg_path_Q"`
	InitGainAwgPathI   float64  `json:"init_gain_awg_path_I"`
	InitGainAwgPathQ   float64  `json:"init_gain_awg_path_Q"`
	// RealModeEnabled is whether a sequencer on a real output is in real mode.
	RealModeEnabled            bool     `json:"real_mode_enabled"`
	MixerCorrPhaseOffsetDegree *float64 `json:"mixer_corr_phase_offset_degree"`
	MixerCorrGainRatio         *float64 `json:"mixer_corr_gain_ratio"`
	// AutoSidebandCal is when the module calibrates the unwanted sideband of the sequencer by
	// itself.
	AutoSidebandCal SidebandCalibration `json:"auto_sideband_cal"`
	// IntegrationLengthAcq is in nanoseconds.
	IntegrationLengthAcq    *uint32  `json:"integration_length_acq"`
	ThresholdedAcqThreshold *float64 `json:"thresholded_acq_threshold"`
	// ThresholdedAcqRotation is in degrees.
	ThresholdedAcqRotation *float64 `json:"thresholded_acq_rotation"`
	// ThresholdedAcqTriggerWriteEn says whether the result of every acquisition is sent to
	// the trigger network, for a ConditionalOperation to play on.
	ThresholdedAcqTriggerWriteEn bool `json:"thresholded_acq_trigger_write_en"`
	// ThresholdedAcqTriggerWriteAddress is the address it is sent to, 1 to 15.
	ThresholdedAcqTriggerWriteAddress *uint32 `json:"thresholded_acq_trigger_write_address"`
	// ThresholdedAcqTriggerWriteInvert says whether a trigger is sent for a result of 0.
	ThresholdedAcqTriggerWriteInvert bool `json:"thresholded_acq_trigger_write_invert"`
	// ThresholdedAcqTriggerReadSettings is how the sequencer reads each address of the
	// trigger network that it plays on.
	ThresholdedAcqTriggerReadSettings map[uint32]TriggerReadSettings `json:"thresholded_acq_trigger_read_settings"`
	// NcoPropDelayComp is in nanoseconds.
	NcoPropDelayComp *int64 `json:"nco_prop_delay_comp"`
	// TtlAcqInputSelect is the real input whose triggers are counted, 0 or 1.
	TtlAcqInputSelect *uint32 `json:"ttl_acq_input_select"`
	// TtlAcqThreshold is what the input rises above to be a trigger, a fraction of its full
	// scale.
	TtlAcqThreshold *float64 `json:"ttl_acq_threshold"`
	// TtlAcqAutoBinIncrEn says whether a count of triggers is kept as a distribution.
	TtlAcqAutoBinIncrEn *bool `json:"ttl_acq_auto_bin_incr_en"`
	// Timetag is what a sequencer of a QTM has beside; nil on another module.
	Timetag *TimetagSettings `json:"timetag,omitempty"`
}

// TimetagSettings are the settings of the channel of a QTM that a sequencer is on.
type TimetagSettings struct {
	// AnalogThreshold is the volts above which an input is high.
	AnalogThreshold *float64 `json:"analog_threshold"`
	// TimeSource is which trigger of a window is its time tag.
	TimeSource *TimeSource `json:"time_source"`
	// TimeRef is what the time is counted from.
	TimeRef *TimeRef `json:"time_ref"`
	// TimeRefChannel is the channel whose first trigger the time is counted from, for the
	// TimeRef "port".
	TimeRefChannel *uint32 `json:"time_ref_channel"`
	// ScopeTraceType is what the scope of the channel records, if the sequencer acquires a
	// trace.
	ScopeTraceType *ScopeTraceType `json:"scope_trace_type"`
	// TraceAcqDuration is the nanoseconds a Trace lasts.
	TraceAcqDuration *uint32 `json:"trace_acq_duration"`
	// The address a trigger is sent to when a count is below the low threshold, and when it
	// is at or above the high one; 0 for none.
	ThresholdedAcqTriggerWriteAddressLow    uint32  `json:"thresholded_acq_trigger_write_address_low"`
	ThresholdedAcqTriggerWriteAddressHigh   uint32  `json:"thresholded_acq_trigger_write_address_high"`
	ThresholdedAcqTriggerWriteThresholdLow  *uint32 `json:"thresholded_acq_trigger_write_threshold_low"`
	ThresholdedAcqTriggerWriteThresholdHigh *uint32 `json:"thresholded_acq_trigger_write_threshold_high"`
}

// TriggerReadSettings says when a sequencer takes an address of the trigger network to have
// triggered.
type TriggerReadSettings struct {
	// ThresholdedAcqTriggerInvert says whether it has triggered when fewer triggers were
	// counted than the count, and not when as many or more were.
	ThresholdedAcqTriggerInvert bool `json:"thresholded_acq_trigger_invert"`
	// ThresholdedAcqTriggerCount is how many triggers are counted before it has triggered.
	ThresholdedAcqTriggerCount uint32 `json:"thresholded_acq_trigger_count"`
}

// AcquisitionMapping says where an acquisition of the schedule is on its sequencer.
type AcquisitionMapping struct {
	AcqLabel string              `json:"acq_label"`
	Protocol AcquisitionProtocol `json:"protocol"`
	// QbloxAcqIndex is the acquisition's index on the sequencer, and its name there as text.
	QbloxAcqIndex uint32  `json:"qblox_acq_index"`
	BinMode       BinMode `json:"bin_mode"`
	// QbloxAcqBin is the bin of the first repetition; a trace has no bins.
	QbloxAcqBin uint32 `json:"qblox_acq_bin"`
	// BinsPerRepetition is, in BinModeAppend, how far apart the bins of successive
	// repetitions are. It is 0 otherwise.
	BinsPerRepetition uint32 `json:"bins_per_repetition"`
	// CountThreshold is, of a ThresholdedTriggerCount, what count is a 1. It is nil otherwise.
	CountThreshold *CountThreshold `json:"count_threshold,omitempty"`
}

// CountThreshold is the count of triggers that a thresholded count is 1 for.
type CountThreshold struct {
	Threshold uint32 `json:"threshold"`
	// Condition is whether 1 is that many triggers or more, or fewer.
	Condition TriggerCondition `json:"condition"`
}

// ReferenceSource is where a cluster takes its 10 MHz reference from.
type ReferenceSource string

const (
	ReferenceInternal ReferenceSource = "internal"
	ReferenceExternal ReferenceSource = "external"
)

// ModuleType is the type of a module of a cluster, as a hardware configuration names it.
type ModuleType string

const (
	ModuleQCM   ModuleType = "QCM"
	ModuleQRM   ModuleType = "QRM"
	ModuleQCMRF ModuleType = "QCM_RF"
	ModuleQRMRF ModuleType = "QRM_RF"
	// ModuleQRC is a module qrace-control does not compile for.
	ModuleQRC ModuleType = "QRC"
	ModuleQTM ModuleType = "QTM"
	// ModuleQSM is a module qrace-control does not compile for.
	ModuleQSM ModuleType = "QSM"
)

// LoCalibration is when a module calibrates the leakage of the local oscillator of an output by
// itself, as it is prepared. It then sets the offsets of that output.
type LoCalibration string

const (
	LoCalibrationOff                  LoCalibration = "off"
	LoCalibrationOnLoFreqChange       LoCalibration = "on_lo_freq_change"
	LoCalibrationOnLoIntermFreqChange LoCalibration = "on_lo_interm_freq_change"
)

// SidebandCalibration is when a module calibrates the unwanted sideband of a sequencer by
// itself, as it is prepared. It then sets the mixer corrections of the sequencer.
type SidebandCalibration string

const (
	SidebandCalibrationOff                SidebandCalibration = "off"
	SidebandCalibrationOnIntermFreqChange SidebandCalibration = "on_interm_freq_change"
)

// TimeSource is which trigger of a window a time tag is the time of.
type TimeSource string

const (
	TimeSourceFirst  TimeSource = "first"
	TimeSourceSecond TimeSource = "second"
	TimeSourceLast   TimeSource = "last"
)

// TimeRef is what the time of a time tag is counted from.
type TimeRef string

const (
	// TimeRefStart is the start of the window.
	TimeRefStart TimeRef = "start"
	// TimeRefEnd is the end of the window.
	TimeRefEnd TimeRef = "end"
	// TimeRefFirst is the first trigger of the window.
	TimeRefFirst TimeRef = "first"
	// TimeRefTimestamp is the last Timestamp operation on the port.
	TimeRefTimestamp TimeRef = "timestamp"
	// TimeRefPort is the first trigger on another channel, TimeRefChannel.
	TimeRefPort TimeRef = "port"
)

// ScopeTraceType is what the scope of a channel of a QTM records.
type ScopeTraceType string

const (
	// ScopeTraceScope is the level of the input, a sample each nanosecond.
	ScopeTraceScope ScopeTraceType = "scope"
	// ScopeTraceTimetag is the times of the triggers.
	ScopeTraceTimetag ScopeTraceType = "timetag"
)

// TriggerCondition is whether a thresholded count of triggers is 1 for fewer triggers than its
// threshold, or for as many or more.
type TriggerCondition string

const (
	TriggerLessThan           TriggerCondition = "less_than"
	TriggerGreaterThanEqualTo TriggerCondition = "greater_than_equal_to"
)
