package parts

import "github.com/ak47less/step1go/lite2/lib"

type CubeInitializer struct {
	ac *lib.ApplicationContext
}

// GetLifeCycle implements [lib.Life].
func (inst *CubeInitializer) GetLifeCycle() *lib.LifeCycle {
	return &lib.LifeCycle{
		Order:    0,
		OnInit:   inst.innerOnInit,
		OnCreate: inst.innerOnCreate,
	}
}

func (inst *CubeInitializer) innerOnInit(ac *lib.ApplicationContext) error {
	inst.ac = ac
	return nil
}

func (inst *CubeInitializer) innerOnCreate() error {

	ac := inst.ac
	ctr := ac.Controller
	ctr.SetBPM(90)
	ctr.SetSPB(4)
	ctr.SetFPS(25)

	return inst.innerInitTracks()
}

func (inst *CubeInitializer) innerInitTracks() error {

	cube := &inst.ac.SequencerContext.Cube
	all := cube.Buffers.TrackBuffer
	im := inst.ac.InstrumentManager
	mixer := inst.ac.Mixer

	sel := im.GetDefault()
	ic := &lib.InstrumentContext{
		Engine: inst.ac.Engine,
	}

	for _, track := range all {
		ih := &track.InstrumentHolder
		name := track.Name
		chl, err := mixer.OpenChannel(lib.MixerChannelName(name))
		if err != nil {
			return err
		}
		track.MixerChannel = chl
		ih.Channel = chl
		ih.Context = ic
		ih.Selector = sel
	}

	return nil
}

func (inst *CubeInitializer) _impl() lib.Life {
	return inst
}
