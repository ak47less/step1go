package restful

import (
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/ak47less/step1go/lite2/lib"
)

type instrumentResource struct {
	Name   string `json:"name"`
	Label  string `json:"label"`
	Preset string `json:"preset"`
}

type instrumentListResource struct {
	Items []instrumentResource `json:"items"`
}

type selectInstrumentRequest struct {
	Name   string `json:"name"`
	Preset string `json:"preset"`
}

func (inst *innerWebServer) handleInstruments(w http.ResponseWriter, r *http.Request) {
	if !allowMethods(w, r, http.MethodGet, http.MethodHead) {
		return
	}

	view := inst.applicationView()
	if view == nil {
		writeAPIError(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE",
			"instrument catalog is not available", nil)
		return
	}

	selectors := view.ListInstruments()
	items := make([]instrumentResource, 0, len(selectors))
	for _, selector := range selectors {
		if selector == nil {
			continue
		}
		items = append(items, makeInstrumentResource(selector))
	}
	sort.SliceStable(items, func(i, j int) bool {
		return items[i].Label < items[j].Label
	})

	writeJSON(w, http.StatusOK, instrumentListResource{Items: items})
}

func (inst *innerWebServer) handleTrackInstrument(w http.ResponseWriter, r *http.Request) {
	if !allowMethods(w, r, http.MethodGet, http.MethodHead, http.MethodPut) {
		return
	}

	index, ok := parsePathIndex(w, r, "trackIndex")
	if !ok {
		return
	}
	if r.Method == http.MethodPut {
		inst.selectTrackInstrument(w, r, index)
		return
	}

	inst.cubeMu.RLock()
	defer inst.cubeMu.RUnlock()

	cube, ok := inst.cube()
	if !ok {
		writeAPIError(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE",
			"sequencer is not initialized", nil)
		return
	}
	if index >= len(cube.Tracks) || cube.Tracks[index] == nil {
		writeAPIError(w, http.StatusNotFound, "NOT_FOUND", "track not found",
			map[string]any{"index": index})
		return
	}

	selector := &cube.Tracks[index].InstrumentHolder.Selector
	writeJSON(w, http.StatusOK, makeInstrumentResource(selector))
}

func (inst *innerWebServer) selectTrackInstrument(
	w http.ResponseWriter,
	r *http.Request,
	index int,
) {
	var request selectInstrumentRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeAPIError(w, http.StatusBadRequest, "INVALID_PARAMETER", err.Error(), nil)
		return
	}
	if strings.TrimSpace(request.Name) == "" {
		writeAPIError(w, http.StatusBadRequest, "INVALID_PARAMETER",
			"name is required", map[string]any{"field": "name"})
		return
	}
	if strings.TrimSpace(request.Preset) == "" {
		writeAPIError(w, http.StatusBadRequest, "INVALID_PARAMETER",
			"preset is required", map[string]any{"field": "preset"})
		return
	}

	inst.cubeMu.RLock()
	cube, ok := inst.cube()
	if !ok {
		inst.cubeMu.RUnlock()
		writeAPIError(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE",
			"sequencer is not initialized", nil)
		return
	}
	if index >= len(cube.Tracks) || cube.Tracks[index] == nil {
		inst.cubeMu.RUnlock()
		writeAPIError(w, http.StatusNotFound, "NOT_FOUND", "track not found",
			map[string]any{"index": index})
		return
	}
	trackName := cube.Tracks[index].Name
	inst.cubeMu.RUnlock()

	view := inst.applicationView()
	if view == nil {
		writeAPIError(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE",
			"instrument catalog is not available", nil)
		return
	}
	selector := findInstrument(view.ListInstruments(), request.Name, request.Preset)
	if selector == nil {
		writeAPIError(w, http.StatusUnprocessableEntity, "INSTRUMENT_NOT_FOUND",
			fmt.Sprintf("instrument %q with preset %q was not found",
				request.Name, request.Preset), nil)
		return
	}

	if inst.controller == nil {
		writeAPIError(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE",
			"controller is not available", nil)
		return
	}
	if err := inst.controller.SelectInstrumentForTrack(trackName, selector); err != nil {
		writeAPIError(w, http.StatusServiceUnavailable, "INSTRUMENT_LOAD_FAILED",
			err.Error(), map[string]any{"trackIndex": index})
		return
	}

	writeJSON(w, http.StatusOK, makeInstrumentResource(selector))
}

func (inst *innerWebServer) applicationView() lib.View {
	if inst == nil || inst.context == nil {
		return nil
	}
	return inst.context.View
}

func makeInstrumentResource(selector *lib.InstrumentSelector) instrumentResource {
	if selector == nil {
		return instrumentResource{}
	}
	return instrumentResource{
		Name:   selector.Name,
		Label:  selector.Label,
		Preset: selector.Preset,
	}
}

func findInstrument(
	selectors []*lib.InstrumentSelector,
	name string,
	preset string,
) *lib.InstrumentSelector {
	for _, selector := range selectors {
		if selector == nil {
			continue
		}
		if selector.Name == name && selector.Preset == preset {
			return selector
		}
	}
	return nil
}
