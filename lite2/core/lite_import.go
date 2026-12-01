package core

import "github.com/ak47less/step1go/common"

type Seconds = common.Seconds

type BPM = common.BPM

// 表示帧速率 (FrameRate), 单位是: 帧/秒
type FPS = float32 // common.FPS

// 表示每一拍包含多少步
type StepsPerBeat uint

// 表示节奏, 其中: upper表示每小节有几拍(beats_per_bar), lower表示每一拍是几分音符(1/2,1/4,1/8...)
type Tempo = common.Tempo

// MIDI 按键编码, 例如:(value=69,A4,440Hz), (value=60,C4(middle_C),261.6Hz)
type PitchNumber = common.PitchNumber

type MidiNoteNumber = common.MidiNoteNumber

type MidiNoteVelocity = common.MidiNoteVelocity

type Logger = common.Logger

// 表示电平的(dB)值
type LevelDB = common.GainDB

type GainDB = common.GainDB

type GainPercent = common.GainPercent

type GainRate = common.GainRate

// 表示 MIDI 通道号码, 值<0表示 omni
type MidiChannelNum = int8
