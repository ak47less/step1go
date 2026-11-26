package lib

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/ak47less/step1go/lite2/webaudioapi"
)

type Instrument interface {
	Dispatch(events ...*MidiEvent) error

	GetOutput() webaudioapi.AudioNode
}

type InstrumentHolder interface {
	GetInstrument() (Instrument, error)
}

type InstrumentLoader interface {
	LoadInstrument(info *InstrumentInfo) (Instrument, error)
}

type InstrumentInfo struct {
	Name   string
	Label  string
	Preset string
}

type InstrumentContext struct {
	Engine Engine
}

type InstrumentParams struct {
	InstrumentInfo

	Context *InstrumentContext
}

type InstrumentFactory interface {
	CreateInstrument(ip *InstrumentParams) (Instrument, error)
}

type InstrumentProvider interface {
	ListRegistrations() []*InstrumentRegistration
}

type InstrumentRegistration struct {
	InstrumentInfo

	Factory InstrumentFactory

	Provider InstrumentProvider
}

type InstrumentManager interface {
	FindRegistration(info *InstrumentInfo) (*InstrumentRegistration, error)

	ListInstruments() []*InstrumentInfo

	GetDefault() *InstrumentInfo
}

type InstrumentRegistry interface {
	Register(provider InstrumentProvider) error
}

////////////////////////////////////////////////////////////////////////////////

// type AutoInstrumentRegistry struct {
// 	context *ApplicationContext
// }

// // GetLifeCycle implements [Life].
// func (inst *AutoInstrumentRegistry) GetLifeCycle() *LifeCycle {
// 	lc := &LifeCycle{
// 		OnInit:   inst.innerOnInit,
// 		OnCreate: inst.innerOnCreate,
// 	}
// 	return lc
// }

// func (inst *AutoInstrumentRegistry) innerOnInit(ac *ApplicationContext) error {
// 	inst.context = ac
// 	return nil
// }

// func (inst *AutoInstrumentRegistry) innerOnCreate() error {
// 	return inst.innerScanForInstruments()
// }

// func (inst *AutoInstrumentRegistry) innerScanForInstruments() error {

// 	src := inst.context.Parts
// 	namelist := src.ListNames()

// 	for _, name := range namelist {
// 		info, err := src.GetInfoByName(name)
// 		if err != nil {
// 			return err
// 		}
// 		part := info.Part
// 		provider, ok := part.(InstrumentProvider)
// 		if ok && provider != nil {
// 			err = inst.Register(provider)
// 			if err != nil {
// 				return err
// 			}
// 		}
// 	}

// 	return nil
// }

// // Register implements [InstrumentRegistry].
// func (inst *AutoInstrumentRegistry) Register(ip InstrumentProvider) error {
// 	panic("unimplemented")
// }

// func (inst *AutoInstrumentRegistry) _impl() (InstrumentRegistry, Life) {
// 	return inst, inst
// }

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

type innerInstrumentRegistry struct {
	context *innerInstrumentRegContext
}

// GetLifeCycle implements [Life].
func (inst *innerInstrumentRegistry) GetLifeCycle() *LifeCycle {
	return &LifeCycle{
		Order:    0,
		OnInit:   inst.innerOnInit,
		OnCreate: inst.innerOnCreate,
	}
}

// Register implements [InstrumentRegistry].
func (inst *innerInstrumentRegistry) Register(provider InstrumentProvider) error {
	c, err := inst.context.getcache()
	if err != nil {
		return err
	}
	return c.addProvider(provider)
}

func (inst *innerInstrumentRegistry) innerOnInit(ac *ApplicationContext) error {
	inst.context.ac = ac
	ac.InstrumentManager = inst.context.manager
	return nil
}

func (inst *innerInstrumentRegistry) innerOnCreate() error {

	info, err := inst.innerLoadDefaultInfo()
	if err != nil {
		return err
	}

	_, err = inst.context.getcache()
	if err != nil {
		return err
	}

	inst.context.theDefault = info
	return nil
}

func (inst *innerInstrumentRegistry) innerLoadDefaultInfo() (*InstrumentInfo, error) {

	ac := inst.context.ac
	info := new(InstrumentInfo)
	gett := ac.Properties.Getter().Required()

	const (
		keyDefaultName   = "instrument.default.name"
		keyDefaultLabel  = "instrument.default.label"
		keyDefaultPreset = "instrument.default.preset"
	)

	info.Name = gett.GetString(keyDefaultName)
	info.Label = gett.GetString(keyDefaultLabel)
	info.Preset = gett.GetString(keyDefaultPreset)

	err := gett.Error()
	if err != nil {
		return nil, err
	}

	return info, nil
}

func (inst *innerInstrumentRegistry) _impl() (InstrumentRegistry, Life) {
	return inst, inst
}

////////////////////////////////////////////////////////////////////////////////

type innerInstrumentManager struct {
	context *innerInstrumentRegContext
}

// GetDefault implements [InstrumentManager].
func (inst *innerInstrumentManager) GetDefault() *InstrumentInfo {
	dst := new(InstrumentInfo)
	src := inst.context.theDefault
	if src != nil {
		*dst = *src
	}
	return dst
}

// FindRegistration implements [InstrumentManager].
func (inst *innerInstrumentManager) FindRegistration(info *InstrumentInfo) (*InstrumentRegistration, error) {

	c, err := inst.context.getcache()
	if err != nil {
		return nil, err
	}

	key := c.getKey(info)
	return c.find(key)
}

// ListInstruments implements [InstrumentManager].
func (inst *innerInstrumentManager) ListInstruments() []*InstrumentInfo {

	dst := make([]*InstrumentInfo, 0)

	c, err := inst.context.getcache()
	if err != nil {
		return dst
	}

	mu := &c.mu
	mu.Lock()
	defer mu.Unlock()

	for _, item1 := range c.table {

		if item1 == nil {
			continue
		}

		item2 := new(InstrumentInfo)
		*item2 = item1.InstrumentInfo
		dst = append(dst, item2)
	}

	sort.Slice(dst, func(i, j int) bool {
		o1 := dst[i]
		o2 := dst[j]
		n := strings.Compare(o1.Label, o2.Label)
		return n < 0
	})

	return dst
}

func (inst *innerInstrumentManager) _impl() InstrumentManager {
	return inst
}

////////////////////////////////////////////////////////////////////////////////

type innerInstrumentRegKey string

type innerInstrumentRegCache struct {
	table map[innerInstrumentRegKey]*InstrumentRegistration
	mu    sync.Mutex
}

func (inst *innerInstrumentRegCache) find(key innerInstrumentRegKey) (*InstrumentRegistration, error) {

	mu := &inst.mu
	mu.Lock()
	defer mu.Unlock()

	item := inst.table[key]
	if item == nil {
		return nil, fmt.Errorf("no InstrumentRegistration with key '%s'", key)
	}
	return item, nil
}

func (inst *innerInstrumentRegCache) getKey(info *InstrumentInfo) innerInstrumentRegKey {
	if info == nil {
		return ""
	}
	str := info.Name + "#" + info.Preset
	return innerInstrumentRegKey(str)
}

func (inst *innerInstrumentRegCache) load(ctx *innerInstrumentRegContext) error {

	src := ctx.ac.Parts
	dst := inst.table
	mu := &inst.mu

	mu.Lock()
	defer mu.Unlock()

	if dst == nil {
		dst = make(map[innerInstrumentRegKey]*InstrumentRegistration)
		inst.table = dst
	}

	namelist := src.ListNames()

	for _, name := range namelist {

		pi, err := src.GetInfoByName(name)
		if err != nil {
			return err
		}

		err = inst.innerTryLoadItem(pi.Part)
		if err != nil {
			return err
		}
	}

	return nil
}

func (inst *innerInstrumentRegCache) innerTryLoadItem(item any) error {
	provider, ok := item.(InstrumentProvider)
	if ok {
		return inst.addProvider(provider)
	}
	return nil
}

func (inst *innerInstrumentRegCache) addProvider(p InstrumentProvider) error {
	tmp := p.ListRegistrations()
	for _, reg := range tmp {
		err := inst.addRegistration(reg)
		if err != nil {
			return err
		}
	}
	return nil
}

func (inst *innerInstrumentRegCache) addRegistration(reg *InstrumentRegistration) error {

	if inst == nil || reg == nil {
		return fmt.Errorf("param(s) is nil")
	}

	key := inst.getKey(&reg.InstrumentInfo)
	inst.table[key] = reg
	return nil
}

////////////////////////////////////////////////////////////////////////////////

type innerInstrumentRegContext struct {
	ac         *ApplicationContext
	manager    InstrumentManager
	registry   InstrumentRegistry
	cache      *innerInstrumentRegCache
	theDefault *InstrumentInfo
}

func (inst *innerInstrumentRegContext) getcache() (*innerInstrumentRegCache, error) {
	c := inst.cache
	if c == nil {
		c = new(innerInstrumentRegCache)
		err := c.load(inst)
		if err != nil {
			return nil, err
		}
		inst.cache = c
	}
	return c, nil
}

////////////////////////////////////////////////////////////////////////////////
// EOF
