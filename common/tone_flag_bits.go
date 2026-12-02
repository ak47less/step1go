package common

import "fmt"

const (
	tfb_type_mask  = 0x0f
	tfb_type_shift = 16

	tfb_pattern_mask  = 0xfff
	tfb_pattern_shift = 4

	tfb_base_mask  = 0x0f
	tfb_base_shift = 0

	tfb_pattern_bit0  = 0x0001
	tfb_pattern_bit1  = 0x0002
	tfb_pattern_bit2  = 0x0004
	tfb_pattern_bit3  = 0x0008
	tfb_pattern_bit4  = 0x0010
	tfb_pattern_bit5  = 0x0020
	tfb_pattern_bit6  = 0x0040
	tfb_pattern_bit7  = 0x0080
	tfb_pattern_bit8  = 0x0100
	tfb_pattern_bit9  = 0x0200
	tfb_pattern_bit10 = 0x0400
	tfb_pattern_bit11 = 0x0800

	tfb_pb_0  = tfb_pattern_bit0
	tfb_pb_1  = tfb_pattern_bit1
	tfb_pb_2  = tfb_pattern_bit2
	tfb_pb_3  = tfb_pattern_bit3
	tfb_pb_4  = tfb_pattern_bit4
	tfb_pb_5  = tfb_pattern_bit5
	tfb_pb_6  = tfb_pattern_bit6
	tfb_pb_7  = tfb_pattern_bit7
	tfb_pb_8  = tfb_pattern_bit8
	tfb_pb_9  = tfb_pattern_bit9
	tfb_pb_10 = tfb_pattern_bit10
	tfb_pb_11 = tfb_pattern_bit11
)

////////////////////////////////////////////////////////////////////////////////

// ToneFlagBits (TFB) 是一组用来表示音调的标志位.
// 它可以把调式或者和弦编码为一个32位的无符号整数.
// 位布局（从高位到低位）
// 31          20 19      16 15           4 3    0
// +-------------+----------+--------------+------+
// | unused      |     type |      pattern | base |
// +-------------+----------+--------------+------+
// 其中:
// | unused       | 12-bits | [b31,b20] | 保留              |
// | type         | 4-bits  | [b19,b16] | 表示这个 TFB 的类型 |
// | pattern      | 12-bits | [b15, b4] | 表示音级掩码       |
// | base         | 4-bits  | [ b3, b0] | 表示根音, 或者调号  |
type ToneFlagBits uint32

func (tfb ToneFlagBits) U32() uint32 {
	return uint32(tfb)
}

func (tfb ToneFlagBits) String() string {

	t := tfb.Type()
	switch t {

	case TFBitsTypeChord:
		chord := Chord(tfb)
		return chord.String()

	case TFBitsTypeScale:
		scale := Scale(tfb)
		return scale.String()
	}
	n := tfb.U32()
	return fmt.Sprintf("TFB(%d)", n)
}

func (tfb ToneFlagBits) Base() ToneNumber {
	n := (tfb) & tfb_base_mask
	return ToneNumber(n)
}

func (tfb ToneFlagBits) Pattern() ToneFlagBitsPattern {
	n := (tfb >> tfb_pattern_shift) & tfb_pattern_mask
	return ToneFlagBitsPattern(n)
}

func (tfb ToneFlagBits) Type() ToneFlagBitsType {
	n := (tfb >> tfb_type_shift) & tfb_type_mask
	return ToneFlagBitsType(n)
}

////////////////////////////////////////////////////////////////////////////////

type ToneFlagBitsPattern uint

////////////////////////////////////////////////////////////////////////////////

type ToneFlagBitsType uint

const (
	TFBitsTypeScale          ToneFlagBitsType = 1 // 曲调
	TFBitsTypeChord          ToneFlagBitsType = 2 // 原位和弦
	TFBitsTypeChordInversion ToneFlagBitsType = 3 // 转位和弦
	TFBitsTypeInterval       ToneFlagBitsType = 4 // 音程
	TFBitsTypePitchClassSet  ToneFlagBitsType = 5 // 音阶
)

////////////////////////////////////////////////////////////////////////////////

type ToneFlagBitsBuilder struct {
	pattern ToneFlagBitsPattern
	base    ToneNumber
	tfbtype ToneFlagBitsType
}

func (inst *ToneFlagBitsBuilder) Build() ToneFlagBits {

	var p, b, t, all uint32

	b = uint32(inst.base) & tfb_base_mask
	p = uint32(inst.pattern) & tfb_pattern_mask
	t = uint32(inst.tfbtype) & tfb_type_mask

	all = (t << tfb_type_shift) | (p << tfb_pattern_shift) | b

	return ToneFlagBits(all)
}

func (inst *ToneFlagBitsBuilder) SetType(t ToneFlagBitsType) *ToneFlagBitsBuilder {
	inst.tfbtype = t
	return inst
}

func (inst *ToneFlagBitsBuilder) SetPattern(p ToneFlagBitsPattern) *ToneFlagBitsBuilder {
	inst.pattern = p
	return inst
}

func (inst *ToneFlagBitsBuilder) SetBase(b ToneNumber) *ToneFlagBitsBuilder {
	inst.base = b
	return inst
}

////////////////////////////////////////////////////////////////////////////////

// 用 TFB 的格式来表示和弦
type Chord ToneFlagBits

func (c Chord) String() string {
	str1 := c.Root().String()
	str2 := c.Pattern().String()
	return str1 + str2
}

func (c Chord) TFB() ToneFlagBits {
	return ToneFlagBits(c)
}

// 取根音
func (c Chord) Root() ToneNumber {
	return c.TFB().Base()
}

// 取模式位图
func (c Chord) Pattern() ChordPattern {
	pattern := c.TFB().Pattern()
	return ChordPattern(pattern)
}

////////////////////////////////////////////////////////////////////////////////

// 用 TFB 的格式来表示曲调
type Scale ToneFlagBits

func (scale Scale) TFB() ToneFlagBits {
	return ToneFlagBits(scale)
}

func (scale Scale) String() string {
	str1 := scale.Main().String()
	str2 := scale.Pattern().String()
	return str1 + str2
}

// 取主音
func (scale Scale) Main() ToneNumber {
	return scale.TFB().Base()
}

// 取模式位图
func (scale Scale) Pattern() ScalePattern {
	pattern := scale.TFB().Pattern()
	return ScalePattern(pattern)
}

////////////////////////////////////////////////////////////////////////////////

type ScaleBuilder struct {
	pattern ScalePattern
	main    ToneNumber
}

func (inst *ScaleBuilder) SetMain(m ToneNumber) *ScaleBuilder {
	inst.main = m
	return inst
}

func (inst *ScaleBuilder) SetPattern(pattern ScalePattern) *ScaleBuilder {
	inst.pattern = pattern
	return inst
}

func (inst *ScaleBuilder) Build() Scale {

	pattern := inst.pattern

	if pattern == 0 {
		pattern = ScalePatternMajor // default
	}

	var builder ToneFlagBitsBuilder
	builder.SetBase(inst.main).SetPattern(ToneFlagBitsPattern(pattern)).SetType(TFBitsTypeScale)
	value := builder.Build()

	return Scale(value)
}

////////////////////////////////////////////////////////////////////////////////

type ChordBuilder struct {
	pattern ChordPattern
	root    ToneNumber
}

func (inst *ChordBuilder) SetRoot(root ToneNumber) *ChordBuilder {
	inst.root = root
	return inst
}

func (inst *ChordBuilder) SetPattern(pattern ChordPattern) *ChordBuilder {
	inst.pattern = pattern
	return inst
}

func (inst *ChordBuilder) Build() Chord {

	pattern := inst.pattern

	if pattern == 0 {
		pattern = ChordPatternMajor // default
	}

	var builder ToneFlagBitsBuilder
	builder.SetBase(inst.root).SetPattern(ToneFlagBitsPattern(pattern)).SetType(TFBitsTypeChord)
	value := builder.Build()

	return Chord(value)
}

////////////////////////////////////////////////////////////////////////////////

type ScalePattern ToneFlagBitsPattern

func (sp ScalePattern) String() string {

	// todo

	switch sp {

	case ScalePatternMajor:
		return "major"

	case ScalePatternMinor:
		return "minor"

	}

	return fmt.Sprintf("ScalePattern(%d)", sp)
}

const (
	ScalePatternMajor ScalePattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_4 | tfb_pb_5 | tfb_pb_7 | tfb_pb_9 | tfb_pb_11 // 大调
	ScalePatternMinor ScalePattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_3 | tfb_pb_5 | tfb_pb_7 | tfb_pb_8 | tfb_pb_10 // 小调

	// todo

)

////////////////////////////////////////////////////////////////////////////////

type ChordPattern ToneFlagBitsPattern

func (cp ChordPattern) String() string {

	// todo

	switch cp {

	case ChordPatternMajor:
		return "M"

	case ChordPatternMinor:
		return "m"

	}

	return fmt.Sprintf("ChordPattern(%d)", cp)
}

const (
	ChordPatternMajor ChordPattern = tfb_pb_0 | tfb_pb_4 | tfb_pb_7 // 大三和弦
	ChordPatternMinor ChordPattern = tfb_pb_0 | tfb_pb_3 | tfb_pb_7 // 小三和弦

	// todo

)

////////////////////////////////////////////////////////////////////////////////
// EOF
