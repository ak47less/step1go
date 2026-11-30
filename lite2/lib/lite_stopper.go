package lib

import "time"

type Stopper interface {
	Stop() error
}

////////////////////////////////////////////////////////////////////////////////

func NewStopper() Stopper {
	return new(innerStopper)
}

////////////////////////////////////////////////////////////////////////////////

type innerStopper struct {
	context *ApplicationContext

	enableWaitLoop bool
}

// Stop implements [Stopper].
func (inst *innerStopper) Stop() error {

	ec := inst.context.EngineContext
	ec.Stopping = true

	return nil
}

// GetLifeCycle implements [Life].
func (inst *innerStopper) GetLifeCycle() *LifeCycle {
	return &LifeCycle{
		Order:     9999,
		OnInit:    inst.innerOnInit,
		OnCreate:  inst.innerOnCreate,
		OnStart:   inst.innerOnStart,
		OnLoop:    inst.innerOnRunLoop,
		OnStop:    inst.innerOnStop,
		OnDestroy: inst.innerOnDestroy,
	}
}

func (inst *innerStopper) innerOnInit(ac *ApplicationContext) error {

	pt := ac.Properties.Getter()
	pt = pt.Required()

	ac.Stopper = inst

	inst.context = ac
	inst.enableWaitLoop = pt.GetBool("stopper.wait-loop.enabled")

	return pt.Error()
}

func (inst *innerStopper) innerOnCreate() error {
	return nil
}

func (inst *innerStopper) innerOnStart() error {
	return nil
}

func (inst *innerStopper) innerOnRunLoop() error {

	if inst.enableWaitLoop {
		return inst.innerWaitForStopping()
	}

	return nil
}

func (inst *innerStopper) innerOnStop() error {

	ec := inst.context.EngineContext
	ec.Stopped = true

	return nil
}

func (inst *innerStopper) innerOnDestroy() error {
	return nil
}

func (inst *innerStopper) innerWaitForStopping() error {

	ec := inst.context.EngineContext
	interval := time.Second

	for {
		if ec.Stopping || ec.Stopped {
			break
		}
		time.Sleep(interval)
	}

	return nil
}

func (inst *innerStopper) _impl() (Stopper, Life) {
	return inst, inst
}

////////////////////////////////////////////////////////////////////////////////
// EOF
