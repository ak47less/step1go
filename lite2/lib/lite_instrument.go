package lib

import (
	"fmt"

	"github.com/ak47less/step1go/lite2/webaudioapi"
)

type Instrument interface {
	Dispatch(events ...*MidiEvent) error

	GetOutput() webaudioapi.AudioNode
}

type InstrumentLoader interface {
	LoadInstrument(h *InstrumentHolder) (*InstrumentHolder, error)
}

type InstrumentSelector struct {
	Name   string
	Label  string
	Preset string
}

type InstrumentContext struct {
	Engine Engine
}

type InstrumentParams struct {
	Selector InstrumentSelector

	Context *InstrumentContext

	Channel MixerChannel
}

type InstrumentFactory interface {
	CreateInstrument(ip *InstrumentParams) (*InstrumentHolder, error)
}

type InstrumentProvider interface {
	ListRegistrations() []*InstrumentRegistration
}

type InstrumentInfo interface {
	GetInstrumentInfo() *InstrumentRegistration
}

type InstrumentRegistration struct {
	Selector InstrumentSelector

	Factory InstrumentFactory

	Provider InstrumentProvider
}

type InstrumentManager interface {
	FindRegistration(sel *InstrumentSelector, use_default bool) (*InstrumentRegistration, error)

	ListInstruments() []*InstrumentSelector

	GetDefault() InstrumentSelector
}

type InstrumentRegistry interface {
	Register(provider InstrumentProvider) error
}

////////////////////////////////////////////////////////////////////////////////

func NewInstrumentRegistry() InstrumentRegistry {

	reg := new(innerInstrumentRegistry)
	man := new(innerInstrumentManager)
	ctx := new(innerInstrumentRegContext)

	ctx.manager = man
	ctx.registry = reg

	man.context = ctx
	reg.context = ctx

	return ctx.registry
}

////////////////////////////////////////////////////////////////////////////////

type DefaultInstrumentLoader struct {
}

// LoadInstrument implements [InstrumentLoader].
func (inst *DefaultInstrumentLoader) LoadInstrument(h *InstrumentHolder) (*InstrumentHolder, error) {

	if inst == nil || h == nil {
		return nil, fmt.Errorf("param(s) is nil")
	}

	if h.Instrument != nil {
		return h, nil
	}

	if h.Instrument == nil && h.Factory != nil {
		err := inst.innerLoadWithFactory(h, h.Factory)
		if err != nil {
			return nil, err
		}
	}

	if h.Instrument == nil && h.Provider != nil {
		err := inst.innerLoadWithProvider(h, h.Provider)
		if err != nil {
			return nil, err
		}
	}

	if h.Instrument == nil && h.Context != nil {
		err := inst.innerLoadWithContext(h, h.Context)
		if err != nil {
			return nil, err
		}
	}

	if h.Instrument == nil {
		return nil, fmt.Errorf("no required params to load Instrument")
	}

	return inst.innerInvokeOnLoad(h)
}

func (inst *DefaultInstrumentLoader) innerLoadWithFactory(h *InstrumentHolder, factory InstrumentFactory) error {

	ip := new(InstrumentParams)

	ip.Selector = h.Selector
	ip.Channel = h.Channel
	ip.Context = h.Context

	h2, err := factory.CreateInstrument(ip)
	if err == nil && h2 != nil {
		*h = *h2
	}
	return err
}

func (inst *DefaultInstrumentLoader) innerLoadWithProvider(h *InstrumentHolder, pro InstrumentProvider) error {

	list := pro.ListRegistrations()

	for _, item := range list {
		if item == nil {
			continue
		}
		if item.Factory == nil {
			continue
		}
		h.Provider = pro
		h.Factory = item.Factory
		return inst.innerLoadWithFactory(h, h.Factory)
	}

	return fmt.Errorf("no factory in the InstrumentProvider")
}

func (inst *DefaultInstrumentLoader) innerLoadWithContext(h *InstrumentHolder, ic *InstrumentContext) error {

	if inst == nil || h == nil || ic == nil {
		return fmt.Errorf("DefaultInstrumentLoader.innerLoadWithContext() : params is nil")
	}

	ec := ic.Engine.GetEngineContext()
	im := ec.AC.InstrumentManager
	info := &h.Selector

	reg, err := im.FindRegistration(info, true)
	if err != nil {
		return err
	}

	h.Selector = reg.Selector
	h.Provider = reg.Provider
	h.Factory = reg.Factory

	return inst.innerLoadWithFactory(h, h.Factory)
}

func (inst *DefaultInstrumentLoader) innerInvokeOnLoad(h *InstrumentHolder) (*InstrumentHolder, error) {

	if inst == nil || h == nil {
		return nil, fmt.Errorf("DefaultInstrumentLoader.innerInvokeOnLoad(): params is nil")
	}

	instr := h.Instrument
	on := h.OnLoad

	if instr == nil || on == nil {
		return h, nil
	}

	err := on(h)
	if err != nil {
		return nil, err
	}

	return h, nil
}

func (inst *DefaultInstrumentLoader) _impl() InstrumentLoader {
	return inst
}

////////////////////////////////////////////////////////////////////////////////

type InstrumentHolder struct {
	Selector InstrumentSelector

	Context *InstrumentContext

	Instrument Instrument

	Factory InstrumentFactory

	Provider InstrumentProvider

	Loader InstrumentLoader

	Channel MixerChannel

	OnLoad func(h *InstrumentHolder) error

	OnUnload func(h *InstrumentHolder) error
}

func (inst *InstrumentHolder) Load() error {

	if inst == nil {
		return fmt.Errorf("instance of InstrumentHolder is nil")
	}

	loader := inst.Loader
	instr := inst.Instrument

	if instr != nil {
		return nil
	}

	if loader == nil {
		loader = new(DefaultInstrumentLoader)
		inst.Loader = loader
	}

	h2, err := loader.LoadInstrument(inst)
	if err != nil {
		return err
	}

	*inst = *h2

	return nil
}

func (inst *InstrumentHolder) Unload() error {

	if inst == nil {
		return nil
	}

	instr := inst.Instrument
	on := inst.OnUnload

	defer func() {
		inst.Instrument = nil
		inst.OnUnload = nil
		inst.OnLoad = nil
	}()

	if instr == nil {
		return nil
	}

	if on != nil {
		return on(inst)
	}

	return nil
}

////////////////////////////////////////////////////////////////////////////////
// EOF
