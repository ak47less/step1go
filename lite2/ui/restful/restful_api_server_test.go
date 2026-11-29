package restful

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ak47less/step1go/lite2/core"
	"github.com/ak47less/step1go/lite2/lib"
)

type fakeController struct {
	calls              []string
	seekTo             *lib.RelativePosition
	instrumentTrack    lib.TrackName
	instrumentSelector lib.InstrumentSelector
	playErr            error
	startErr           error
	instrumentErr      error
}

// SetSPB implements [lib.Controller].
func (inst *fakeController) SetSPB(spb core.StepsPerBeat) error {
	panic("unimplemented")
}

// SetBPM implements [lib.Controller].
func (inst *fakeController) SetBPM(bpm core.BPM) error {
	panic("unimplemented")
}

// SetFPS implements [lib.Controller].
func (inst *fakeController) SetFPS(fps core.FPS) error {
	panic("unimplemented")
}

func (inst *fakeController) StartEngine() error {
	inst.calls = append(inst.calls, "start_engine")
	return inst.startErr
}

func (inst *fakeController) StopEngine() error {
	inst.calls = append(inst.calls, "stop_engine")
	return nil
}

func (inst *fakeController) RestartEngine() error {
	inst.calls = append(inst.calls, "restart_engine")
	return nil
}

func (inst *fakeController) Play() error {
	inst.calls = append(inst.calls, "play")
	return inst.playErr
}

func (inst *fakeController) Stop() error {
	inst.calls = append(inst.calls, "stop")
	return nil
}

func (inst *fakeController) Pause() error {
	inst.calls = append(inst.calls, "pause")
	return nil
}

func (inst *fakeController) Resume() error {
	inst.calls = append(inst.calls, "resume")
	return nil
}

func (inst *fakeController) Record() error {
	inst.calls = append(inst.calls, "record")
	return nil
}

func (inst *fakeController) Seek(position *lib.RelativePosition) error {
	inst.calls = append(inst.calls, "seek")
	inst.seekTo = position.Clone()
	return nil
}

func (inst *fakeController) SelectInstrumentForTrack(
	trackName lib.TrackName,
	selector *lib.InstrumentSelector,
) error {
	inst.calls = append(inst.calls, "select_instrument")
	inst.instrumentTrack = trackName
	if selector != nil {
		inst.instrumentSelector = *selector
	}
	return inst.instrumentErr
}

type fakeView struct {
	tracks      lib.TrackSlice
	instruments []*lib.InstrumentSelector
}

func (inst *fakeView) IsEngineRunning() bool {
	return false
}

func (inst *fakeView) GetSPB() core.StepsPerBeat {
	return 4
}

func (inst *fakeView) GetBPM() core.BPM {
	return 120
}

func (inst *fakeView) GetFPS() core.FPS {
	return 30
}

func (inst *fakeView) GetTrackByName(name lib.TrackName) (*lib.Track, error) {
	for _, track := range inst.tracks {
		if track != nil && track.Name == name {
			return track, nil
		}
	}
	return nil, errors.New("track not found")
}

func (inst *fakeView) GetTrackByIndex(index lib.TrackIndex) (*lib.Track, error) {
	if int(index) >= len(inst.tracks) || inst.tracks[index] == nil {
		return nil, errors.New("track not found")
	}
	return inst.tracks[index], nil
}

func (inst *fakeView) ListTracks() []*lib.Track {
	return inst.tracks
}

func (inst *fakeView) ListInstruments() []*lib.InstrumentSelector {
	return inst.instruments
}

func testInstrumentCatalog() []*lib.InstrumentSelector {
	return []*lib.InstrumentSelector{
		{Name: "the8bits", Label: "the8bits(noise)", Preset: "noise"},
		{Name: "the8bits", Label: "the8bits(sawtooth)", Preset: "sawtooth"},
		{Name: "the8bits", Label: "the8bits(sine)", Preset: "sine"},
		{Name: "the8bits", Label: "the8bits(square)", Preset: "square"},
		{Name: "the8bits", Label: "the8bits(triangle)", Preset: "triangle"},
	}
}

type fakeTransport struct {
	position *lib.RelativePosition
}

func (inst *fakeTransport) Play() error {
	return nil
}

func (inst *fakeTransport) Record() error {
	return nil
}

func (inst *fakeTransport) Stop() error {
	return nil
}

func (inst *fakeTransport) Pause() error {
	return nil
}

func (inst *fakeTransport) Resume() error {
	return nil
}

func (inst *fakeTransport) Seek(*lib.RelativePosition) error {
	return nil
}

func (inst *fakeTransport) GetCurrentPosition() *lib.RelativePosition {
	return inst.position
}

func newTestWebServer(t *testing.T) (*innerWebServer, *fakeController) {
	t.Helper()

	document := &core.Timeline{
		Name:   "@document",
		Type:   core.TimelineTypeDocument,
		Length: 60,
	}
	engineContext := &lib.EngineContext{
		Started: true,
	}

	tls := &engineContext.Timelines
	tls.Document = document
	tls.Engine = &core.Timeline{Name: "@engine", Type: core.TimelineTypeEngine}
	tls.Transport = &core.Timeline{Name: "@transport", Type: core.TimelineTypeTransport}
	tls.Step = &core.Timeline{Name: "@step", Type: core.TimelineTypeStep}
	tls.Frame = &core.Timeline{Name: "@frame", Type: core.TimelineTypeFrame}

	transportContext := &lib.TransportContext{
		Playing: true,
	}
	transport := &fakeTransport{
		position: &lib.RelativePosition{
			Ref: document,
			Pos: 12.5,
		},
	}

	cube := new(lib.Cube)
	err := cube.Init(&lib.CubeConfig{
		BankListCapacity:  2,
		BankListLength:    2,
		StepListCapacity:  2,
		StepListLength:    2,
		TrackListCapacity: 2,
		TrackListLength:   2,
	})
	if err != nil {
		t.Fatalf("init cube: %v", err)
	}

	context := &lib.ApplicationContext{
		EngineContext:    engineContext,
		TransportContext: transportContext,
		SequencerContext: &lib.SequencerContext{Cube: *cube},
		Transport:        transport,
	}
	transportContext.AC = context
	transportContext.Transport = transport
	engineContext.AC = context

	mixer := lib.NewMixer()
	mixer.Update(context)
	context.Mixer = mixer
	for _, track := range cube.Tracks {
		channel, err := mixer.OpenChannel(lib.MixerChannelName(track.Name))
		if err != nil {
			t.Fatalf("open mixer channel for %q: %v", track.Name, err)
		}
		track.MixerChannel = channel
	}

	catalog := testInstrumentCatalog()
	context.View = &fakeView{
		tracks:      cube.Tracks,
		instruments: catalog,
	}
	for _, track := range cube.Tracks {
		track.InstrumentHolder.Selector = *catalog[len(catalog)-1]
	}

	controller := new(fakeController)
	context.Controller = controller

	web := new(innerWebServer)
	if err := web.init(context, &lib.WebServerConfig{}); err != nil {
		t.Fatalf("init web server: %v", err)
	}
	return web, controller
}

func performRequest(handler http.Handler, method, target, body string) *httptest.ResponseRecorder {
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	request := httptest.NewRequest(method, target, reader)
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func requireSPAAsset(t *testing.T, handler http.Handler, target string) string {
	t.Helper()
	response := performRequest(handler, http.MethodGet, target, "")
	if response.Code != http.StatusOK {
		t.Fatalf("%s status = %d, want %d", target, response.Code, http.StatusOK)
	}
	return response.Body.String()
}

func decodeErrorCode(t *testing.T, response *httptest.ResponseRecorder) string {
	t.Helper()
	var payload apiErrorResponse
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	return payload.Error.Code
}

func TestHealthAndErrorResponses(t *testing.T) {
	web, _ := newTestWebServer(t)
	handler := web.handler()

	response := performRequest(handler, http.MethodGet, "/api/v1/health", "")
	if response.Code != http.StatusOK {
		t.Fatalf("health status = %d, want %d", response.Code, http.StatusOK)
	}
	var health struct {
		OK      bool   `json:"ok"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &health); err != nil {
		t.Fatalf("decode health: %v", err)
	}
	if !health.OK || health.Version == "" {
		t.Fatalf("unexpected health response: %+v", health)
	}

	response = performRequest(handler, http.MethodPost, "/api/v1/health", "{}")
	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("method status = %d, want %d", response.Code, http.StatusMethodNotAllowed)
	}
	if code := decodeErrorCode(t, response); code != "METHOD_NOT_ALLOWED" {
		t.Fatalf("error code = %q", code)
	}

	response = performRequest(handler, http.MethodGet, "/api/v1/missing", "")
	if response.Code != http.StatusNotFound {
		t.Fatalf("not-found status = %d, want %d", response.Code, http.StatusNotFound)
	}
	if code := decodeErrorCode(t, response); code != "NOT_FOUND" {
		t.Fatalf("error code = %q", code)
	}
}

func TestSPAIsMountedAtRoot(t *testing.T) {
	web, _ := newTestWebServer(t)
	handler := web.handler()

	for _, target := range []string{"/", "/projects/current"} {
		response := performRequest(handler, http.MethodGet, target, "")
		if response.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want %d", target, response.Code, http.StatusOK)
		}
		if contentType := response.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "text/html") {
			t.Fatalf("%s content type = %q", target, contentType)
		}
		if !strings.Contains(response.Body.String(), "<!DOCTYPE html>") {
			t.Fatalf("%s did not return spa.html", target)
		}
		if !strings.Contains(response.Body.String(), "STEP1 Lite2") ||
			!strings.Contains(response.Body.String(), "批量 Action") {
			t.Fatalf("%s did not return the SPA application", target)
		}
		if !strings.Contains(response.Body.String(), `href="/spa.css"`) ||
			!strings.Contains(response.Body.String(), `src="/spa.js"`) {
			t.Fatalf("%s did not reference split SPA assets", target)
		}
	}

	for _, asset := range []struct {
		path        string
		contentType string
	}{
		{path: "/spa.css", contentType: "text/css"},
		{path: "/spa.js", contentType: "javascript"},
	} {
		response := performRequest(handler, http.MethodGet, asset.path, "")
		if response.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want %d", asset.path, response.Code, http.StatusOK)
		}
		if contentType := response.Header().Get("Content-Type"); !strings.Contains(contentType, asset.contentType) {
			t.Fatalf("%s content type = %q, want %q", asset.path, contentType, asset.contentType)
		}
	}

	response := performRequest(handler, http.MethodGet, "/missing.js", "")
	if response.Code != http.StatusNotFound {
		t.Fatalf("missing asset status = %d, want %d", response.Code, http.StatusNotFound)
	}

	response = performRequest(handler, http.MethodPost, "/projects/current", "{}")
	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("SPA POST status = %d, want %d", response.Code, http.StatusMethodNotAllowed)
	}
}

func TestSPAIncludesCellNoteEditor(t *testing.T) {
	web, _ := newTestWebServer(t)
	handler := web.handler()

	html := requireSPAAsset(t, handler, "/")
	htmlMarkers := []string{
		`id="cell-form"`,
		`id="note-number"`,
		`id="note-velocity"`,
		`id="save-cell-note"`,
		`id="clear-cell-note"`,
	}
	for _, marker := range htmlMarkers {
		if !strings.Contains(html, marker) {
			t.Fatalf("SPA HTML does not contain cell note editor marker %q", marker)
		}
	}

	script := requireSPAAsset(t, handler, "/spa.js")
	scriptMarkers := []string{
		"`/cells/${encodeURIComponent(cellName)}`",
		"body: { note: { number, velocity } }",
		"body: { note: null }",
		`classes.push("has-note")`,
	}
	for _, marker := range scriptMarkers {
		if !strings.Contains(script, marker) {
			t.Fatalf("SPA script does not contain cell note editor marker %q", marker)
		}
	}
}

func TestSPAIncludesQuickCellEditMode(t *testing.T) {
	web, _ := newTestWebServer(t)
	handler := web.handler()

	html := requireSPAAsset(t, handler, "/")
	for _, marker := range []string{
		`id="quick-edit-mode"`,
		`class="quick-edit-toggle"`,
		`class="sequence-panel-tools"`,
	} {
		if !strings.Contains(html, marker) {
			t.Fatalf("SPA HTML does not contain quick edit marker %q", marker)
		}
	}

	script := requireSPAAsset(t, handler, "/spa.js")
	for _, marker := range []string{
		"function setQuickEditMode(enabled)",
		"async function quickToggleCellNote(name)",
		"state.quickEditSaving",
		"state.quickEditMode",
		`body: { note }`,
	} {
		if !strings.Contains(script, marker) {
			t.Fatalf("SPA script does not contain quick edit marker %q", marker)
		}
	}

	stylesheet := requireSPAAsset(t, handler, "/spa.css")
	for _, marker := range []string{
		".quick-edit-toggle",
		".quick-edit-switch",
		".is-quick-edit",
		".is-quick-pending",
	} {
		if !strings.Contains(stylesheet, marker) {
			t.Fatalf("SPA stylesheet does not contain quick edit marker %q", marker)
		}
	}
}

func TestSPAIncludesTrackInstrumentSelector(t *testing.T) {
	web, _ := newTestWebServer(t)
	handler := web.handler()

	html := requireSPAAsset(t, handler, "/")
	htmlMarkers := []string{
		`id="track-instrument-form"`,
		`id="track-instrument-current"`,
		`id="track-instrument-meta"`,
		`id="track-instrument-select"`,
		`id="save-track-instrument"`,
	}
	for _, marker := range htmlMarkers {
		if !strings.Contains(html, marker) {
			t.Fatalf("SPA HTML does not contain track instrument marker %q", marker)
		}
	}

	script := requireSPAAsset(t, handler, "/spa.js")
	scriptMarkers := []string{
		`api("/instruments")`,
		"function loadTrackInstrument(index)",
		"function saveTrackInstrument(event)",
		"`/tracks/${encodeURIComponent(index)}/instrument`",
		"method: \"PUT\"",
		"name: selected.name",
		"preset: selected.preset",
	}
	for _, marker := range scriptMarkers {
		if !strings.Contains(script, marker) {
			t.Fatalf("SPA script does not contain track instrument marker %q", marker)
		}
	}

	stylesheet := requireSPAAsset(t, handler, "/spa.css")
	for _, marker := range []string{
		".instrument-form",
		".instrument-readout",
	} {
		if !strings.Contains(stylesheet, marker) {
			t.Fatalf("SPA stylesheet does not contain track instrument marker %q", marker)
		}
	}
}

func TestSPAIncludesMidiKeyboard(t *testing.T) {
	web, _ := newTestWebServer(t)
	handler := web.handler()

	html := requireSPAAsset(t, handler, "/")
	htmlMarkers := []string{
		`id="midi-keyboard"`,
		`id="midi-octave"`,
		`id="midi-channel"`,
		`id="midi-velocity"`,
		`id="midi-activity"`,
	}
	for _, marker := range htmlMarkers {
		if !strings.Contains(html, marker) {
			t.Fatalf("SPA HTML does not contain MIDI keyboard marker %q", marker)
		}
	}

	script := requireSPAAsset(t, handler, "/spa.js")
	scriptMarkers := []string{
		`const MIDI_PC_KEYS`,
		`"/midi/events"`,
		`sendMidiEvent("note_on"`,
		`sendMidiEvent("note_off"`,
		`startMidiPointer`,
		`moveMidiPointer`,
		`releaseAllMidiNotes`,
	}
	for _, marker := range scriptMarkers {
		if !strings.Contains(script, marker) {
			t.Fatalf("SPA script does not contain MIDI keyboard marker %q", marker)
		}
	}
}

func TestSPAIncludesMixerPanel(t *testing.T) {
	web, _ := newTestWebServer(t)
	handler := web.handler()

	html := requireSPAAsset(t, handler, "/")
	htmlMarkers := []string{
		`id="mixer-heading"`,
		`id="mixer-summary"`,
		`id="mixer-open-form"`,
		`id="mixer-reset-all"`,
		`id="mixer-channels"`,
	}
	for _, marker := range htmlMarkers {
		if !strings.Contains(html, marker) {
			t.Fatalf("SPA HTML does not contain mixer panel marker %q", marker)
		}
	}

	script := requireSPAAsset(t, handler, "/spa.js")
	scriptMarkers := []string{
		`api("/mixer")`,
		`/mixer/channels/${encodeURIComponent(name)}`,
		`/levels/reset-max`,
		`data-mixer-control="gain"`,
		`mixer-control-deck`,
		`hfFill.style.height`,
		`data-mixer-marker="lf"`,
		`data-mixer-marker="max"`,
		`lfMarker.style.bottom`,
		`MIXER_LEVEL_SCALE`,
		`mixer-meter-scale`,
		`data-level-db`,
		`refreshMixerLevels`,
		`window.setInterval(refreshMixerLevels`,
	}
	for _, marker := range scriptMarkers {
		if !strings.Contains(script, marker) {
			t.Fatalf("SPA script does not contain mixer panel marker %q", marker)
		}
	}

	stylesheet := requireSPAAsset(t, handler, "/spa.css")
	for _, marker := range []string{
		".mixer-strip",
		".mixer-control-deck",
		".mixer-meter-track",
		".mixer-meter-scale",
		".mixer-level-marker",
		".mixer-max-marker",
		"writing-mode: vertical-lr",
		".mixer-toggle",
	} {
		if !strings.Contains(stylesheet, marker) {
			t.Fatalf("SPA stylesheet does not contain mixer panel marker %q", marker)
		}
	}
}

func TestSPAIncludesTransportPositionRefresh(t *testing.T) {
	web, _ := newTestWebServer(t)
	handler := web.handler()
	script := requireSPAAsset(t, handler, "/spa.js")

	for _, marker := range []string{
		"refreshTransportPosition",
		"transportPollInFlight",
		"window.setInterval(refreshTransportPosition, 100)",
	} {
		if !strings.Contains(script, marker) {
			t.Fatalf("SPA script does not contain transport refresh marker %q", marker)
		}
	}
}

func TestSPAIncludesTransportPositions(t *testing.T) {
	web, _ := newTestWebServer(t)
	handler := web.handler()

	html := requireSPAAsset(t, handler, "/")
	for _, marker := range []string{
		`id="position-playback"`,
		`id="position-preload"`,
		`id="position-selection"`,
		`id="position-raw"`,
		`id="position-stop-at"`,
		`id="position-frame-step"`,
	} {
		if !strings.Contains(html, marker) {
			t.Fatalf("SPA HTML does not contain transport positions marker %q", marker)
		}
	}

	script := requireSPAAsset(t, handler, "/spa.js")
	for _, marker := range []string{
		`api("/transport/positions")`,
		"function renderPositions()",
		"state.positions",
		"refreshTransportPosition",
	} {
		if !strings.Contains(script, marker) {
			t.Fatalf("SPA script does not contain transport positions marker %q", marker)
		}
	}

	stylesheet := requireSPAAsset(t, handler, "/spa.css")
	for _, marker := range []string{
		".position-detail-grid",
		".position-detail",
	} {
		if !strings.Contains(stylesheet, marker) {
			t.Fatalf("SPA stylesheet does not contain transport positions marker %q", marker)
		}
	}
}

func TestSPAIncludesCurrentStepHighlight(t *testing.T) {
	web, _ := newTestWebServer(t)
	handler := web.handler()

	script := requireSPAAsset(t, handler, "/spa.js")
	for _, marker := range []string{
		"function currentStepIndex()",
		"function renderCurrentStep()",
		"state.positions.stepIndex",
		"is-current-step",
		`data-step-index="${step.index}"`,
		"renderCurrentStep();",
	} {
		if !strings.Contains(script, marker) {
			t.Fatalf("SPA script does not contain current step marker %q", marker)
		}
	}

	stylesheet := requireSPAAsset(t, handler, "/spa.css")
	for _, marker := range []string{
		".step-head.is-current-step",
		".seq-cell.is-current-step",
		".seq-cell.is-current-step::after",
	} {
		if !strings.Contains(stylesheet, marker) {
			t.Fatalf("SPA stylesheet does not contain current step marker %q", marker)
		}
	}
}

func TestTransportPositions(t *testing.T) {
	web, _ := newTestWebServer(t)
	handler := web.handler()

	engineContext := web.context.EngineContext
	engineContext.Positions = lib.Positions{
		Playback:       12.5,
		Preload:        13.5,
		SelectionBegin: 4,
		SelectionEnd:   8,
		Raw: &lib.RelativePosition{
			Ref: engineContext.Timelines.Engine,
			Pos: 2.5,
		},
		StopAt: &lib.RelativePosition{
			Ref: engineContext.Timelines.Document,
			Pos: 12.5,
		},
		Frame:        250,
		StepIndex:    4,
		StepPosition: 20,
	}

	response := performRequest(handler, http.MethodGet, "/api/v1/transport/positions", "")
	if response.Code != http.StatusOK {
		t.Fatalf("transport positions status = %d, body = %s",
			response.Code, response.Body.String())
	}

	var positions transportPositionsResource
	if err := json.Unmarshal(response.Body.Bytes(), &positions); err != nil {
		t.Fatalf("decode transport positions: %v", err)
	}
	if positions.Playback != 12.5 || positions.Preload != 13.5 ||
		positions.SelectionBegin != 4 || positions.SelectionEnd != 8 ||
		positions.Frame != 250 || positions.StepIndex != 4 ||
		positions.StepPosition != 20 {
		t.Fatalf("unexpected transport positions: %+v", positions)
	}
	if positions.Raw == nil || positions.Raw.Position != 2.5 ||
		positions.Raw.Timeline != "@engine" {
		t.Fatalf("unexpected raw position: %+v", positions.Raw)
	}
	if positions.StopAt == nil || positions.StopAt.Position != 12.5 ||
		positions.StopAt.Timeline != "@document" {
		t.Fatalf("unexpected stop-at position: %+v", positions.StopAt)
	}

	response = performRequest(handler, http.MethodPost, "/api/v1/transport/positions", "{}")
	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("transport positions POST status = %d, want %d",
			response.Code, http.StatusMethodNotAllowed)
	}

	uninitialized := new(innerWebServer)
	response = performRequest(uninitialized.handler(), http.MethodGet,
		"/api/v1/transport/positions", "")
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("uninitialized transport positions status = %d, want %d",
			response.Code, http.StatusServiceUnavailable)
	}
}

func TestStatusAndCommands(t *testing.T) {
	web, controller := newTestWebServer(t)
	handler := web.handler()

	response := performRequest(handler, http.MethodGet,
		"/api/v1/status?keys=engine.started,transport.playing,unknown.key", "")
	if response.Code != http.StatusOK {
		t.Fatalf("status code = %d", response.Code)
	}
	var statusResponse struct {
		Status map[string]any `json:"status"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &statusResponse); err != nil {
		t.Fatalf("decode status: %v", err)
	}
	if statusResponse.Status["engine.started"] != float64(1) ||
		statusResponse.Status["transport.playing"] != float64(1) {
		t.Fatalf("unexpected status: %#v", statusResponse.Status)
	}
	if _, ok := statusResponse.Status["unknown.key"]; ok {
		t.Fatal("unknown status key must be omitted")
	}

	response = performRequest(handler, http.MethodPost, "/api/v1/engine/start", "{}")
	if response.Code != http.StatusOK {
		t.Fatalf("start engine code = %d", response.Code)
	}
	if len(controller.calls) != 1 || controller.calls[0] != "start_engine" {
		t.Fatalf("controller calls = %v", controller.calls)
	}

	response = performRequest(handler, http.MethodPut, "/api/v1/transport/position",
		`{"position":2.5,"timeline":"@document"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("seek code = %d, body = %s", response.Code, response.Body.String())
	}

	doc_tline := web.context.EngineContext.Timelines.Document

	if controller.seekTo == nil || float64(controller.seekTo.Pos) != 2.5 ||
		controller.seekTo.Ref != doc_tline {
		t.Fatalf("unexpected seek target: %+v", controller.seekTo)
	}
}

func TestCubeResourcesAndPatch(t *testing.T) {
	web, _ := newTestWebServer(t)
	handler := web.handler()

	response := performRequest(handler, http.MethodGet, "/api/v1/cube", "")
	if response.Code != http.StatusOK {
		t.Fatalf("cube code = %d", response.Code)
	}
	var cube cubeResource
	if err := json.Unmarshal(response.Body.Bytes(), &cube); err != nil {
		t.Fatalf("decode cube: %v", err)
	}
	if cube.Banks.Length != 2 || cube.Steps.Length != 2 || cube.Tracks.Length != 2 {
		t.Fatalf("unexpected cube: %+v", cube)
	}

	response = performRequest(handler, http.MethodPatch, "/api/v1/tracks/0",
		`{"label":"Bass","enabled":true,"gainDb":-6,"channel":-1}`)
	if response.Code != http.StatusOK {
		t.Fatalf("patch track code = %d, body = %s", response.Code, response.Body.String())
	}
	var track trackResource
	if err := json.Unmarshal(response.Body.Bytes(), &track); err != nil {
		t.Fatalf("decode track: %v", err)
	}
	if track.Label != "Bass" || !track.Enabled || track.GainDB != -6 || track.Channel != -1 {
		t.Fatalf("unexpected track: %+v", track)
	}

	response = performRequest(handler, http.MethodPatch, "/api/v1/banks/0",
		`{"label":"Verse"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("patch bank code = %d", response.Code)
	}

	response = performRequest(handler, http.MethodGet,
		"/api/v1/cells?bankIndex=1&stepIndex=0&trackIndex=1", "")
	if response.Code != http.StatusOK {
		t.Fatalf("cells code = %d", response.Code)
	}
	var cells cellListResource
	if err := json.Unmarshal(response.Body.Bytes(), &cells); err != nil {
		t.Fatalf("decode cells: %v", err)
	}
	if len(cells.Items) != 1 || cells.Items[0].Name != "b1_s0_t1" {
		t.Fatalf("unexpected cells: %+v", cells.Items)
	}

	response = performRequest(handler, http.MethodGet, "/api/v1/cells/b1_s0_t1", "")
	if response.Code != http.StatusOK {
		t.Fatalf("cell code = %d", response.Code)
	}
}

func TestInstrumentSelection(t *testing.T) {
	web, controller := newTestWebServer(t)
	handler := web.handler()

	response := performRequest(handler, http.MethodGet, "/api/v1/instruments", "")
	if response.Code != http.StatusOK {
		t.Fatalf("instrument list code = %d, body = %s", response.Code, response.Body.String())
	}
	var instruments instrumentListResource
	if err := json.Unmarshal(response.Body.Bytes(), &instruments); err != nil {
		t.Fatalf("decode instruments: %v", err)
	}
	if len(instruments.Items) != 5 {
		t.Fatalf("instrument count = %d, want 5", len(instruments.Items))
	}
	for index := 1; index < len(instruments.Items); index++ {
		if instruments.Items[index-1].Label > instruments.Items[index].Label {
			t.Fatalf("instruments are not sorted by label: %+v", instruments.Items)
		}
	}

	response = performRequest(handler, http.MethodGet, "/api/v1/tracks/0/instrument", "")
	if response.Code != http.StatusOK {
		t.Fatalf("track instrument code = %d, body = %s", response.Code, response.Body.String())
	}
	var initial instrumentResource
	if err := json.Unmarshal(response.Body.Bytes(), &initial); err != nil {
		t.Fatalf("decode track instrument: %v", err)
	}
	if initial.Name != "the8bits" || initial.Preset != "triangle" {
		t.Fatalf("initial instrument = %+v", initial)
	}

	response = performRequest(handler, http.MethodPut, "/api/v1/tracks/0/instrument",
		`{"name":"the8bits","preset":"sine"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("select instrument code = %d, body = %s", response.Code, response.Body.String())
	}
	var selected instrumentResource
	if err := json.Unmarshal(response.Body.Bytes(), &selected); err != nil {
		t.Fatalf("decode selected instrument: %v", err)
	}
	if selected.Name != "the8bits" || selected.Preset != "sine" ||
		selected.Label != "the8bits(sine)" {
		t.Fatalf("selected instrument = %+v", selected)
	}
	if controller.instrumentTrack != "track_0" ||
		controller.instrumentSelector.Name != "the8bits" ||
		controller.instrumentSelector.Preset != "sine" {
		t.Fatalf("controller selection = track %q, instrument %+v",
			controller.instrumentTrack, controller.instrumentSelector)
	}

	tests := []struct {
		name   string
		method string
		target string
		body   string
		status int
		code   string
	}{
		{
			name:   "missing name",
			method: http.MethodPut,
			target: "/api/v1/tracks/0/instrument",
			body:   `{"preset":"triangle"}`,
			status: http.StatusBadRequest,
			code:   "INVALID_PARAMETER",
		},
		{
			name:   "missing preset",
			method: http.MethodPut,
			target: "/api/v1/tracks/0/instrument",
			body:   `{"name":"the8bits"}`,
			status: http.StatusBadRequest,
			code:   "INVALID_PARAMETER",
		},
		{
			name:   "unknown field",
			method: http.MethodPut,
			target: "/api/v1/tracks/0/instrument",
			body:   `{"name":"the8bits","preset":"sine","label":"custom"}`,
			status: http.StatusBadRequest,
			code:   "INVALID_PARAMETER",
		},
		{
			name:   "unknown instrument",
			method: http.MethodPut,
			target: "/api/v1/tracks/0/instrument",
			body:   `{"name":"unknown","preset":"triangle"}`,
			status: http.StatusUnprocessableEntity,
			code:   "INSTRUMENT_NOT_FOUND",
		},
		{
			name:   "get track not found",
			method: http.MethodGet,
			target: "/api/v1/tracks/99/instrument",
			status: http.StatusNotFound,
			code:   "NOT_FOUND",
		},
		{
			name:   "select track not found",
			method: http.MethodPut,
			target: "/api/v1/tracks/99/instrument",
			body:   `{"name":"the8bits","preset":"triangle"}`,
			status: http.StatusNotFound,
			code:   "NOT_FOUND",
		},
		{
			name:   "invalid track index",
			method: http.MethodGet,
			target: "/api/v1/tracks/not-a-number/instrument",
			status: http.StatusBadRequest,
			code:   "INVALID_PATH_PARAMETER",
		},
		{
			name:   "method not allowed",
			method: http.MethodPost,
			target: "/api/v1/tracks/0/instrument",
			body:   `{}`,
			status: http.StatusMethodNotAllowed,
			code:   "METHOD_NOT_ALLOWED",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := performRequest(handler, test.method, test.target, test.body)
			if response.Code != test.status {
				t.Fatalf("code = %d, want %d, body = %s",
					response.Code, test.status, response.Body.String())
			}
			if code := decodeErrorCode(t, response); code != test.code {
				t.Fatalf("error code = %q, want %q", code, test.code)
			}
		})
	}

	controller.instrumentErr = errors.New("cannot create audio nodes")
	response = performRequest(handler, http.MethodPut, "/api/v1/tracks/0/instrument",
		`{"name":"the8bits","preset":"square"}`)
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("load failure code = %d, body = %s", response.Code, response.Body.String())
	}
	if code := decodeErrorCode(t, response); code != "INSTRUMENT_LOAD_FAILED" {
		t.Fatalf("load failure code = %q", code)
	}
}

func TestCellNotePatch(t *testing.T) {
	web, _ := newTestWebServer(t)
	handler := web.handler()

	response := performRequest(handler, http.MethodGet, "/api/v1/cells/b1_s0_t1", "")
	if response.Code != http.StatusOK {
		t.Fatalf("cell code = %d", response.Code)
	}
	var cell cellResource
	if err := json.Unmarshal(response.Body.Bytes(), &cell); err != nil {
		t.Fatalf("decode cell: %v", err)
	}
	if cell.Note != nil {
		t.Fatalf("initial note = %+v, want null", cell.Note)
	}

	response = performRequest(handler, http.MethodPatch, "/api/v1/cells/b1_s0_t1",
		`{"note":{"number":60,"velocity":100}}`)
	if response.Code != http.StatusOK {
		t.Fatalf("patch cell note code = %d, body = %s", response.Code, response.Body.String())
	}
	if err := json.Unmarshal(response.Body.Bytes(), &cell); err != nil {
		t.Fatalf("decode patched cell: %v", err)
	}
	if cell.Note == nil || cell.Note.Number != 60 || cell.Note.Velocity != 100 {
		t.Fatalf("patched note = %+v", cell.Note)
	}

	response = performRequest(handler, http.MethodGet, "/api/v1/cells/b1_s0_t1", "")
	if response.Code != http.StatusOK {
		t.Fatalf("get patched cell code = %d", response.Code)
	}
	if err := json.Unmarshal(response.Body.Bytes(), &cell); err != nil {
		t.Fatalf("decode fetched cell: %v", err)
	}
	if cell.Note == nil || cell.Note.Number != 60 || cell.Note.Velocity != 100 {
		t.Fatalf("fetched note = %+v", cell.Note)
	}

	response = performRequest(handler, http.MethodPatch, "/api/v1/cells/b1_s0_t1",
		`{"note":null}`)
	if response.Code != http.StatusOK {
		t.Fatalf("clear cell note code = %d, body = %s", response.Code, response.Body.String())
	}
	if err := json.Unmarshal(response.Body.Bytes(), &cell); err != nil {
		t.Fatalf("decode cleared cell: %v", err)
	}
	if cell.Note != nil {
		t.Fatalf("cleared note = %+v, want null", cell.Note)
	}

	tests := []struct {
		name   string
		target string
		body   string
		status int
		code   string
	}{
		{
			name:   "missing note",
			target: "/api/v1/cells/b1_s0_t1",
			body:   `{}`,
			status: http.StatusBadRequest,
			code:   "INVALID_PARAMETER",
		},
		{
			name:   "missing number",
			target: "/api/v1/cells/b1_s0_t1",
			body:   `{"note":{"velocity":100}}`,
			status: http.StatusBadRequest,
			code:   "INVALID_PARAMETER",
		},
		{
			name:   "missing velocity",
			target: "/api/v1/cells/b1_s0_t1",
			body:   `{"note":{"number":60}}`,
			status: http.StatusBadRequest,
			code:   "INVALID_PARAMETER",
		},
		{
			name:   "number out of range",
			target: "/api/v1/cells/b1_s0_t1",
			body:   `{"note":{"number":128,"velocity":100}}`,
			status: http.StatusBadRequest,
			code:   "INVALID_PARAMETER",
		},
		{
			name:   "velocity out of range",
			target: "/api/v1/cells/b1_s0_t1",
			body:   `{"note":{"number":60,"velocity":-1}}`,
			status: http.StatusBadRequest,
			code:   "INVALID_PARAMETER",
		},
		{
			name:   "unknown note field",
			target: "/api/v1/cells/b1_s0_t1",
			body:   `{"note":{"number":60,"velocity":100,"channel":1}}`,
			status: http.StatusBadRequest,
			code:   "INVALID_JSON",
		},
		{
			name:   "unknown cell field",
			target: "/api/v1/cells/b1_s0_t1",
			body:   `{"note":{"number":60,"velocity":100},"cc":1}`,
			status: http.StatusBadRequest,
			code:   "INVALID_JSON",
		},
		{
			name:   "cell not found",
			target: "/api/v1/cells/b9_s9_t9",
			body:   `{"note":{"number":60,"velocity":100}}`,
			status: http.StatusNotFound,
			code:   "NOT_FOUND",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := performRequest(handler, http.MethodPatch, test.target, test.body)
			if response.Code != test.status {
				t.Fatalf("code = %d, want %d, body = %s", response.Code, test.status, response.Body.String())
			}
			if code := decodeErrorCode(t, response); code != test.code {
				t.Fatalf("error code = %q, want %q", code, test.code)
			}
		})
	}
}

func TestBatchActions(t *testing.T) {
	web, controller := newTestWebServer(t)
	handler := web.handler()

	body := `{
		"actions": [
			{"name": "start_engine", "params": {}},
			{"name": "status", "all": false, "keys": ["engine.started"]}
		]
	}`
	response := performRequest(handler, http.MethodPost, "/api/v1/actions", body)
	if response.Code != http.StatusOK {
		t.Fatalf("actions code = %d, body = %s", response.Code, response.Body.String())
	}
	var result batchResponse
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode actions: %v", err)
	}
	if len(result.Results) != 2 || !result.Results[0].OK || !result.Results[1].OK {
		t.Fatalf("unexpected action results: %+v", result.Results)
	}
	if result.Status["engine.started"] != float64(1) {
		t.Fatalf("unexpected action status: %#v", result.Status)
	}
	if len(controller.calls) != 1 || controller.calls[0] != "start_engine" {
		t.Fatalf("controller calls = %v", controller.calls)
	}

	controller.playErr = errors.New("engine must not be started while playing")
	response = performRequest(handler, http.MethodPost, "/api/v1/actions",
		`{"actions":[{"name":"play"}]}`)
	if response.Code != http.StatusConflict {
		t.Fatalf("failed action code = %d, want %d", response.Code, http.StatusConflict)
	}
	if code := decodeErrorCode(t, response); code != "INVALID_STATE" {
		t.Fatalf("failed action code = %q", code)
	}

	response = performRequest(handler, http.MethodPost, "/api/v1/actions",
		`{"actions":[{"name":"unknown"}]}`)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("unknown action code = %d", response.Code)
	}
	if code := decodeErrorCode(t, response); code != "UNKNOWN_ACTION" {
		t.Fatalf("unknown action code = %q", code)
	}
}

func TestServerStartAndStop(t *testing.T) {
	web, _ := newTestWebServer(t)
	web.host = "127.0.0.1"
	web.port = 0

	if err := web.start(); err != nil {
		if strings.Contains(err.Error(), "operation not permitted") {
			t.Skipf("network sockets are unavailable in this environment: %v", err)
		}
		t.Fatalf("start server: %v", err)
	}
	address := web.serverAddress()
	if address == "" {
		t.Fatal("server address is empty")
	}

	client := &http.Client{Timeout: 2 * time.Second}
	response, err := client.Get("http://" + address + "/api/v1/health")
	if err != nil {
		t.Fatalf("request health: %v", err)
	}
	if response.StatusCode != http.StatusOK {
		t.Fatalf("health status = %d", response.StatusCode)
	}
	response.Body.Close()

	response, err = client.Get("http://" + address + "/")
	if err != nil {
		t.Fatalf("request SPA: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("SPA status = %d", response.StatusCode)
	}
	if contentType := response.Header.Get("Content-Type"); !strings.HasPrefix(contentType, "text/html") {
		t.Fatalf("SPA content type = %q", contentType)
	}

	if err := web.stop(); err != nil {
		t.Fatalf("stop server: %v", err)
	}
	if err := web.stop(); err != nil {
		t.Fatalf("stop server twice: %v", err)
	}
}
