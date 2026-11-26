package parts

import (
	"fmt"

	"github.com/ak47less/step1go/common"
	"github.com/ak47less/step1go/lite2/lib"
	"github.com/ak47less/step1go/lite2/webaudioapi"
)

func CreateVirtualInstrument() lib.Instrument {

	ctx := new(virtualInstrumentContext)
	holder := new(virtualInstrumentHolder)
	loader := new(virtualInstrumentInnerLoader)
	outer := new(virtualInstrumentOuter)

	ctx.holder = holder
	ctx.loader = loader
	ctx.outer = outer

	holder.context = ctx
	loader.context = ctx
	outer.context = ctx

	return outer
}

////////////////////////////////////////////////////////////////////////////////

type virtualInstrumentContext struct {
	ac     *lib.ApplicationContext
	loader lib.InstrumentLoader // to load inner
	holder lib.InstrumentHolder
	inner  lib.Instrument
	outer  lib.Instrument
}

func (inst *virtualInstrumentContext) loadInner() (lib.Instrument, error) {
	loader := inst.loader
	return loader.LoadInstrument(nil)
}

func (inst *virtualInstrumentContext) getInner() (lib.Instrument, error) {
	in := inst.inner
	if in == nil {
		var err error
		in, err = inst.loadInner()
		if err != nil {
			return nil, err
		}
		inst.inner = in
	}
	return in, nil
}

////////////////////////////////////////////////////////////////////////////////

type virtualInstrumentOuter struct {
	context *virtualInstrumentContext
}

// Dispatch implements [lib.Instrument].
func (inst *virtualInstrumentOuter) Dispatch(events ...*lib.MidiEvent) error {
	in, err := inst.context.getInner()
	if err != nil {
		return err
	}
	return in.Dispatch(events...)
}

// GetOutput implements [lib.Instrument].
func (inst *virtualInstrumentOuter) GetOutput() webaudioapi.AudioNode {

	in, err := inst.context.getInner()
	if err != nil {
		common.Log().Error("virtualInstrumentOuter.GetOutput() : %s", err.Error())
		return nil
	}

	if in == nil {
		return nil
	}

	return in.GetOutput()
}

func (inst *virtualInstrumentOuter) init(ctx *virtualInstrumentContext) error {

	inst.context = ctx

	ec := ctx.ac.EngineContext
	ec.Instrument = ctx.outer
	ec.InstrumentHolder = ctx.holder

	return nil
}

func (inst *virtualInstrumentOuter) innerOnInit(ac *lib.ApplicationContext) error {

	ctx := inst.context
	if ctx == nil {
		ctx = new(virtualInstrumentContext)
		inst.context = ctx
	}

	ctx.ac = ac

	return inst.init(ctx)
}

// GetLifeCycle implements [lib.Life].
func (inst *virtualInstrumentOuter) GetLifeCycle() *lib.LifeCycle {
	lc := &lib.LifeCycle{
		OnInit: inst.innerOnInit,
	}
	return lc
}

func (inst *virtualInstrumentOuter) _impl() (lib.Instrument, lib.Life) {
	return inst, inst
}

////////////////////////////////////////////////////////////////////////////////

type virtualInstrumentHolder struct {
	context *virtualInstrumentContext
}

// GetInstrument implements [lib.InstrumentHolder].
func (inst *virtualInstrumentHolder) GetInstrument() (lib.Instrument, error) {

	ac := inst.context.ac
	o1 := ac.EngineContext.Instrument
	o2 := inst.context.outer
	in := inst.context.inner

	if o1 == nil || o2 == nil || in == nil {

		// 触发 inner-loader

		in, err := inst.context.loadInner()
		if err != nil {
			return nil, err
		}

		o1 = inst.context.outer
		o2 = inst.context.outer

		inst.context.inner = in
		ac.EngineContext.Instrument = o1
	}

	if o1 == nil {
		return nil, fmt.Errorf("the virtualInstrumentHolder is used without initial")
	}

	return o1, nil
}

func (inst *virtualInstrumentHolder) _impl() lib.InstrumentHolder {
	return inst
}

////////////////////////////////////////////////////////////////////////////////

type virtualInstrumentInnerLoader struct {
	context *virtualInstrumentContext
}

// LoadInstrument implements [lib.InstrumentLoader].
func (inst *virtualInstrumentInnerLoader) LoadInstrument(info *lib.InstrumentInfo) (lib.Instrument, error) {

	ac := inst.context.ac
	im := ac.InstrumentManager
	ic := new(lib.InstrumentContext)
	ip := new(lib.InstrumentParams)

	if info == nil {
		info = im.GetDefault()
	}

	ireg, err := im.FindRegistration(info)
	if err != nil {
		return nil, err
	}

	ip.Context = ic
	ip.InstrumentInfo = ireg.InstrumentInfo

	return ireg.Factory.CreateInstrument(ip)
}

func (inst *virtualInstrumentInnerLoader) _impl() lib.InstrumentLoader {
	return inst
}

////////////////////////////////////////////////////////////////////////////////
// EOF
