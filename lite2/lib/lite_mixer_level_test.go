package lib

import (
	"math"
	"testing"

	"github.com/ak47less/step1go/lite2/webaudioapi"
)

type testMixerAnalyser struct {
	webaudioapi.AnalyserNode
	samples []float32
}

func (inst *testMixerAnalyser) GetFFTSize() int {
	return len(inst.samples)
}

func (inst *testMixerAnalyser) GetFloatTimeDomainData(destination []float32) {
	clear(destination)
	copy(destination, inst.samples)
}

func TestMixerChannelLevelUsesTimeDomainPeak(t *testing.T) {
	channel := newInnerMixerChannel(nil, "test", 1)
	channel.analyser = &testMixerAnalyser{
		samples: []float32{0.25, -0.5, 0.125},
	}

	if got := channel.GetLevelHF(); math.Abs(float64(got)-(-6.0206)) > 0.001 {
		t.Fatalf("HF level = %f dB, want -6.0206 dB", got)
	}
	if got := channel.GetLevelLF(); math.Abs(float64(got)-(-6.0206)) > 0.001 {
		t.Fatalf("LF level = %f dB, want -6.0206 dB", got)
	}
	if got := channel.GetLevelMax(); math.Abs(float64(got)-(-6.0206)) > 0.001 {
		t.Fatalf("max level = %f dB, want -6.0206 dB", got)
	}
}

func TestMixerChannelLevelReportsSilence(t *testing.T) {
	channel := newInnerMixerChannel(nil, "test", 1)
	channel.analyser = &testMixerAnalyser{
		samples: []float32{0, 0, 0},
	}

	if got := channel.GetLevelHF(); got != innerMixerLevelSilence {
		t.Fatalf("silent HF level = %f dB, want %f dB", got, innerMixerLevelSilence)
	}
}
