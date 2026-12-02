package lib

import (
	"fmt"

	"github.com/ak47less/step1go/lite2/core"
)

////////////////////////////////////////////////////////////////////////////////

type TrackIndex uint

type TrackType int

type TrackName string

////////////////////////////////////////////////////////////////////////////////

const (
	TrackTypeNone TrackType = iota

	TrackTypeAudio
	TrackTypeMIDI
	TrackTypeChord
)

////////////////////////////////////////////////////////////////////////////////

type Track struct {
	Cube *Cube

	Enabled bool

	Index TrackIndex

	Name TrackName

	Type TrackType

	Label string

	Description string

	Order int

	MidiChannel core.MidiChannelNum

	InstrumentHolder InstrumentHolder

	MixerChannel MixerChannel

	Controller TrackController
}

////////////////////////////////////////////////////////////////////////////////

type TrackArray []*Track

func (array TrackArray) Init(cap uint) TrackArray {

	if array.Capacity() < 1 {
		var i uint
		array = make(TrackArray, cap)
		for i = 0; i < cap; i++ {
			name := fmt.Sprintf("track_%d", i)
			item := &Track{
				Index: TrackIndex(i),
				Label: name,
				Name:  TrackName(name),
				Order: int(i),
			}
			array[i] = item
		}
	}

	return array
}

func (array TrackArray) Slice(length uint) TrackSlice {
	dst := array
	cap := array.Capacity()
	if length <= cap {
		dst = array[0:length]
	}
	return TrackSlice(dst)
}

func (array TrackArray) Capacity() uint {
	return uint(len(array))
}

func (array TrackArray) GetTrack(index int) (*Track, error) {
	count := int(array.Capacity())
	if 0 <= index && index < count {
		tr := array[index]
		if tr != nil {
			return tr, nil
		}
	}
	return nil, fmt.Errorf("array: track is nil with index(%d)", index)
}

////////////////////////////////////////////////////////////////////////////////

type TrackController interface {
	SetLabel(label string) error

	Enable(enabled bool) error

	SetSolo(s bool) error

	SetMute(m bool) error

	SetGain(g GainDB) error

	SetOrder(o int) error

	SetChannel(chl core.MidiChannelNum) error

	SetInstrument(ins Instrument) error

	SelectInstrument(ins InstrumentSelector) error

	Remove() error
}

////////////////////////////////////////////////////////////////////////////////

type TrackManager interface {
	GetTrack(index TrackIndex) (*Track, error)

	List() TrackSlice

	ReloadList() TrackSlice

	Add(like *Track) (*Track, error)

	Remove(index TrackIndex) error
}

////////////////////////////////////////////////////////////////////////////////

type TrackSlice []*Track

func (sl TrackSlice) Length() uint {
	return uint(len(sl))
}

////////////////////////////////////////////////////////////////////////////////
// EOF
