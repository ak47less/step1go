package lib

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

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

func (inst *innerInstrumentRegistry) innerLoadDefaultInfo() (*InstrumentSelector, error) {

	ac := inst.context.ac
	info := new(InstrumentSelector)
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
func (inst *innerInstrumentManager) GetDefault() InstrumentSelector {
	var dst InstrumentSelector
	src := inst.context.theDefault
	if src != nil {
		dst = *src
	}
	return dst
}

// FindRegistration implements [InstrumentManager].
func (inst *innerInstrumentManager) FindRegistration(info *InstrumentSelector, use_default bool) (*InstrumentRegistration, error) {

	c, err := inst.context.getcache()
	if err != nil {
		return nil, err
	}

	var info2 InstrumentSelector
	if info == nil {
		info2 = inst.GetDefault()
		info = &info2
	}

	key := c.getKey(info)
	ir, err := c.find(key)

	if ir == nil && use_default {
		info2 = inst.GetDefault()
		info = &info2
		key = c.getKey(info)
		ir, err = c.find(key)
	}

	return ir, err
}

// ListInstruments implements [InstrumentManager].
func (inst *innerInstrumentManager) ListInstruments() []*InstrumentSelector {

	dst := make([]*InstrumentSelector, 0)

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

		item2 := new(InstrumentSelector)
		*item2 = item1.Selector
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

func (inst *innerInstrumentRegCache) getKey(info *InstrumentSelector) innerInstrumentRegKey {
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

	key := inst.getKey(&reg.Selector)
	inst.table[key] = reg
	return nil
}

////////////////////////////////////////////////////////////////////////////////

type innerInstrumentRegContext struct {
	ac         *ApplicationContext
	manager    InstrumentManager
	registry   InstrumentRegistry
	cache      *innerInstrumentRegCache
	theDefault *InstrumentSelector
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
