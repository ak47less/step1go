package lib

import (
	"fmt"

	"github.com/ak47less/step1go/lite2/core"
)

////////////////////////////////////////////////////////////////////////////////

// 这是引擎的总视图
type View interface {
	IsEngineRunning() bool

	GetSPB() core.StepsPerBeat

	GetBPM() core.BPM

	GetFPS() core.FPS

	GetTrackByName(name TrackName) (*Track, error)

	GetTrackByIndex(index TrackIndex) (*Track, error)

	ListTracks() []*Track

	ListInstruments() []*InstrumentSelector
}

// 这是引擎的总控制器
type Controller interface {
	StartEngine() error
	StopEngine() error
	RestartEngine() error

	Play() error
	Pause() error
	Resume() error
	Record() error
	Stop() error

	SetSPB(spb core.StepsPerBeat) error

	SetBPM(bpm core.BPM) error

	SetFPS(fps core.FPS) error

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

// GetSPB implements [View].
func (inst *innerView) GetSPB() core.StepsPerBeat {
	sc := inst.context.SessionContext
	main_section := sc.Session.GetMainSection()
	return main_section.SPB
}

// GetBPM implements [View].
func (inst *innerView) GetBPM() core.BPM {
	sc := inst.context.SessionContext
	section := sc.Session.GetMainSection()
	return section.BPM
}

// GetFPS implements [View].
func (inst *innerView) GetFPS() core.FPS {
	sc := inst.context.SessionContext
	return sc.FPS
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

func (inst *innerController) innerUpdateStepTimeline(bpm core.BPM, spb core.StepsPerBeat) error {

	tls := &inst.context.EngineContext.Timelines
	tl_step := tls.Step
	x := float32(bpm) * float32(spb)

	const (
		min = 10
		max = 100000
	)
	if x < min {
		x = min
	}
	if x > max {
		x = max
	}

	tl_step.Length = 60 / TimeLength(x)
	return nil
}

// SetSPB implements [Controller].
func (inst *innerController) SetSPB(spb core.StepsPerBeat) error {

	const (
		min = 1
		max = 100
	)
	if spb < min {
		spb = min
	}
	if spb > max {
		spb = max
	}

	sc := inst.context.SessionContext
	section := sc.Session.GetMainSection()
	section.SPB = spb

	return inst.innerUpdateStepTimeline(section.BPM, section.SPB)
}

// SetBPM implements [Controller].
func (inst *innerController) SetBPM(bpm core.BPM) error {

	const (
		min = 10
		max = 1024
	)
	if bpm < min {
		bpm = min
	}
	if bpm > max {
		bpm = max
	}

	sc := inst.context.SessionContext
	section := sc.Session.GetMainSection()

	section.BPM = bpm

	return inst.innerUpdateStepTimeline(section.BPM, section.SPB)
}

// SetFPS implements [Controller].
func (inst *innerController) SetFPS(fps core.FPS) error {

	const min = 1
	if fps < min {
		fps = min
	}

	tls := &inst.context.EngineContext.Timelines
	tl := tls.Frame
	sc := inst.context.SessionContext

	sc.FPS = fps
	tl.Length = TimeLength(1 / fps)

	return nil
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
