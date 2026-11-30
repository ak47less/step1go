package lib

import (
	"github.com/ak47less/step1go/common"
	"github.com/ak47less/step1go/lite2/core"
)

////////////////////////////////////////////////////////////////////////////////

func NewSequencerTrigger() Life {
	return new(innerSequencerTrigger)
}

////////////////////////////////////////////////////////////////////////////////

type innerSequencerTrigger struct {
	context *SequencerContext
	logger  core.Logger
}

// GetLifeCycle implements [Life].
func (inst *innerSequencerTrigger) GetLifeCycle() *LifeCycle {
	return &LifeCycle{
		OnInit:   inst.innerOnInit,
		OnCreate: inst.innerOnCreate,
		OnStart:  inst.innerOnStart,
	}
}

func (inst *innerSequencerTrigger) innerOnInit(ac *ApplicationContext) error {
	inst.context = ac.SequencerContext
	return nil
}

func (inst *innerSequencerTrigger) innerOnCreate() error {

	var clock Clock
	ctx := inst.context
	clock = ctx.AC.Clock

	obs := &ClockObserver{
		ID:       0,
		Clock:    clock,
		Priority: 0,
		Preload:  true,
		Unit:     ClockUnitStep,
		Handler:  inst.innerOnStepClock,
	}

	inst.logger = ctx.AC.Logger

	clock.AddObserver(obs)

	return nil
}

func (inst *innerSequencerTrigger) innerOnStart() error {
	return nil
}

func (inst *innerSequencerTrigger) innerOnStepClock(ce *ClockEvent) error {

	ctx := inst.context
	real_ap := ce.Realtime
	this_ap := ce.Thistime
	logger := inst.logger
	cube := &ctx.Cube
	cells := cube.Cells

	track_list := cube.Tracks
	step_list := cube.Steps

	step_pos := StepPosition(ce.Index)
	step_cnt := step_list.Length()
	step_idx := step_pos.Remainder(StepCount(step_cnt))
	step_tl := ctx.AC.EngineContext.Timelines.Step
	step_len := step_tl.Length

	step := step_list.GetStep(step_idx)
	bank, err := cube.GetCurrentBank()

	if err != nil {
		return err
	}

	if bank == nil || step == nil {
		return nil
	}

	var coor CellCoordinate
	is_log_trace_enabled := logger.IsLevelEnabled(common.LogLevelTrace)

	for _, track := range track_list {
		if track == nil {
			continue
		}

		coor.BankIndex = bank.Index
		coor.StepIndex = step.Index
		coor.TrackIndex = track.Index

		cell, err := cells.GetCell(coor)
		if err != nil {
			continue
		}

		if is_log_trace_enabled {
			logger.Trace("[on_cube_cell  bank:%d  step:%d  track:%d ]", cell.BankIndex, cell.StepIndex, cell.TrackIndex)
		}

		inst.innerOnCell(cell, step_len, track, real_ap, this_ap)
	}

	// logger.Info("[on_step_clock step_idx:%d real_time:%f this_time:%f ]", step_idx, rt, tt)

	return nil
}

func (inst *innerSequencerTrigger) innerOnCell(cell *Cell, step_len TimeLength, track *Track, real_ap AbsolutePosition, this_ap AbsolutePosition) error {

	note1 := cell.Note
	ih := &track.InstrumentHolder
	instr := ih.Instrument
	chl := track.MidiChannel

	if instr == nil {
		ih.Load()
		instr = ih.Instrument
	}

	if instr == nil || note1 == nil {
		return nil
	}

	note2 := &MidiNotePre{}
	note2.Number = note1.Number
	note2.Velocity = note1.Velocity
	note2.TimeOn = this_ap
	note2.TimeOff = this_ap + AbsolutePosition(step_len)

	me := &MidiEvent{
		Type:    MET_NOTE_PRELOAD,
		Channel: chl,
		NotePre: note2,
	}

	return instr.Dispatch(me)
}

func (inst *innerSequencerTrigger) _impl() Life {
	return inst
}

////////////////////////////////////////////////////////////////////////////////
