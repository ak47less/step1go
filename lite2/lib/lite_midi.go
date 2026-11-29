package lib

import "github.com/ak47less/step1go/lite2/core"

////////////////////////////////////////////////////////////////////////////////

type MidiEventType int

const (
	MET_NONE MidiEventType = iota

	MET_NOTE_ON
	MET_NOTE_OFF
	MET_NOTE_PRELOAD
	MET_CC
)

////////////////////////////////////////////////////////////////////////////////

type MidiEvent struct {

	// 事件类型
	Type MidiEventType

	// 该事件所属的 MIDI 通道
	Channel core.MidiChannelNum

	//  扩展数据

	CC      *MidiCC      // 用于立即触发的 cc 事件 (MET_CC)
	NoteOn  *MidiNote    // 用于立即触发的 note-on 事件 (MET_NOTE_ON)
	NoteOff *MidiNote    // 用于立即触发的 note-off 事件 (MET_NOTE_OFF)
	NotePre *MidiNotePre // 用于预加载的 note 事件 (MET_NOTE_PRELOAD)

}

////////////////////////////////////////////////////////////////////////////////

type MidiNote struct {
	Number core.MidiNoteNumber

	Velocity core.MidiNoteVelocity
}

type MidiNotePre struct {

	// Number core.MidiNoteNumber
	// Velocity core.MidiNoteVelocity

	MidiNote

	TimeOn AbsolutePosition

	TimeOff AbsolutePosition
}

type MidiCC struct {
	Key int

	Value int
}

////////////////////////////////////////////////////////////////////////////////
