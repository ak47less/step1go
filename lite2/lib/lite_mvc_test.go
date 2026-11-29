package lib

import (
	"errors"
	"testing"

	"github.com/ak47less/step1go/lite2/core"
)

type instrumentSelectionTestView struct {
	track *Track
}

func (inst *instrumentSelectionTestView) IsEngineRunning() bool {
	return false
}

func (inst *instrumentSelectionTestView) GetSPB() core.StepsPerBeat {
	return 4
}

func (inst *instrumentSelectionTestView) GetBPM() core.BPM {
	return 120
}

func (inst *instrumentSelectionTestView) GetFPS() core.FPS {
	return 30
}

func (inst *instrumentSelectionTestView) GetTrackByName(name TrackName) (*Track, error) {
	if inst.track != nil && inst.track.Name == name {
		return inst.track, nil
	}
	return nil, errors.New("track not found")
}

func (inst *instrumentSelectionTestView) GetTrackByIndex(index TrackIndex) (*Track, error) {
	if index == 0 && inst.track != nil {
		return inst.track, nil
	}
	return nil, errors.New("track not found")
}

func (inst *instrumentSelectionTestView) ListTracks() []*Track {
	return []*Track{inst.track}
}

func (inst *instrumentSelectionTestView) ListInstruments() []*InstrumentSelector {
	return nil
}

type failingInstrumentLoader struct {
	err error
}

func (inst *failingInstrumentLoader) LoadInstrument(*InstrumentHolder) (*InstrumentHolder, error) {
	return nil, inst.err
}

func TestSelectInstrumentPreservesCurrentSelectionOnLoadFailure(t *testing.T) {
	loadErr := errors.New("instrument load failed")
	current := InstrumentSelector{
		Name:   "the8bits",
		Label:  "the8bits(triangle)",
		Preset: "triangle",
	}
	track := &Track{
		Name: "track_0",
		InstrumentHolder: InstrumentHolder{
			Selector: current,
			Loader:   &failingInstrumentLoader{err: loadErr},
		},
	}
	controller := &innerController{
		view: &instrumentSelectionTestView{track: track},
	}

	err := controller.SelectInstrumentForTrack(track.Name, &InstrumentSelector{
		Name:   "the8bits",
		Label:  "the8bits(sine)",
		Preset: "sine",
	})
	if !errors.Is(err, loadErr) {
		t.Fatalf("selection error = %v, want %v", err, loadErr)
	}
	if track.InstrumentHolder.Selector != current {
		t.Fatalf("selection changed after load failure: %+v", track.InstrumentHolder.Selector)
	}
}
