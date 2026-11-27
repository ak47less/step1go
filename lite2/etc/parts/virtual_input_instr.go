package parts

import (
	"fmt"

	"github.com/ak47less/step1go/lite2/lib"
	"github.com/ak47less/step1go/lite2/webaudioapi"
)

func CreateVirtualInstrument() lib.Instrument {
	impl := new(innerVirtualInstrumentImpl)
	return impl
}

////////////////////////////////////////////////////////////////////////////////

type innerVirtualInstrumentImpl struct {
	ac     *lib.ApplicationContext
	holder *lib.InstrumentHolder
}

// Dispatch implements [lib.Instrument].
func (inst *innerVirtualInstrumentImpl) Dispatch(events ...*lib.MidiEvent) error {

	holder := inst.holder

	if inst.innerNeedReload(holder) {
		h2, err := inst.innerReload()
		if err != nil {
			return err
		}

		if h2.Instrument == nil {
			return fmt.Errorf("holder.Instrument is nil")
		}

		holder = h2
		inst.holder = h2
	}

	return holder.Instrument.Dispatch(events...)
}

// GetOutput implements [lib.Instrument].
func (inst *innerVirtualInstrumentImpl) GetOutput() webaudioapi.AudioNode {
	panic("unsupported: innerVirtualInstrumentImpl.GetOutput() method")
}

func (inst *innerVirtualInstrumentImpl) init(ctx *lib.ApplicationContext) error {

	inst.ac = ctx

	ec := ctx.EngineContext
	ec.Instrument = inst

	return nil
}

func (inst *innerVirtualInstrumentImpl) innerOnInit(ac *lib.ApplicationContext) error {
	return inst.init(ac)
}

func (inst *innerVirtualInstrumentImpl) innerGetCurrentTrack() (*lib.Track, error) {
	cube := &inst.ac.SequencerContext.Cube
	return cube.GetCurrentTrack()
}

func (inst *innerVirtualInstrumentImpl) innerReload() (*lib.InstrumentHolder, error) {

	track, err := inst.innerGetCurrentTrack()
	if err != nil {
		return nil, err
	}

	holder := &track.InstrumentHolder

	if holder.Instrument == nil {
		err = holder.Load()
		if err != nil {
			return nil, err
		}
	}

	return holder, nil
}

func (inst *innerVirtualInstrumentImpl) innerNeedReload(holder *lib.InstrumentHolder) bool {

	if holder == nil {
		return true
	}

	if holder.Instrument == nil {
		return true
	}

	return false
}

// GetLifeCycle implements [lib.Life].
func (inst *innerVirtualInstrumentImpl) GetLifeCycle() *lib.LifeCycle {
	lc := &lib.LifeCycle{
		OnInit: inst.innerOnInit,
	}
	return lc
}

func (inst *innerVirtualInstrumentImpl) _impl() (lib.Instrument, lib.Life) {
	return inst, inst
}

////////////////////////////////////////////////////////////////////////////////
// EOF
