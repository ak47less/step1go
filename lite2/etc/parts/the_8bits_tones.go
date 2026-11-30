package parts

import (
	"fmt"

	"github.com/ak47less/step1go/common"
	"github.com/ak47less/step1go/lite2/lib"
	"github.com/ak47less/step1go/lite2/webaudioapi"
)

const (
	the8BitsPresetNoise    = "noise"
	the8BitsPresetSawtooth = "sawtooth"
	the8BitsPresetSine     = "sine"
	the8BitsPresetSquare   = "square"
	the8BitsPresetTriangle = "triangle"
)

////////////////////////////////////////////////////////////////////////////////

type The8BitsInstrumentProvider struct {
}

// ListRegistrations implements [lib.InstrumentProvider].
func (inst *The8BitsInstrumentProvider) ListRegistrations() []*lib.InstrumentRegistration {

	// 方波(高音), 三角波(中音), 锯齿波(bass), 噪声(节奏)

	const name = "the8bits"
	factory := new(inner8BitsInstrumentFactory)
	factory.provider = inst

	noise := &lib.InstrumentRegistration{
		Selector: lib.InstrumentSelector{
			Name:   name,
			Preset: the8BitsPresetNoise,
			Label:  name + "(noise)",
		},
		Factory:  factory,
		Provider: inst,
	}

	sawtooth := &lib.InstrumentRegistration{
		Selector: lib.InstrumentSelector{
			Name:   name,
			Preset: the8BitsPresetSawtooth,
			Label:  name + "(sawtooth)",
		},
		Factory:  factory,
		Provider: inst,
	}

	sine := &lib.InstrumentRegistration{
		Selector: lib.InstrumentSelector{
			Name:   name,
			Preset: the8BitsPresetSine,
			Label:  name + "(sine)",
		},
		Factory:  factory,
		Provider: inst,
	}

	square := &lib.InstrumentRegistration{
		Selector: lib.InstrumentSelector{
			Name:   name,
			Preset: the8BitsPresetSquare,
			Label:  name + "(square)",
		},
		Factory:  factory,
		Provider: inst,
	}

	triangle := &lib.InstrumentRegistration{
		Selector: lib.InstrumentSelector{
			Name:   name,
			Preset: the8BitsPresetTriangle,
			Label:  name + "(triangle)",
		},
		Factory:  factory,
		Provider: inst,
	}

	return []*lib.InstrumentRegistration{noise, sawtooth, sine, square, triangle}
}

func (inst *The8BitsInstrumentProvider) _impl() lib.InstrumentProvider {
	return inst
}

////////////////////////////////////////////////////////////////////////////////

type inner8BitsInstrumentFactory struct {
	provider lib.InstrumentProvider
}

// CreateInstrument implements [lib.InstrumentFactory].
func (inst *inner8BitsInstrumentFactory) CreateInstrument(ip *lib.InstrumentParams) (*lib.InstrumentHolder, error) {

	if ip == nil {
		return nil, fmt.Errorf("InstrumentParams is nil")
	}

	instrument := &inner8BitsInstrumentImpl{}

	holder := &lib.InstrumentHolder{

		Instrument: instrument,
		Factory:    inst,
		Provider:   inst.provider,
		Selector:   ip.Selector,
		Context:    ip.Context,
		Channel:    ip.Channel,

		OnLoad:   instrument.onload,
		OnUnload: instrument.onunload,
	}

	instrument.oscType = inst.innerGetOscillatorType(ip.Selector.Preset)

	engine := ip.Context.Engine
	err := instrument.init(engine.GetEngineContext())
	if err != nil {
		return nil, err
	}

	return holder, nil
}

func (inst *inner8BitsInstrumentFactory) innerGetOscillatorType(preset string) webaudioapi.OscillatorType {
	switch preset {

	case the8BitsPresetNoise:
		return webaudioapi.OscillatorTypeCustom

	case the8BitsPresetSawtooth:
		return webaudioapi.OscillatorTypeSawtooth

	case the8BitsPresetSine:
		return webaudioapi.OscillatorTypeSine

	case the8BitsPresetSquare:
		return webaudioapi.OscillatorTypeSquare

	case the8BitsPresetTriangle:
		return webaudioapi.OscillatorTypeTriangle
	}
	return webaudioapi.OscillatorTypeSawtooth
}

func (inst *inner8BitsInstrumentFactory) _impl() lib.InstrumentFactory {
	return inst
}

////////////////////////////////////////////////////////////////////////////////

type inner8BitsInstrumentNoteHolder struct {
	gain  webaudioapi.GainNode
	osc   webaudioapi.OscillatorNode
	audio webaudioapi.AudioContext
}

func (inst *inner8BitsInstrumentNoteHolder) init(instr *inner8BitsInstrumentImpl, note *lib.MidiNote) {

	audio := instr.audio
	dst := instr.out
	otype := instr.oscType

	var pi common.PitchInfo
	note.Number.GetInfo(&pi)
	freq := pi.Frequency
	velocity := float64(note.Velocity) / 100.0

	osc := audio.CreateOscillator()
	gain := audio.CreateGain()

	osc.SetType(otype)
	osc.GetFrequency().SetValue(float64(freq))
	osc.GetDetune().SetValue(0)

	gain.GetGain().SetValue(velocity)

	// connect

	osc.Connect(gain)
	gain.Connect(dst)

	inst.gain = gain
	inst.osc = osc
	inst.audio = audio
}

func (inst *inner8BitsInstrumentNoteHolder) start() {
	now := inst.audio.GetCurrentTime()
	inst.osc.Start(now)
}

func (inst *inner8BitsInstrumentNoteHolder) stop() {
	now := inst.audio.GetCurrentTime()
	inst.osc.Stop(now)
}

func (inst *inner8BitsInstrumentNoteHolder) preload(t1, t2 webaudioapi.Seconds) {
	osc := inst.osc
	osc.Start(t1)
	osc.Stop(t2)
}

////////////////////////////////////////////////////////////////////////////////

type inner8BitsInstrumentImpl struct {
	context *lib.EngineContext

	out     webaudioapi.GainNode
	audio   webaudioapi.AudioContext
	oscType webaudioapi.OscillatorType

	keys [128]*inner8BitsInstrumentNoteHolder
}

// Dispatch implements [lib.Instrument].
func (inst *inner8BitsInstrumentImpl) Dispatch(events ...*lib.MidiEvent) error {

	for _, evt := range events {
		err := inst.innerHandleEvent(evt)
		if err != nil {
			return err
		}
	}

	return nil
}

func (inst *inner8BitsInstrumentImpl) innerHandleEventNoteOnOff(e *lib.MidiEvent, on bool) error {

	if inst == nil || e == nil {
		return nil
	}

	note1 := e.NoteOn
	note2 := e.NoteOff
	note := note1
	if on {
		note = note1
	} else {
		note = note2
	}
	if note == nil {
		return nil
	}

	key := int(note.Number)
	key_count := len(inst.keys)
	if key < 0 || key_count <= key {
		return fmt.Errorf("bad midi-key-number: %d", key)
	}

	var holder *inner8BitsInstrumentNoteHolder
	if on {
		holder = new(inner8BitsInstrumentNoteHolder)
		holder.init(inst, note)
	}

	older := inst.keys[key]
	inst.keys[key] = holder

	if older != nil {
		older.stop()
	}
	if holder != nil {
		holder.start()
	}

	return nil
}

func (inst *inner8BitsInstrumentImpl) innerHandleEventNotePre(e *lib.MidiEvent) error {

	note := e.NotePre
	engine := inst.context.Engine

	if note == nil {
		return nil
	}

	t1 := engine.ToRawSeconds(note.TimeOn)
	t2 := engine.ToRawSeconds(note.TimeOff)

	holder := new(inner8BitsInstrumentNoteHolder)
	holder.init(inst, &note.MidiNote)
	holder.preload(t1, t2)

	return nil
}

func (inst *inner8BitsInstrumentImpl) innerHandleEvent(e *lib.MidiEvent) error {
	etype := e.Type
	switch etype {

	case lib.MET_NOTE_ON:
		return inst.innerHandleEventNoteOnOff(e, true)

	case lib.MET_NOTE_OFF:
		return inst.innerHandleEventNoteOnOff(e, false)

	case lib.MET_NOTE_PRELOAD:
		return inst.innerHandleEventNotePre(e)

	case lib.MET_CC:
	}
	return nil
}

// GetOutput implements [lib.Instrument].
func (inst *inner8BitsInstrumentImpl) GetOutput() webaudioapi.AudioNode {
	return inst.out
}

func (inst *inner8BitsInstrumentImpl) init(ec *lib.EngineContext) error {

	audio := ec.AudioContext
	node1 := audio.CreateGain()

	node1.GetGain().SetValue(0.5)

	inst.out = node1
	inst.audio = audio
	inst.context = ec

	return nil
}

func (inst *inner8BitsInstrumentImpl) onload(h *lib.InstrumentHolder) error {

	chl := h.Channel
	node1 := inst.out
	node2 := chl.GetInput()

	if node1 != nil && node2 != nil {
		node1.Connect(node2)
	}

	return nil
}

func (inst *inner8BitsInstrumentImpl) onunload(h *lib.InstrumentHolder) error {

	node1 := inst.out

	if node1 != nil {
		node1.Disconnect()
	}

	return nil
}

func (inst *inner8BitsInstrumentImpl) _impl() lib.Instrument {
	return inst
}

////////////////////////////////////////////////////////////////////////////////
// EOF
