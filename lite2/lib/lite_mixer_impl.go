package lib

////////////////////////////////////////////////////////////////////////////////

func NewMixer() Mixer {
	mixer := new(innerMixer)
	mixer.init()
	return mixer
}

////////////////////////////////////////////////////////////////////////////////

type innerMixer struct {
}

func (inst *innerMixer) init() {
	panic("unimplemented")
}

// CloseChannel implements [Mixer].
func (inst *innerMixer) CloseChannel(chl MixerChannel) error {
	panic("unimplemented")
}

// CountChannels implements [Mixer].
func (inst *innerMixer) CountChannels() int {
	panic("unimplemented")
}

// GetChannel implements [Mixer].
func (inst *innerMixer) GetChannel(name MixerChannelName) (MixerChannel, error) {
	panic("unimplemented")
}

// GetMasterChannel implements [Mixer].
func (inst *innerMixer) GetMasterChannel() MixerChannel {
	panic("unimplemented")
}

// OpenChannel implements [Mixer].
func (inst *innerMixer) OpenChannel(name MixerChannelName) (MixerChannel, error) {
	panic("unimplemented")
}

// Update implements [Mixer].
func (inst *innerMixer) Update(ctx *ApplicationContext) {
	panic("unimplemented")
}

func (inst *innerMixer) _impl() Mixer {
	return inst
}

////////////////////////////////////////////////////////////////////////////////
