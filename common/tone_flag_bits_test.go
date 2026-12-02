package common

import (
	"strings"
	"testing"
)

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
