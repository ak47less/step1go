package lib

import (
	"io"

	"github.com/ak47less/step1go/lite2/webaudioapi"
)

type MixerChannelName string

const (
	MixerChannelNameMaster = "master"
)

type Mixer interface {
	Update(ctx *ApplicationContext)

	CountChannels() int

	ListChannelNames() []MixerChannelName

	GetChannel(name MixerChannelName) (MixerChannel, error)

	OpenChannel(name MixerChannelName) (MixerChannel, error)

	CloseChannel(chl MixerChannel) error

	GetMasterChannel() MixerChannel
}

type MixerChannel interface {
	io.Closer

	ResetLevelMax()

	// getters

	GetInfo(dst *MixerChannelInfo) *MixerChannelInfo

	GetInput() webaudioapi.AudioNode

	GetOutput() webaudioapi.AudioNode

	// 获取电平 (高速) 值
	GetLevelHF() LevelDB

	// 获取电平 (低速) 值
	GetLevelLF() LevelDB

	// 获取电平最大值
	GetLevelMax() LevelDB

	// setters

	SetLabel(label string)

	SetIndex(index int)

	SetGain(gain GainDB)

	SetSolo(sole bool)

	SetMute(mute bool)

	Enable(en bool)
}

type MixerChannelInfo struct {
	Name MixerChannelName

	Label string

	Enabled bool

	Solo bool

	Mute bool

	Gain GainDB

	Index int

	LevelHF  LevelDB
	LevelLF  LevelDB
	LevelMax LevelDB
}

// type MixerChannelHolder interface {
// 	GetChannel() (MixerChannel, error)
// }

// type MixerChannelLoader interface {
// 	LoadChannel() (MixerChannel, error)
// }
