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

func TestMixerChannelLFHasFastAttackAndSlowRelease(t *testing.T) {
	analyser := &testMixerAnalyser{
		samples: []float32{0.5},
	}
	channel := newInnerMixerChannel(nil, "test", 1)
	channel.analyser = analyser

	start := channel.GetLevelLF()
	analyser.samples = []float32{0.1}
	falling := channel.GetLevelLF()
	analyser.samples = []float32{1}
	rising := channel.GetLevelLF()

	wantFalling := start + LevelDB(float64((-20-start))*innerMixerLevelLFReleaseRate)
	if math.Abs(float64(falling-wantFalling)) > 0.001 {
		t.Fatalf("falling LF = %f dB, want %f dB", falling, wantFalling)
	}
	wantRising := falling + LevelDB(float64((-falling))*innerMixerLevelLFAttackRate)
	if math.Abs(float64(rising-wantRising)) > 0.001 {
		t.Fatalf("rising LF = %f dB, want %f dB", rising, wantRising)
	}

	fallStep := math.Abs(float64(falling - start))
	riseStep := math.Abs(float64(rising - falling))
	if riseStep <= fallStep {
		t.Fatalf("LF attack step %f must be faster than release step %f", riseStep, fallStep)
	}
}
