package lib

////////////////////////////////////////////////////////////////////////////////

type View interface {
	IsEngineRunning() bool
}

type Controller interface {
	StartEngine() error
	StopEngine() error

	Play() error
	Pause() error
	Resume() error
	Record() error
	Stop() error
}

////////////////////////////////////////////////////////////////////////////////

func NewMVC() *MVC {
	return new(MVC)
}

////////////////////////////////////////////////////////////////////////////////

type MVC struct {
}

// GetLifeCycle implements [Life].
func (inst *MVC) GetLifeCycle() *LifeCycle {
	return &LifeCycle{
		OnInit: inst.innerOnInit,
	}
}

func (inst *MVC) innerOnInit(ac *ApplicationContext) error {

	ac.View = &innerView{
		context: ac,
	}

	ac.Controller = &innerController{
		context: ac,
	}

	return nil
}

func (inst *MVC) _impl() Life {
	return inst
}

////////////////////////////////////////////////////////////////////////////////

type innerView struct {
	context *ApplicationContext
}

// IsEngineRunning implements [View].
func (inst *innerView) IsEngineRunning() bool {

	ec := inst.context.EngineContext
	started := ec.Started
	stopped := ec.Stopped
	stopping := ec.Stopping

	return started && (!stopped) && (!stopping)
}

func (inst *innerView) _impl() View {
	return inst
}

////////////////////////////////////////////////////////////////////////////////

type innerController struct {
	context *ApplicationContext
}

// Pause implements [Controller].
func (inst *innerController) Pause() error {
	return inst.context.Transport.Pause()
}

// Play implements [Controller].
func (inst *innerController) Play() error {
	return inst.context.Transport.Play()
}

// Record implements [Controller].
func (inst *innerController) Record() error {
	return inst.context.Transport.Record()
}

// Resume implements [Controller].
func (inst *innerController) Resume() error {
	return inst.context.Transport.Resume()
}

// StartEngine implements [Controller].
func (inst *innerController) StartEngine() error {
	return inst.context.Engine.Start()
}

// Stop implements [Controller].
func (inst *innerController) Stop() error {
	return inst.context.Transport.Stop()
}

// StopEngine implements [Controller].
func (inst *innerController) StopEngine() error {
	return inst.context.Engine.Stop()
}

func (inst *innerController) _impl() Controller {
	return inst
}

////////////////////////////////////////////////////////////////////////////////
// EOF
