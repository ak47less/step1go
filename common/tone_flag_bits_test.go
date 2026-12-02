package common

import (
	"slices"
	"strings"
	"testing"
)

type scalePatternTestCase struct {
	name    string
	pattern ScalePattern
	text    string
	tones   []ToneNumber
}

type chordPatternTestCase struct {
	name    string
	pattern ChordPattern
	text    string
	tones   []ToneNumber
}

func toneNumbers(values ...ToneNumber) []ToneNumber {
	return values
}

func scalePatternTestCases() []scalePatternTestCase {
	return []scalePatternTestCase{
		{"major", ScalePatternMajor, "major", toneNumbers(0, 2, 4, 5, 7, 9, 11)},
		{"minor", ScalePatternMinor, "minor", toneNumbers(0, 2, 3, 5, 7, 8, 10)},
		{"harmonic-minor", ScalePatternHarmonicMinor, "harmonic_minor", toneNumbers(0, 2, 3, 5, 7, 8, 11)},
		{"melodic-minor", ScalePatternMelodicMinor, "melodic_minor", toneNumbers(0, 2, 3, 5, 7, 9, 11)},
		{"dorian", ScalePatternDorian, "dorian", toneNumbers(0, 2, 3, 5, 7, 9, 10)},
		{"phrygian", ScalePatternPhrygian, "phrygian", toneNumbers(0, 1, 3, 5, 7, 8, 10)},
		{"lydian", ScalePatternLydian, "lydian", toneNumbers(0, 2, 4, 6, 7, 9, 11)},
		{"mixolydian", ScalePatternMixolydian, "mixolydian", toneNumbers(0, 2, 4, 5, 7, 9, 10)},
		{"locrian", ScalePatternLocrian, "locrian", toneNumbers(0, 1, 3, 5, 6, 8, 10)},
		{"major-pentatonic", ScalePatternMajorPentatonic, "major_pentatonic", toneNumbers(0, 2, 4, 7, 9)},
		{"minor-pentatonic", ScalePatternMinorPentatonic, "minor_pentatonic", toneNumbers(0, 3, 5, 7, 10)},
		{"blues", ScalePatternBlues, "blues", toneNumbers(0, 3, 5, 6, 7, 10)},
		{"major-blues", ScalePatternMajorBlues, "major_blues", toneNumbers(0, 2, 3, 4, 7, 9)},
		{"whole-tone", ScalePatternWholeTone, "whole_tone", toneNumbers(0, 2, 4, 6, 8, 10)},
		{"chromatic", ScalePatternChromatic, "chromatic", toneNumbers(0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11)},
	}
}

func chordPatternTestCases() []chordPatternTestCase {
	return []chordPatternTestCase{
		{"major", ChordPatternMajor, "M", toneNumbers(0, 4, 7)},
		{"minor", ChordPatternMinor, "m", toneNumbers(0, 3, 7)},
		{"augmented", ChordPatternAug, "aug", toneNumbers(0, 4, 8)},
		{"diminished", ChordPatternDim, "dim", toneNumbers(0, 3, 6)},
		{"sus2", ChordPatternSus2, "sus2", toneNumbers(0, 2, 7)},
		{"sus4", ChordPatternSus4, "sus4", toneNumbers(0, 5, 7)},
		{"power", ChordPattern5, "5", toneNumbers(0, 7)},
		{"major-6", ChordPatternM6, "M6", toneNumbers(0, 4, 7, 9)},
		{"minor-6", ChordPatternMin6, "min6", toneNumbers(0, 3, 7, 9)},
		{"6-9", ChordPattern6p9, "6/9", toneNumbers(0, 2, 4, 7, 9)},
		{"minor-6-9", ChordPatternMin6p9, "m6/9", toneNumbers(0, 2, 3, 7, 9)},
		{"add9", ChordPatternAdd9, "add9", toneNumbers(0, 2, 4, 7)},
		{"minor-add9", ChordPatternMinAdd9, "madd9", toneNumbers(0, 2, 3, 7)},
		{"major-7", ChordPatternMaj7, "M7", toneNumbers(0, 4, 7, 11)},
		{"minor-7", ChordPatternMin7, "m7", toneNumbers(0, 3, 7, 10)},
		{"dominant-7", ChordPattern7, "7", toneNumbers(0, 4, 7, 10)},
		{"half-diminished-7", ChordPatternM7b5, "m7b5", toneNumbers(0, 3, 6, 10)},
		{"diminished-7", ChordPatternDim7, "dim7", toneNumbers(0, 3, 6, 9)},
		{"augmented-major-7", ChordPatternPM7, "+M7", toneNumbers(0, 4, 8, 11)},
		{"augmented-7", ChordPatternP7, "+7", toneNumbers(0, 4, 8, 10)},
		{"7sus4", ChordPattern7sus4, "7sus4", toneNumbers(0, 5, 7, 10)},
		{"7-flat-5", ChordPattern7b5, "7b5", toneNumbers(0, 4, 6, 10)},
		{"minor-major-7", ChordPatternMinMaj7, "mM7", toneNumbers(0, 3, 7, 11)},
		{"7-flat-9", ChordPattern7b9, "7b9", toneNumbers(0, 1, 4, 7, 10)},
		{"7-sharp-9", ChordPattern7s9, "7#9", toneNumbers(0, 3, 4, 7, 10)},
		{"dominant-9", ChordPattern9, "9", toneNumbers(0, 2, 4, 7, 10)},
		{"major-9", ChordPatternMaj9, "maj9", toneNumbers(0, 2, 4, 7, 11)},
		{"minor-9", ChordPatternMin9, "m9", toneNumbers(0, 2, 3, 7, 10)},
		{"9-sharp-5", ChordPatternM9s5, "9#5", toneNumbers(0, 2, 4, 8, 10)},
		{"minor-major-9", ChordPatternMinMaj9, "mM9", toneNumbers(0, 2, 3, 7, 11)},
		{"9-flat-5", ChordPattern9b5, "9b5", toneNumbers(0, 2, 4, 6, 10)},
		{"9sus4", ChordPattern9sus4, "9sus4", toneNumbers(0, 2, 5, 7, 10)},
		{"11", ChordPattern11, "11", toneNumbers(0, 2, 4, 5, 7, 10)},
		{"minor-11", ChordPatternMin11, "m11", toneNumbers(0, 2, 3, 5, 7, 10)},
		{"major-11", ChordPatternMaj11, "maj11", toneNumbers(0, 2, 4, 5, 7, 11)},
		{"7-sharp-11", ChordPattern7s11, "7#11", toneNumbers(0, 4, 6, 7, 10)},
		{"9-sharp-11", ChordPattern9s11, "9#11", toneNumbers(0, 2, 4, 6, 7, 10)},
		{"major-7-sharp-11", ChordPatternM7s11, "M7#11", toneNumbers(0, 4, 6, 7, 11)},
		{"13", ChordPattern13, "13", toneNumbers(0, 2, 4, 7, 9, 10)},
		{"major-13", ChordPatternMaj13, "maj13", toneNumbers(0, 2, 4, 7, 9, 11)},
		{"minor-13", ChordPatternMin13, "m13", toneNumbers(0, 2, 3, 7, 9, 10)},
		{"13sus4", ChordPattern13sus4, "13sus4", toneNumbers(0, 2, 5, 7, 9, 10)},
		{"7-flat-13", ChordPattern7b13, "7b13", toneNumbers(0, 4, 7, 8, 10)},
	}
}

func TestScalePatternStringAndTones(t *testing.T) {
	for _, c := range scalePatternTestCases() {
		t.Run(c.name, func(t *testing.T) {
			if got := c.pattern.String(); got != c.text {
				t.Errorf("ScalePattern.String() = %q, want %q", got, c.text)
			}

			scale := new(ScaleBuilder).SetMain(ToneNumberC).SetPattern(c.pattern).Build()
			if got := scale.Tones(); !slices.Equal(got, c.tones) {
				t.Errorf("Scale(%s).Tones() = %v, want %v", c.name, got, c.tones)
			}
			if got := scale.TFB().Pattern(); got != ToneFlagBitsPattern(c.pattern) {
				t.Errorf("pattern round-trip = %d, want %d", got, c.pattern)
			}
		})
	}
}

func TestChordPatternStringAndTones(t *testing.T) {
	for _, c := range chordPatternTestCases() {
		t.Run(c.name, func(t *testing.T) {
			if got := c.pattern.String(); got != c.text {
				t.Errorf("ChordPattern.String() = %q, want %q", got, c.text)
			}

			chord := new(ChordBuilder).SetRoot(ToneNumberC).SetPattern(c.pattern).Build()
			if got := chord.Tones(); !slices.Equal(got, c.tones) {
				t.Errorf("Chord(%s).Tones() = %v, want %v", c.name, got, c.tones)
			}
			if got := chord.TFB().Pattern(); got != ToneFlagBitsPattern(c.pattern) {
				t.Errorf("pattern round-trip = %d, want %d", got, c.pattern)
			}
		})
	}
}

func TestScaleAndChordPatternStringUnknown(t *testing.T) {
	if got, want := ScalePattern(0xabc).String(), "ScalePattern(2748)"; got != want {
		t.Errorf("unknown ScalePattern.String() = %q, want %q", got, want)
	}
	if got, want := ChordPattern(0xabc).String(), "ChordPattern(2748)"; got != want {
		t.Errorf("unknown ChordPattern.String() = %q, want %q", got, want)
	}
}

func TestToneFlagBitsAccessors(t *testing.T) {
	const reserved = uint32(0xabc00000)
	raw := reserved | uint32(TFBitsTypeScale)<<tfb_type_shift | uint32(0x5ab)<<tfb_pattern_shift | uint32(0xb)
	bits := ToneFlagBits(raw)

	if got := bits.U32(); got != raw {
		t.Errorf("U32() = %#x, want %#x", got, raw)
	}
	if got := bits.Base(); got != ToneNumber(0xb) {
		t.Errorf("Base() = %d, want %d", got, 0xb)
	}
	if got := bits.Pattern(); got != ToneFlagBitsPattern(0x5ab) {
		t.Errorf("Pattern() = %#x, want %#x", got, 0x5ab)
	}
	if got := bits.Type(); got != TFBitsTypeScale {
		t.Errorf("Type() = %d, want %d", got, TFBitsTypeScale)
	}

	all := ToneFlagBits(0xffffffff)
	if all.Base() != 0xf || all.Pattern() != tfb_pattern_mask || all.Type() != tfb_type_mask {
		t.Errorf("all-ones fields = base:%#x pattern:%#x type:%#x",
			all.Base(), all.Pattern(), all.Type())
	}
}

func TestToneFlagBitsTones(t *testing.T) {
	cases := []struct {
		name string
		bits ToneFlagBits
		want []ToneNumber
	}{
		{
			name: "empty-pattern",
			bits: 0,
			want: []ToneNumber{},
		},
		{
			name: "major-scale-from-c",
			bits: new(ToneFlagBitsBuilder).
				SetBase(ToneNumberC).
				SetPattern(ToneFlagBitsPattern(ScalePatternMajor)).
				SetType(TFBitsTypeScale).
				Build(),
			want: toneNumbers(0, 2, 4, 5, 7, 9, 11),
		},
		{
			name: "minor-chord-from-c",
			bits: new(ToneFlagBitsBuilder).
				SetBase(ToneNumberC).
				SetPattern(ToneFlagBitsPattern(ChordPatternMinor)).
				SetType(TFBitsTypeChord).
				Build(),
			want: toneNumbers(0, 3, 7),
		},
		{
			name: "major-scale-from-b-wraps",
			bits: new(ToneFlagBitsBuilder).
				SetBase(ToneNumberB).
				SetPattern(ToneFlagBitsPattern(ScalePatternMajor)).
				SetType(TFBitsTypeScale).
				Build(),
			want: toneNumbers(11, 1, 3, 4, 6, 8, 10),
		},
		{
			name: "base-wraps-at-octave",
			bits: new(ToneFlagBitsBuilder).
				SetBase(ToneNumber(12)).
				SetPattern(ToneFlagBitsPattern(ChordPatternMajor)).
				SetType(TFBitsTypeChord).
				Build(),
			want: toneNumbers(0, 4, 7),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.bits.Tones(); !slices.Equal(got, c.want) {
				t.Errorf("Tones() = %v, want %v", got, c.want)
			}
		})
	}
}

func TestToneFlagBitsString(t *testing.T) {
	cases := []struct {
		name string
		bits ToneFlagBits
		want string
	}{
		{
			name: "chord",
			bits: new(ToneFlagBitsBuilder).
				SetBase(ToneNumberC).
				SetPattern(ToneFlagBitsPattern(ChordPatternMajor)).
				SetType(TFBitsTypeChord).
				Build(),
			want: "CM",
		},
		{
			name: "scale",
			bits: new(ToneFlagBitsBuilder).
				SetBase(ToneNumberA).
				SetPattern(ToneFlagBitsPattern(ScalePatternMinor)).
				SetType(TFBitsTypeScale).
				Build(),
			want: "A_minor",
		},
		{
			name: "unknown-type",
			bits: 0x123,
			want: "TFB(291)",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.bits.String(); got != c.want {
				t.Errorf("ToneFlagBits.String() = %q, want %q", got, c.want)
			}
		})
	}
}

func TestToneFlagBitsBuilder(t *testing.T) {
	builder := new(ToneFlagBitsBuilder)
	if got := builder.SetBase(ToneNumberD); got != builder {
		t.Error("SetBase() did not return the builder")
	}
	if got := builder.SetPattern(ToneFlagBitsPattern(ChordPatternMin7)); got != builder {
		t.Error("SetPattern() did not return the builder")
	}
	if got := builder.SetType(TFBitsTypeChord); got != builder {
		t.Error("SetType() did not return the builder")
	}

	bits := builder.Build()
	if got := bits.Base(); got != ToneNumberD {
		t.Errorf("Base() = %d, want %d", got, ToneNumberD)
	}
	if got := bits.Pattern(); got != ToneFlagBitsPattern(ChordPatternMin7) {
		t.Errorf("Pattern() = %d, want %d", got, ChordPatternMin7)
	}
	if got := bits.Type(); got != TFBitsTypeChord {
		t.Errorf("Type() = %d, want %d", got, TFBitsTypeChord)
	}

	masked := new(ToneFlagBitsBuilder).
		SetBase(ToneNumber(0x1f)).
		SetPattern(ToneFlagBitsPattern(0x1fff)).
		SetType(ToneFlagBitsType(0xff)).
		Build()
	if got, want := masked.U32(), uint32(0x000fffff); got != want {
		t.Errorf("Build() masked value = %#x, want %#x", got, want)
	}
}

func TestChordAccessors(t *testing.T) {
	bits := new(ToneFlagBitsBuilder).
		SetBase(ToneNumberE).
		SetPattern(ToneFlagBitsPattern(ChordPatternMajor)).
		SetType(TFBitsTypeChord).
		Build()
	chord := Chord(bits)

	if got := chord.TFB(); got != bits {
		t.Errorf("TFB() = %#x, want %#x", got, bits)
	}
	if got := chord.Root(); got != ToneNumberE {
		t.Errorf("Root() = %d, want %d", got, ToneNumberE)
	}
	if got := chord.Pattern(); got != ChordPatternMajor {
		t.Errorf("Pattern() = %d, want %d", got, ChordPatternMajor)
	}
	if got, want := chord.String(), "EM"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	if got, want := chord.Tones(), toneNumbers(4, 8, 11); !slices.Equal(got, want) {
		t.Errorf("Tones() = %v, want %v", got, want)
	}
}

func TestScaleAccessors(t *testing.T) {
	bits := new(ToneFlagBitsBuilder).
		SetBase(ToneNumberD).
		SetPattern(ToneFlagBitsPattern(ScalePatternMinor)).
		SetType(TFBitsTypeScale).
		Build()
	scale := Scale(bits)

	if got := scale.TFB(); got != bits {
		t.Errorf("TFB() = %#x, want %#x", got, bits)
	}
	if got := scale.Main(); got != ToneNumberD {
		t.Errorf("Main() = %d, want %d", got, ToneNumberD)
	}
	if got := scale.Pattern(); got != ScalePatternMinor {
		t.Errorf("Pattern() = %d, want %d", got, ScalePatternMinor)
	}
	if got, want := scale.String(), "D_minor"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	if got, want := scale.Tones(), toneNumbers(2, 4, 5, 7, 9, 10, 0); !slices.Equal(got, want) {
		t.Errorf("Tones() = %v, want %v", got, want)
	}
}

func TestScaleBuilderDefaults(t *testing.T) {
	builder := new(ScaleBuilder)
	if got := builder.SetMain(ToneNumberG); got != builder {
		t.Error("SetMain() did not return the builder")
	}
	if got := builder.SetPattern(ScalePatternMinor); got != builder {
		t.Error("SetPattern() did not return the builder")
	}

	scale := new(ScaleBuilder).SetMain(ToneNumberD).Build()
	if got := scale.Pattern(); got != ScalePatternMajor {
		t.Errorf("default Pattern() = %d, want %d", got, ScalePatternMajor)
	}
	if got, want := scale.String(), "D_major"; got != want {
		t.Errorf("default String() = %q, want %q", got, want)
	}

	custom := new(ScaleBuilder).SetMain(ToneNumberD).SetPattern(ScalePatternMinor).Build()
	if got := custom.Pattern(); got != ScalePatternMinor {
		t.Errorf("custom Pattern() = %d, want %d", got, ScalePatternMinor)
	}
	if got, want := custom.String(), "D_minor"; got != want {
		t.Errorf("custom String() = %q, want %q", got, want)
	}
}

func TestChordBuilderDefaults(t *testing.T) {
	builder := new(ChordBuilder)
	if got := builder.SetRoot(ToneNumberG); got != builder {
		t.Error("SetRoot() did not return the builder")
	}
	if got := builder.SetPattern(ChordPatternMinor); got != builder {
		t.Error("SetPattern() did not return the builder")
	}

	chord := new(ChordBuilder).SetRoot(ToneNumberD).Build()
	if got := chord.Pattern(); got != ChordPatternMajor {
		t.Errorf("default Pattern() = %d, want %d", got, ChordPatternMajor)
	}
	if got, want := chord.String(), "DM"; got != want {
		t.Errorf("default String() = %q, want %q", got, want)
	}

	custom := new(ChordBuilder).SetRoot(ToneNumberD).SetPattern(ChordPatternMinor).Build()
	if got := custom.Pattern(); got != ChordPatternMinor {
		t.Errorf("custom Pattern() = %d, want %d", got, ChordPatternMinor)
	}
	if got, want := custom.String(), "Dm"; got != want {
		t.Errorf("custom String() = %q, want %q", got, want)
	}
}

func TestListScalePatterns(t *testing.T) {
	cases := scalePatternTestCases()
	want := make([]ScalePattern, len(cases))
	for i, c := range cases {
		want[i] = c.pattern
	}

	got := ListScalePatterns()
	if !slices.Equal(got, want) {
		t.Fatalf("ListScalePatterns() = %v, want %v", got, want)
	}

	seen := make(map[ScalePattern]bool, len(got))
	for _, pattern := range got {
		if seen[pattern] {
			t.Errorf("ListScalePatterns() contains duplicate value %d", pattern)
		}
		seen[pattern] = true
		if strings.HasPrefix(pattern.String(), "ScalePattern(") {
			t.Errorf("listed scale pattern %d has no friendly name", pattern)
		}
	}
}

func TestListChordPatterns(t *testing.T) {
	cases := chordPatternTestCases()
	want := make([]ChordPattern, len(cases))
	for i, c := range cases {
		want[i] = c.pattern
	}

	got := ListChordPatterns()
	if !slices.Equal(got, want) {
		t.Fatalf("ListChordPatterns() = %v, want %v", got, want)
	}

	seen := make(map[ChordPattern]bool, len(got))
	for _, pattern := range got {
		if seen[pattern] {
			t.Errorf("ListChordPatterns() contains duplicate value %d", pattern)
		}
		seen[pattern] = true
		if strings.HasPrefix(pattern.String(), "ChordPattern(") {
			t.Errorf("listed chord pattern %d has no friendly name", pattern)
		}
	}
}

func TestPatternListsReturnCopies(t *testing.T) {
	scales := ListScalePatterns()
	scales[0] = 0
	if got := ListScalePatterns()[0]; got != ScalePatternMajor {
		t.Errorf("ListScalePatterns() shares its backing data: got %d", got)
	}

	chords := ListChordPatterns()
	chords[0] = 0
	if got := ListChordPatterns()[0]; got != ChordPatternMajor {
		t.Errorf("ListChordPatterns() shares its backing data: got %d", got)
	}
}

func TestScaleBuilder(t *testing.T) {

	var tones_str_b strings.Builder
	var tone ToneNumber
	var builder ScaleBuilder
	plist := ListScalePatterns()
	index := 0

	for tone = 0; tone < 12; tone++ {
		for _, pattern := range plist {

			builder.SetPattern(pattern).SetMain(tone)

			scale := builder.Build()
			str := scale.String()
			tones := scale.Tones()

			tones_str_b.Reset()
			for _, tone := range tones {
				tones_str_b.WriteString(tone.String())
				tones_str_b.WriteRune('_')
			}
			tones_str := tones_str_b.String()

			t.Logf("[scale index:%d tones:'%s' text:'%s' ]", index, tones_str, str)

			index++
		}
	}
}

func TestChordBuilder(t *testing.T) {

	var tone ToneNumber
	var builder ChordBuilder
	plist := ListChordPatterns()
	index := 0
	var tones_str_b strings.Builder

	for tone = 0; tone < 12; tone++ {
		for _, pattern := range plist {

			builder.SetPattern(pattern).SetRoot(tone)

			scale := builder.Build()
			str := scale.String()
			tones := scale.Tones()

			tones_str_b.Reset()
			for _, tone := range tones {
				tones_str_b.WriteString(tone.String())
				tones_str_b.WriteRune('_')
			}
			tones_str := tones_str_b.String()

			t.Logf("[chord index:%d tones:'%s' text:'%s' ]", index, tones_str, str)

			index++
		}
	}
}
