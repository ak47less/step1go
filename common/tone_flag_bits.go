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

func (tfb ToneFlagBits) Tones() []ToneNumber {

	var tn ToneNumber
	base := tfb.Base()
	patt := tfb.Pattern()
	dst := make([]ToneNumber, 0)

	for idx := 0; patt != 0; idx++ {
		if patt&0x01 != 0 {
			tn = base + ToneNumber(idx)
			dst = append(dst, tn.Normalize())
		}
		patt = patt >> 1
	}

	return dst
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

func (c Chord) Tones() []ToneNumber {
	return c.TFB().Tones()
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
	return str1 + "_" + str2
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

func (scale Scale) Tones() []ToneNumber {
	return scale.TFB().Tones()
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

	switch sp {

	case ScalePatternMajor:
		return "major"

	case ScalePatternMinor:
		return "minor"

	case ScalePatternHarmonicMinor:
		return "harmonic_minor"

	case ScalePatternMelodicMinor:
		return "melodic_minor"

	case ScalePatternDorian:
		return "dorian"

	case ScalePatternPhrygian:
		return "phrygian"

	case ScalePatternLydian:
		return "lydian"

	case ScalePatternMixolydian:
		return "mixolydian"

	case ScalePatternLocrian:
		return "locrian"

	case ScalePatternMajorPentatonic:
		return "major_pentatonic"

	case ScalePatternMinorPentatonic:
		return "minor_pentatonic"

	case ScalePatternBlues:
		return "blues"

	case ScalePatternMajorBlues:
		return "major_blues"

	case ScalePatternWholeTone:
		return "whole_tone"

	case ScalePatternChromatic:
		return "chromatic"

	}

	return fmt.Sprintf("ScalePattern(%d)", sp)
}

const (
	ScalePatternMajor           ScalePattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_4 | tfb_pb_5 | tfb_pb_7 | tfb_pb_9 | tfb_pb_11 // 大调
	ScalePatternNaturalMajor                 = ScalePatternMajor                                                           // 自然大调
	ScalePatternIonian                       = ScalePatternMajor                                                           // 伊奥尼亚调式
	ScalePatternMinor           ScalePattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_3 | tfb_pb_5 | tfb_pb_7 | tfb_pb_8 | tfb_pb_10 // 小调
	ScalePatternNaturalMinor                 = ScalePatternMinor                                                           // 自然小调
	ScalePatternAeolian                      = ScalePatternMinor                                                           // 爱奥利亚调式
	ScalePatternHarmonicMinor   ScalePattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_3 | tfb_pb_5 | tfb_pb_7 | tfb_pb_8 | tfb_pb_11 // 和声小调
	ScalePatternMelodicMinor    ScalePattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_3 | tfb_pb_5 | tfb_pb_7 | tfb_pb_9 | tfb_pb_11 // 旋律小调
	ScalePatternDorian          ScalePattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_3 | tfb_pb_5 | tfb_pb_7 | tfb_pb_9 | tfb_pb_10 // 多利亚调式
	ScalePatternPhrygian        ScalePattern = tfb_pb_0 | tfb_pb_1 | tfb_pb_3 | tfb_pb_5 | tfb_pb_7 | tfb_pb_8 | tfb_pb_10 // 弗里几亚调式
	ScalePatternLydian          ScalePattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_4 | tfb_pb_6 | tfb_pb_7 | tfb_pb_9 | tfb_pb_11 // 利底亚调式
	ScalePatternMixolydian      ScalePattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_4 | tfb_pb_5 | tfb_pb_7 | tfb_pb_9 | tfb_pb_10 // 混合利底亚调式
	ScalePatternLocrian         ScalePattern = tfb_pb_0 | tfb_pb_1 | tfb_pb_3 | tfb_pb_5 | tfb_pb_6 | tfb_pb_8 | tfb_pb_10 // 洛克里亚调式
	ScalePatternMajorPentatonic ScalePattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_4 | tfb_pb_7 | tfb_pb_9                        // 大调五声音阶
	ScalePatternPentatonic                   = ScalePatternMajorPentatonic                                                 // 五声音阶
	ScalePatternMinorPentatonic ScalePattern = tfb_pb_0 | tfb_pb_3 | tfb_pb_5 | tfb_pb_7 | tfb_pb_10                       // 小调五声音阶
	ScalePatternBlues           ScalePattern = tfb_pb_0 | tfb_pb_3 | tfb_pb_5 | tfb_pb_6 | tfb_pb_7 | tfb_pb_10            // 小调布鲁斯音阶
	ScalePatternMajorBlues      ScalePattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_3 | tfb_pb_4 | tfb_pb_7 | tfb_pb_9             // 大调布鲁斯音阶
	ScalePatternWholeTone       ScalePattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_4 | tfb_pb_6 | tfb_pb_8 | tfb_pb_10            // 全音阶
	ScalePatternChromatic       ScalePattern = ScalePattern(tfb_pattern_mask)                                              // 半音阶
)

func ListScalePatterns() []ScalePattern {

	return []ScalePattern{
		ScalePatternMajor,
		ScalePatternMinor,
		ScalePatternHarmonicMinor,
		ScalePatternMelodicMinor,
		ScalePatternDorian,
		ScalePatternPhrygian,
		ScalePatternLydian,
		ScalePatternMixolydian,
		ScalePatternLocrian,
		ScalePatternMajorPentatonic,
		ScalePatternMinorPentatonic,
		ScalePatternBlues,
		ScalePatternMajorBlues,
		ScalePatternWholeTone,
		ScalePatternChromatic,
	}
}

////////////////////////////////////////////////////////////////////////////////

type ChordPattern ToneFlagBitsPattern

func (cp ChordPattern) String() string {

	switch cp {

	case ChordPatternMajor:
		return "M"

	case ChordPatternMinor:
		return "m"

	case ChordPatternAug:
		return "aug"

	case ChordPatternDim:
		return "dim"

	case ChordPatternSus2:
		return "sus2"

	case ChordPatternSus4:
		return "sus4"

	case ChordPattern5:
		return "5"

	case ChordPatternM6:
		return "M6"

	case ChordPatternMin6:
		return "min6"

	case ChordPattern6p9:
		return "6/9"

	case ChordPatternMin6p9:
		return "m6/9"

	case ChordPatternAdd9:
		return "add9"

	case ChordPatternMinAdd9:
		return "madd9"

	case ChordPatternMaj7:
		return "M7"

	case ChordPatternMin7:
		return "m7"

	case ChordPattern7:
		return "7"

	case ChordPatternM7b5:
		return "m7b5"

	case ChordPatternDim7:
		return "dim7"

	case ChordPatternPM7:
		return "+M7"

	case ChordPatternP7:
		return "+7"

	case ChordPattern7sus4:
		return "7sus4"

	case ChordPattern7b5:
		return "7b5"

	case ChordPatternMinMaj7:
		return "mM7"

	case ChordPattern7b9:
		return "7b9"

	case ChordPattern7s9:
		return "7#9"

	case ChordPattern9:
		return "9"

	case ChordPatternMaj9:
		return "maj9"

	case ChordPatternMin9:
		return "m9"

	case ChordPatternM9s5:
		return "9#5"

	case ChordPatternMinMaj9:
		return "mM9"

	case ChordPattern9b5:
		return "9b5"

	case ChordPattern9sus4:
		return "9sus4"

	case ChordPattern11:
		return "11"

	case ChordPatternMin11:
		return "m11"

	case ChordPatternMaj11:
		return "maj11"

	case ChordPattern7s11:
		return "7#11"

	case ChordPattern9s11:
		return "9#11"

	case ChordPatternM7s11:
		return "M7#11"

	case ChordPattern13:
		return "13"

	case ChordPatternMaj13:
		return "maj13"

	case ChordPatternMin13:
		return "m13"

	case ChordPattern13sus4:
		return "13sus4"

	case ChordPattern7b13:
		return "7b13"

	}

	return fmt.Sprintf("ChordPattern(%d)", cp)
}

const (
	ChordPatternMajor           ChordPattern = tfb_pb_0 | tfb_pb_4 | tfb_pb_7                                   // 大三和弦
	ChordPatternMinor           ChordPattern = tfb_pb_0 | tfb_pb_3 | tfb_pb_7                                   // 小三和弦
	ChordPatternAug             ChordPattern = tfb_pb_0 | tfb_pb_4 | tfb_pb_8                                   // 增三和弦
	ChordPatternAugmented                    = ChordPatternAug                                                  // 增三和弦别名
	ChordPatternDim             ChordPattern = tfb_pb_0 | tfb_pb_3 | tfb_pb_6                                   // 减三和弦
	ChordPatternDiminished                   = ChordPatternDim                                                  // 减三和弦别名
	ChordPatternSus2            ChordPattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_7                                   // 挂二和弦
	ChordPatternSus4            ChordPattern = tfb_pb_0 | tfb_pb_5 | tfb_pb_7                                   // 挂四和弦
	ChordPattern5               ChordPattern = tfb_pb_0 | tfb_pb_7                                              // 强力和弦
	ChordPatternPower                        = ChordPattern5                                                    // 强力和弦别名
	ChordPatternM6              ChordPattern = tfb_pb_0 | tfb_pb_4 | tfb_pb_7 | tfb_pb_9                        // 大六和弦
	ChordPatternMajor6                       = ChordPatternM6                                                   // 大六和弦别名
	ChordPatternMin6            ChordPattern = tfb_pb_0 | tfb_pb_3 | tfb_pb_7 | tfb_pb_9                        // 小六和弦
	ChordPatternMinor6                       = ChordPatternMin6                                                 // 小六和弦别名
	ChordPattern6p9             ChordPattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_4 | tfb_pb_7 | tfb_pb_9             // 六九和弦
	ChordPatternMin6p9          ChordPattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_3 | tfb_pb_7 | tfb_pb_9             // 小六九和弦
	ChordPatternAdd9            ChordPattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_4 | tfb_pb_7                        // 加九和弦
	ChordPatternMinAdd9         ChordPattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_3 | tfb_pb_7                        // 小加九和弦
	ChordPatternMaj7            ChordPattern = tfb_pb_0 | tfb_pb_4 | tfb_pb_7 | tfb_pb_11                       // 大七和弦
	ChordPatternMajor7                       = ChordPatternMaj7                                                 // 大七和弦别名
	ChordPatternMin7            ChordPattern = tfb_pb_0 | tfb_pb_3 | tfb_pb_7 | tfb_pb_10                       // 小七和弦
	ChordPatternMinor7                       = ChordPatternMin7                                                 // 小七和弦别名
	ChordPattern7               ChordPattern = tfb_pb_0 | tfb_pb_4 | tfb_pb_7 | tfb_pb_10                       // 属七和弦
	ChordPatternM7b5            ChordPattern = tfb_pb_0 | tfb_pb_3 | tfb_pb_6 | tfb_pb_10                       // 半减七和弦
	ChordPatternHalfDiminished7              = ChordPatternM7b5                                                 // 半减七和弦别名
	ChordPatternDim7            ChordPattern = tfb_pb_0 | tfb_pb_3 | tfb_pb_6 | tfb_pb_9                        // 减七和弦
	ChordPatternPM7             ChordPattern = tfb_pb_0 | tfb_pb_4 | tfb_pb_8 | tfb_pb_11                       // 增大七和弦
	ChordPatternAugMaj7                      = ChordPatternPM7                                                  // 增大七和弦别名
	ChordPatternM7s5                         = ChordPatternPM7                                                  // 大七升五和弦（同一音级集合）
	ChordPatternP7              ChordPattern = tfb_pb_0 | tfb_pb_4 | tfb_pb_8 | tfb_pb_10                       // 增七和弦
	ChordPatternAug7                         = ChordPatternP7                                                   // 增七和弦别名
	ChordPattern7s5                          = ChordPatternP7                                                   // 属七升五和弦（同一音级集合）
	ChordPattern7sus4           ChordPattern = tfb_pb_0 | tfb_pb_5 | tfb_pb_7 | tfb_pb_10                       // 属七挂四和弦
	ChordPattern7b5             ChordPattern = tfb_pb_0 | tfb_pb_4 | tfb_pb_6 | tfb_pb_10                       // 属七降五和弦
	ChordPatternMinMaj7         ChordPattern = tfb_pb_0 | tfb_pb_3 | tfb_pb_7 | tfb_pb_11                       // 小大七和弦
	ChordPattern7b9             ChordPattern = tfb_pb_0 | tfb_pb_1 | tfb_pb_4 | tfb_pb_7 | tfb_pb_10            // 属七降九和弦
	ChordPattern7s9             ChordPattern = tfb_pb_0 | tfb_pb_3 | tfb_pb_4 | tfb_pb_7 | tfb_pb_10            // 属七升九和弦
	ChordPattern9               ChordPattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_4 | tfb_pb_7 | tfb_pb_10            // 属九和弦
	ChordPatternMaj9            ChordPattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_4 | tfb_pb_7 | tfb_pb_11            // 大九和弦
	ChordPatternMin9            ChordPattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_3 | tfb_pb_7 | tfb_pb_10            // 小九和弦
	ChordPatternM9s5            ChordPattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_4 | tfb_pb_8 | tfb_pb_10            // 属九升五和弦
	ChordPatternMinMaj9         ChordPattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_3 | tfb_pb_7 | tfb_pb_11            // 小大九和弦
	ChordPattern9b5             ChordPattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_4 | tfb_pb_6 | tfb_pb_10            // 属九降五和弦
	ChordPattern9sus4           ChordPattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_5 | tfb_pb_7 | tfb_pb_10            // 属九挂四和弦
	ChordPattern11              ChordPattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_4 | tfb_pb_5 | tfb_pb_7 | tfb_pb_10 // 属十一和弦
	ChordPatternMin11           ChordPattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_3 | tfb_pb_5 | tfb_pb_7 | tfb_pb_10 // 小十一和弦
	ChordPatternMaj11           ChordPattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_4 | tfb_pb_5 | tfb_pb_7 | tfb_pb_11 // 大十一和弦
	ChordPattern7s11            ChordPattern = tfb_pb_0 | tfb_pb_4 | tfb_pb_6 | tfb_pb_7 | tfb_pb_10            // 属七升十一和弦
	ChordPattern9s11            ChordPattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_4 | tfb_pb_6 | tfb_pb_7 | tfb_pb_10 // 属九升十一和弦
	ChordPatternM7s11           ChordPattern = tfb_pb_0 | tfb_pb_4 | tfb_pb_6 | tfb_pb_7 | tfb_pb_11            // 大七升十一和弦
	ChordPattern13              ChordPattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_4 | tfb_pb_7 | tfb_pb_9 | tfb_pb_10 // 属十三和弦
	ChordPatternMaj13           ChordPattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_4 | tfb_pb_7 | tfb_pb_9 | tfb_pb_11 // 大十三和弦
	ChordPatternMin13           ChordPattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_3 | tfb_pb_7 | tfb_pb_9 | tfb_pb_10 // 小十三和弦
	ChordPattern13sus4          ChordPattern = tfb_pb_0 | tfb_pb_2 | tfb_pb_5 | tfb_pb_7 | tfb_pb_9 | tfb_pb_10 // 属十三挂四和弦
	ChordPattern7b13            ChordPattern = tfb_pb_0 | tfb_pb_4 | tfb_pb_7 | tfb_pb_8 | tfb_pb_10            // 属七降十三和弦
)

func ListChordPatterns() []ChordPattern {

	return []ChordPattern{
		ChordPatternMajor,
		ChordPatternMinor,
		ChordPatternAug,
		ChordPatternDim,
		ChordPatternSus2,
		ChordPatternSus4,
		ChordPattern5,
		ChordPatternM6,
		ChordPatternMin6,
		ChordPattern6p9,
		ChordPatternMin6p9,
		ChordPatternAdd9,
		ChordPatternMinAdd9,
		ChordPatternMaj7,
		ChordPatternMin7,
		ChordPattern7,
		ChordPatternM7b5,
		ChordPatternDim7,
		ChordPatternPM7,
		ChordPatternP7,
		ChordPattern7sus4,
		ChordPattern7b5,
		ChordPatternMinMaj7,
		ChordPattern7b9,
		ChordPattern7s9,
		ChordPattern9,
		ChordPatternMaj9,
		ChordPatternMin9,
		ChordPatternM9s5,
		ChordPatternMinMaj9,
		ChordPattern9b5,
		ChordPattern9sus4,
		ChordPattern11,
		ChordPatternMin11,
		ChordPatternMaj11,
		ChordPattern7s11,
		ChordPattern9s11,
		ChordPatternM7s11,
		ChordPattern13,
		ChordPatternMaj13,
		ChordPatternMin13,
		ChordPattern13sus4,
		ChordPattern7b13,
	}
}

////////////////////////////////////////////////////////////////////////////////
// EOF
