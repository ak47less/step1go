package lib

import (
	"fmt"
	"math"
	"reflect"
	"strings"
	"sync"

	"github.com/ak47less/step1go/lite2/webaudioapi"
)

////////////////////////////////////////////////////////////////////////////////

func NewMixer() Mixer {
	mixer := new(innerMixer)
	mixer.init()
	return mixer
}

////////////////////////////////////////////////////////////////////////////////

type innerMixer struct {
	mu sync.RWMutex

	context *ApplicationContext
	audio   webaudioapi.AudioContext

	channels map[MixerChannelName]*innerMixerChannel
	order    []*innerMixerChannel
	master   *innerMixerChannel
}

// ListChannelNames implements [Mixer].
func (inst *innerMixer) ListChannelNames() []MixerChannelName {

	mu := &inst.mu
	mu.RLock()
	defer mu.RUnlock()

	src := inst.order
	dst := make([]MixerChannelName, 0)

	for _, chl := range src {
		if chl == nil {
			continue
		}
		name := chl.info.Name
		if name == "" {
			continue
		}
		dst = append(dst, name)
	}

	return dst
}

func (inst *innerMixer) init() {
	if inst == nil {
		return
	}

	inst.channels = make(map[MixerChannelName]*innerMixerChannel)
	inst.order = make([]*innerMixerChannel, 0)
	inst.master = newInnerMixerChannel(inst, MixerChannelNameMaster, 0)
	inst.channels[MixerChannelNameMaster] = inst.master
	inst.order = append(inst.order, inst.master)
}

// CloseChannel implements [Mixer].
func (inst *innerMixer) CloseChannel(chl MixerChannel) error {
	if inst == nil {
		return fmt.Errorf("mixer is nil")
	}
	if innerIsNil(chl) {
		return fmt.Errorf("mixer channel is nil")
	}

	src, ok := chl.(*innerMixerChannel)
	if !ok || src == nil {
		return fmt.Errorf("unsupported mixer channel type %T", chl)
	}

	inst.mu.Lock()
	defer inst.mu.Unlock()

	src.mu.RLock()
	owner := src.mixer
	name := src.info.Name
	src.mu.RUnlock()

	if owner != inst {
		return fmt.Errorf("mixer channel %q belongs to another mixer", name)
	}
	if src == inst.master {
		return fmt.Errorf("master mixer channel cannot be closed")
	}

	current := inst.channels[name]
	if current == nil || current != src {
		// Closing an already closed channel is harmless.
		return nil
	}

	delete(inst.channels, name)
	for index, item := range inst.order {
		if item == src {
			inst.order = append(inst.order[:index], inst.order[index+1:]...)
			break
		}
	}
	src.innerCloseLocked()
	inst.innerRefreshGainsLocked()
	return nil
}

// CountChannels implements [Mixer].
func (inst *innerMixer) CountChannels() int {
	if inst == nil {
		return 0
	}

	inst.mu.RLock()
	defer inst.mu.RUnlock()
	return len(inst.order)
}

// GetChannel implements [Mixer].
func (inst *innerMixer) GetChannel(name MixerChannelName) (MixerChannel, error) {
	if inst == nil {
		return nil, fmt.Errorf("mixer is nil")
	}
	if innerIsBlankMixerChannelName(name) {
		return nil, fmt.Errorf("mixer channel name is empty")
	}

	inst.mu.RLock()
	defer inst.mu.RUnlock()

	chl := inst.channels[name]
	if chl == nil {
		return nil, fmt.Errorf("mixer channel %q not found", name)
	}
	return chl, nil
}

// GetMasterChannel implements [Mixer].
func (inst *innerMixer) GetMasterChannel() MixerChannel {
	if inst == nil {
		return nil
	}

	inst.mu.RLock()
	defer inst.mu.RUnlock()
	if inst.master == nil {
		return nil
	}
	return inst.master
}

// OpenChannel implements [Mixer].
func (inst *innerMixer) OpenChannel(name MixerChannelName) (MixerChannel, error) {
	if inst == nil {
		return nil, fmt.Errorf("mixer is nil")
	}
	if innerIsBlankMixerChannelName(name) {
		return nil, fmt.Errorf("mixer channel name is empty")
	}

	inst.mu.Lock()
	defer inst.mu.Unlock()

	if chl := inst.channels[name]; chl != nil {
		return chl, nil
	}

	index := inst.innerNextChannelIndexLocked()
	chl := newInnerMixerChannel(inst, name, index)
	inst.channels[name] = chl
	inst.order = append(inst.order, chl)
	inst.innerBindChannelLocked(chl)
	inst.innerRefreshGainsLocked()
	return chl, nil
}

// Update implements [Mixer].
func (inst *innerMixer) Update(ctx *ApplicationContext) {
	if inst == nil {
		return
	}

	var audio webaudioapi.AudioContext
	if ctx != nil && ctx.EngineContext != nil {
		audio = ctx.EngineContext.AudioContext
	}

	inst.mu.Lock()
	defer inst.mu.Unlock()

	if ctx != nil {
		inst.context = ctx
		ctx.Mixer = inst
	}
	if audio == nil {
		return
	}

	if inst.master == nil {
		inst.master = newInnerMixerChannel(inst, MixerChannelNameMaster, 0)
		if inst.channels == nil {
			inst.channels = make(map[MixerChannelName]*innerMixerChannel)
		}
		inst.channels[MixerChannelNameMaster] = inst.master
		inst.order = append(inst.order, inst.master)
	}

	if inst.audio == nil || inst.master.node == nil || !innerSameAudioContext(inst.audio, audio) {
		for _, chl := range inst.order {
			chl.innerDisconnectLocked()
		}
		inst.audio = audio
	}

	// The master channel must be bound first so that every other channel can
	// connect its output to the master input.
	inst.innerBindChannelLocked(inst.master)
	for _, chl := range inst.order {
		if chl != inst.master {
			inst.innerBindChannelLocked(chl)
		}
	}

	inst.innerRefreshGainsLocked()
}

// GetLifeCycle implements [Life].
func (inst *innerMixer) GetLifeCycle() *LifeCycle {
	return &LifeCycle{
		OnInit:   inst.innerOnInit,
		OnCreate: inst.innerOnCreate,
		OnStart:  inst.innerOnStart,
	}
}

func (inst *innerMixer) innerOnInit(ctx *ApplicationContext) error {
	if ctx == nil {
		return fmt.Errorf("application context is nil")
	}
	inst.Update(ctx)
	return nil
}

func (inst *innerMixer) innerOnCreate() error {
	if inst == nil {
		return fmt.Errorf("mixer is nil")
	}
	return inst.innerUpdateFromContext()
}

func (inst *innerMixer) innerOnStart() error {
	if inst == nil {
		return fmt.Errorf("mixer is nil")
	}
	return inst.innerUpdateFromContext()
}

func (inst *innerMixer) innerUpdateFromContext() error {
	inst.mu.RLock()
	ctx := inst.context
	inst.mu.RUnlock()
	inst.Update(ctx)
	return nil
}

func (inst *innerMixer) _impl() (Mixer, Life) {
	return inst, inst
}

////////////////////////////////////////////////////////////////////////////////

type innerMixerChannel struct {
	mixer *innerMixer

	mu       sync.RWMutex
	info     MixerChannelInfo
	node     webaudioapi.GainNode
	analyser webaudioapi.AnalyserNode
	closed   bool

	levelReady   bool
	levelHF      LevelDB
	levelLF      LevelDB
	levelMax     LevelDB
	levelSamples []float32
}

// SetLabel implements [MixerChannel].
func (inst *innerMixerChannel) SetLabel(label string) {
	if inst == nil {
		return
	}
	inst.info.Label = label
}

const (
	innerMixerLevelSilence       LevelDB = -100
	innerMixerLevelLFAttackRate  float64 = 0.9
	innerMixerLevelLFReleaseRate float64 = 0.08
)

func newInnerMixerChannel(
	mixer *innerMixer,
	name MixerChannelName,
	index int,
) *innerMixerChannel {
	return &innerMixerChannel{
		mixer: mixer,
		info: MixerChannelInfo{
			Name:    name,
			Label:   string(name),
			Enabled: true,
			Gain:    0,
			Index:   index,
		},
		levelHF:  innerMixerLevelSilence,
		levelLF:  innerMixerLevelSilence,
		levelMax: innerMixerLevelSilence,
	}
}

// Close implements [io.Closer].
func (inst *innerMixerChannel) Close() error {
	if inst == nil || inst.mixer == nil {
		return fmt.Errorf("mixer channel is nil")
	}
	return inst.mixer.CloseChannel(inst)
}

// GetInfo implements [MixerChannel].
func (inst *innerMixerChannel) GetInfo(dst *MixerChannelInfo) *MixerChannelInfo {
	if inst == nil {
		return nil
	}
	if dst == nil {
		dst = new(MixerChannelInfo)
	}

	inst.mu.RLock()
	*dst = inst.info
	inst.mu.RUnlock()
	return dst
}

// GetInput implements [MixerChannel].
func (inst *innerMixerChannel) GetInput() webaudioapi.AudioNode {
	if inst == nil {
		return nil
	}

	inst.mu.RLock()
	defer inst.mu.RUnlock()
	if inst.node == nil {
		return nil
	}
	return inst.node
}

// GetOutput implements [MixerChannel].
func (inst *innerMixerChannel) GetOutput() webaudioapi.AudioNode {
	if inst == nil {
		return nil
	}

	inst.mu.RLock()
	defer inst.mu.RUnlock()
	if !innerIsNil(inst.analyser) {
		return inst.analyser
	}
	if inst.node != nil {
		return inst.node
	}
	return nil
}

// ResetLevelMax implements [MixerChannel].
func (inst *innerMixerChannel) ResetLevelMax() {
	if inst == nil {
		return
	}

	inst.mu.Lock()
	inst.innerAdvanceLevelLocked(false)
	inst.levelMax = inst.levelHF
	inst.mu.Unlock()
}

// GetLevelHF implements [MixerChannel].
func (inst *innerMixerChannel) GetLevelHF() LevelDB {
	if inst == nil {
		return innerMixerLevelSilence
	}

	inst.mu.Lock()
	inst.innerAdvanceLevelLocked(false)
	level := inst.levelHF
	inst.mu.Unlock()
	return level
}

// GetLevelLF implements [MixerChannel].
func (inst *innerMixerChannel) GetLevelLF() LevelDB {
	if inst == nil {
		return innerMixerLevelSilence
	}

	inst.mu.Lock()
	inst.innerAdvanceLevelLocked(true)
	level := inst.levelLF
	inst.mu.Unlock()
	return level
}

// GetLevelMax implements [MixerChannel].
func (inst *innerMixerChannel) GetLevelMax() LevelDB {
	if inst == nil {
		return innerMixerLevelSilence
	}

	inst.mu.Lock()
	inst.innerAdvanceLevelLocked(false)
	level := inst.levelMax
	inst.mu.Unlock()
	return level
}

// SetIndex implements [MixerChannel].
func (inst *innerMixerChannel) SetIndex(index int) {
	if inst == nil {
		return
	}
	inst.mu.Lock()
	inst.info.Index = index
	inst.mu.Unlock()
}

// SetGain implements [MixerChannel].
func (inst *innerMixerChannel) SetGain(gain GainDB) {
	if inst == nil || inst.mixer == nil {
		return
	}

	inst.mixer.mu.Lock()
	inst.mu.Lock()
	if !inst.closed {
		inst.info.Gain = gain
	}
	inst.mu.Unlock()
	inst.mixer.innerRefreshGainsLocked()
	inst.mixer.mu.Unlock()
}

// SetSolo implements [MixerChannel].
func (inst *innerMixerChannel) SetSolo(solo bool) {
	if inst == nil || inst.mixer == nil {
		return
	}

	inst.mixer.mu.Lock()
	inst.mu.Lock()
	if !inst.closed {
		inst.info.Solo = solo
	}
	inst.mu.Unlock()
	inst.mixer.innerRefreshGainsLocked()
	inst.mixer.mu.Unlock()
}

// SetMute implements [MixerChannel].
func (inst *innerMixerChannel) SetMute(mute bool) {
	if inst == nil || inst.mixer == nil {
		return
	}

	inst.mixer.mu.Lock()
	inst.mu.Lock()
	if !inst.closed {
		inst.info.Mute = mute
	}
	inst.mu.Unlock()
	inst.mixer.innerRefreshGainsLocked()
	inst.mixer.mu.Unlock()
}

// Enable implements [MixerChannel].
func (inst *innerMixerChannel) Enable(enabled bool) {
	if inst == nil || inst.mixer == nil {
		return
	}

	inst.mixer.mu.Lock()
	inst.mu.Lock()
	if !inst.closed {
		inst.info.Enabled = enabled
	}
	inst.mu.Unlock()
	inst.mixer.innerRefreshGainsLocked()
	inst.mixer.mu.Unlock()
}

func (inst *innerMixer) innerNextChannelIndexLocked() int {
	used := make(map[int]struct{}, len(inst.order))
	for _, chl := range inst.order {
		chl.mu.RLock()
		used[chl.info.Index] = struct{}{}
		chl.mu.RUnlock()
	}

	for index := 1; ; index++ {
		if _, ok := used[index]; !ok {
			return index
		}
	}
}

func (inst *innerMixer) innerBindChannelLocked(chl *innerMixerChannel) {
	if inst == nil || chl == nil || inst.audio == nil {
		return
	}

	chl.mu.Lock()
	defer chl.mu.Unlock()
	if chl.closed || chl.node != nil {
		return
	}

	node := inst.audio.CreateGain()
	if innerIsNil(node) {
		return
	}

	analyser := inst.audio.CreateAnalyser()
	chl.node = node
	if !innerIsNil(analyser) {
		chl.analyser = analyser
		analyser.SetSmoothingTimeConstant(0)
		node.Connect(analyser)
	}

	var target webaudioapi.AudioNode
	if chl == inst.master {
		if destination := inst.audio.GetDestination(); !innerIsNil(destination) {
			target = destination
		}
	} else if inst.master != nil && !innerIsNil(inst.master.node) {
		target = inst.master.node
	}

	if !innerIsNil(chl.analyser) {
		if !innerIsNil(target) {
			chl.analyser.Connect(target)
		}
	} else if !innerIsNil(target) {
		node.Connect(target)
	}
}

func (inst *innerMixerChannel) innerDisconnectLocked() {
	inst.mu.Lock()
	if inst.node != nil {
		inst.node.Disconnect()
		inst.node = nil
	}
	if !innerIsNil(inst.analyser) {
		inst.analyser.Disconnect()
		inst.analyser = nil
	}
	inst.innerResetLevelLocked()
	inst.mu.Unlock()
}

func (inst *innerMixerChannel) innerCloseLocked() {
	if inst == nil {
		return
	}

	inst.mu.Lock()
	if inst.closed {
		inst.mu.Unlock()
		return
	}
	inst.closed = true
	if inst.node != nil {
		inst.node.Disconnect()
		inst.node = nil
	}
	if !innerIsNil(inst.analyser) {
		inst.analyser.Disconnect()
		inst.analyser = nil
	}
	inst.innerResetLevelLocked()
	inst.mu.Unlock()
}

func (inst *innerMixerChannel) innerAdvanceLevelLocked(smoothLF bool) {
	level := inst.innerReadLevelLocked()
	if !inst.levelReady {
		inst.levelReady = true
		inst.levelHF = level
		inst.levelLF = level
		inst.levelMax = level
		return
	}

	// HF reports the latest analyser peak. LF behaves like an envelope
	// follower: rises quickly but decays slowly. Max is a peak hold until
	// ResetLevelMax is called.
	inst.levelHF = level
	if smoothLF {
		rate := innerMixerLevelLFReleaseRate
		if level > inst.levelLF {
			rate = innerMixerLevelLFAttackRate
		}
		inst.levelLF += LevelDB(float64(level-inst.levelLF) * rate)
	}
	if level > inst.levelMax {
		inst.levelMax = level
	}
}

func (inst *innerMixerChannel) innerReadLevelLocked() LevelDB {
	if innerIsNil(inst.analyser) {
		return innerMixerLevelSilence
	}

	count := inst.analyser.GetFFTSize()
	if count <= 0 {
		return innerMixerLevelSilence
	}
	if cap(inst.levelSamples) < count {
		inst.levelSamples = make([]float32, count)
	} else {
		inst.levelSamples = inst.levelSamples[:count]
	}

	inst.analyser.GetFloatTimeDomainData(inst.levelSamples)
	peak := float64(0)
	for _, value := range inst.levelSamples {
		sample := math.Abs(float64(value))
		if math.IsNaN(sample) || math.IsInf(sample, 0) {
			continue
		}
		if sample > peak {
			peak = sample
		}
	}
	if peak <= 0 {
		return innerMixerLevelSilence
	}
	level := LevelDB(20 * math.Log10(peak))
	if level < innerMixerLevelSilence {
		return innerMixerLevelSilence
	}
	return level
}

func (inst *innerMixerChannel) innerResetLevelLocked() {
	inst.levelReady = false
	inst.levelHF = innerMixerLevelSilence
	inst.levelLF = innerMixerLevelSilence
	inst.levelMax = innerMixerLevelSilence
	inst.levelSamples = inst.levelSamples[:0]
}

func (inst *innerMixer) innerRefreshGainsLocked() {
	if inst == nil {
		return
	}

	hasSolo := false
	for _, chl := range inst.order {
		if chl == inst.master {
			continue
		}
		chl.mu.RLock()
		if !chl.closed && chl.info.Solo {
			hasSolo = true
		}
		chl.mu.RUnlock()
		if hasSolo {
			break
		}
	}

	for _, chl := range inst.order {
		chl.mu.Lock()
		if chl.node != nil {
			audible := chl.info.Enabled && !chl.info.Mute
			if chl != inst.master && hasSolo && !chl.info.Solo {
				audible = false
			}

			value := 0.0
			if audible {
				value = float64(chl.info.Gain.Rate())
			}
			if param := chl.node.GetGain(); !innerIsNil(param) {
				param.SetValue(value)
			}
		}
		chl.mu.Unlock()
	}
}

func innerIsBlankMixerChannelName(name MixerChannelName) bool {
	return strings.TrimSpace(string(name)) == ""
}

func innerSameAudioContext(a, b webaudioapi.AudioContext) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	if reflect.TypeOf(a) != reflect.TypeOf(b) {
		return false
	}
	if !reflect.TypeOf(a).Comparable() {
		return false
	}
	return a == b
}

////////////////////////////////////////////////////////////////////////////////
