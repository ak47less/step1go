package lib

import "fmt"

////////////////////////////////////////////////////////////////////////////////

type View interface {
	IsEngineRunning() bool

	GetTrackByName(name TrackName) (*Track, error)

	GetTrackByIndex(index TrackIndex) (*Track, error)

	ListTracks() []*Track

	ListInstruments() []*InstrumentSelector
}

type Controller interface {
	StartEngine() error
	StopEngine() error
	RestartEngine() error

	Play() error
	Pause() error
	Resume() error
	Record() error
	Stop() error

	Seek(position *RelativePosition) error

	SelectInstrumentForTrack(track_name TrackName, sel *InstrumentSelector) error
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

	view := &innerView{
		context: ac,
	}

	ctrl := &innerController{
		context: ac,
		view:    view,
	}

	ac.View = view
	ac.Controller = ctrl

	return nil
}

func (inst *MVC) _impl() Life {
	return inst
}

////////////////////////////////////////////////////////////////////////////////

type innerView struct {
	context *ApplicationContext
}

// ListTracks implements [View].
func (inst *innerView) ListTracks() []*Track {
	cube := &inst.context.SequencerContext.Cube
	return cube.Tracks
}

// GetTrackByIndex implements [View].
func (inst *innerView) GetTrackByIndex(index TrackIndex) (*Track, error) {
	cube := &inst.context.SequencerContext.Cube
	all := cube.Buffers.TrackBuffer
	return all.GetTrack(int(index))
}

// GetTrackByName implements [View].
func (inst *innerView) GetTrackByName(name TrackName) (*Track, error) {

	if name == "" {
		return nil, fmt.Errorf("param: 'name' of track is empty")
	}

	cube := &inst.context.SequencerContext.Cube
	all := cube.Tracks

	for _, tr := range all {
		if tr == nil {
			continue
		}
		if tr.Name == name {
			return tr, nil
		}
	}

	return nil, fmt.Errorf("no track with name '%s'", name)
}

// ListInstruments implements [View].
func (inst *innerView) ListInstruments() []*InstrumentSelector {
	im := inst.context.InstrumentManager
	return im.ListInstruments()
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
	view    View
}

// SelectInstrumentForTrack implements [Controller].
func (inst *innerController) SelectInstrumentForTrack(track_name TrackName, sel *InstrumentSelector) error {

	if inst == nil {
		return fmt.Errorf("controller is nil")
	}

	if sel == nil {
		return fmt.Errorf("param: 'selector' (InstrumentSelector) is nil")
	}

	tr, err := inst.view.GetTrackByName(track_name)
	if err != nil {
		return err
	}

	if tr == nil {
		return fmt.Errorf("var 'track' is nil")
	}

	current := &tr.InstrumentHolder
	candidate := InstrumentHolder{
		Selector: *sel,
		Context:  current.Context,
		Loader:   current.Loader,
		Channel:  current.Channel,
	}
	if err := candidate.Load(); err != nil {
		return err
	}

	if err := current.Unload(); err != nil {
		_ = candidate.Unload()
		return err
	}

	*current = candidate
	return nil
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

// RestartEngine implements [Controller].
func (inst *innerController) RestartEngine() error {
	return inst.context.Engine.Restart()
}

// Seek implements [Controller].
func (inst *innerController) Seek(position *RelativePosition) error {
	return inst.context.Transport.Seek(position)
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
