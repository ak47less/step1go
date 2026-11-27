package restful

import (
	"fmt"
	"math"
	"net/http"
	"strings"

	"github.com/ak47less/step1go/lite2/lib"
)

type mixerLevelsResource struct {
	HFDB  float64 `json:"hfDb"`
	LFDB  float64 `json:"lfDb"`
	MaxDB float64 `json:"maxDb"`
}

type mixerChannelResource struct {
	Name    string              `json:"name"`
	Label   string              `json:"label"`
	Index   int                 `json:"index"`
	Enabled bool                `json:"enabled"`
	Solo    bool                `json:"solo"`
	Mute    bool                `json:"mute"`
	GainDB  float64             `json:"gainDb"`
	Levels  mixerLevelsResource `json:"levels"`
}

type mixerResource struct {
	ChannelCount  int                    `json:"channelCount"`
	MasterChannel string                 `json:"masterChannel"`
	Channels      []mixerChannelResource `json:"channels"`
}

type mixerChannelListResource struct {
	Items []mixerChannelResource `json:"items"`
}

type mixerLevelsResponse struct {
	Name   string              `json:"name"`
	Index  int                 `json:"index"`
	Levels mixerLevelsResource `json:"levels"`
}

type mixerOpenRequest struct {
	Name *string `json:"name"`
}

type mixerChannelPatch struct {
	Enabled *bool    `json:"enabled"`
	Solo    *bool    `json:"solo"`
	Mute    *bool    `json:"mute"`
	GainDB  *float64 `json:"gainDb"`
	Index   *int     `json:"index"`
}

func (patch mixerChannelPatch) empty() bool {
	return patch.Enabled == nil &&
		patch.Solo == nil &&
		patch.Mute == nil &&
		patch.GainDB == nil &&
		patch.Index == nil
}

func (inst *innerWebServer) handleMixer(w http.ResponseWriter, r *http.Request) {
	if !allowMethods(w, r, http.MethodGet, http.MethodHead) {
		return
	}

	mixer, ok := inst.requireMixer(w)
	if !ok {
		return
	}

	channels := makeMixerChannelResources(mixer)
	writeJSON(w, http.StatusOK, mixerResource{
		ChannelCount:  mixer.CountChannels(),
		MasterChannel: string(lib.MixerChannelNameMaster),
		Channels:      channels,
	})
}

func (inst *innerWebServer) handleMixerChannels(w http.ResponseWriter, r *http.Request) {
	if !allowMethods(w, r, http.MethodGet, http.MethodHead, http.MethodPost) {
		return
	}

	mixer, ok := inst.requireMixer(w)
	if !ok {
		return
	}

	if r.Method == http.MethodPost {
		inst.openMixerChannel(w, r, mixer)
		return
	}

	writeJSON(w, http.StatusOK, mixerChannelListResource{
		Items: makeMixerChannelResources(mixer),
	})
}

func (inst *innerWebServer) openMixerChannel(
	w http.ResponseWriter,
	r *http.Request,
	mixer lib.Mixer,
) {
	var request mixerOpenRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeAPIError(w, http.StatusBadRequest, "INVALID_JSON", err.Error(), nil)
		return
	}
	if request.Name == nil || strings.TrimSpace(*request.Name) == "" {
		writeAPIError(w, http.StatusBadRequest, "INVALID_PARAMETER",
			"name is required and must not be empty", map[string]any{"field": "name"})
		return
	}

	channel, err := mixer.OpenChannel(lib.MixerChannelName(*request.Name))
	if err != nil {
		writeMixerOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, makeMixerChannelResource(channel))
}

func (inst *innerWebServer) handleMixerChannel(w http.ResponseWriter, r *http.Request) {
	if !allowMethods(w, r,
		http.MethodGet, http.MethodHead, http.MethodPatch, http.MethodDelete,
	) {
		return
	}

	mixer, ok := inst.requireMixer(w)
	if !ok {
		return
	}
	name, ok := readMixerChannelName(w, r)
	if !ok {
		return
	}

	switch r.Method {
	case http.MethodPatch:
		inst.patchMixerChannel(w, r, mixer, name)
	case http.MethodDelete:
		inst.closeMixerChannel(w, mixer, name)
	default:
		channel, err := mixer.GetChannel(name)
		if err != nil {
			writeMixerChannelNotFound(w, name)
			return
		}
		writeJSON(w, http.StatusOK, makeMixerChannelResource(channel))
	}
}

func (inst *innerWebServer) patchMixerChannel(
	w http.ResponseWriter,
	r *http.Request,
	mixer lib.Mixer,
	name lib.MixerChannelName,
) {
	var patch mixerChannelPatch
	if err := decodeJSON(w, r, &patch); err != nil {
		writeAPIError(w, http.StatusBadRequest, "INVALID_JSON", err.Error(), nil)
		return
	}
	if patch.empty() {
		writeAPIError(w, http.StatusBadRequest, "INVALID_PARAMETER",
			"at least one mixer channel field is required", nil)
		return
	}
	if patch.GainDB != nil && (math.IsNaN(*patch.GainDB) || math.IsInf(*patch.GainDB, 0)) {
		writeAPIError(w, http.StatusBadRequest, "INVALID_PARAMETER",
			"gainDb must be a finite number", map[string]any{"field": "gainDb"})
		return
	}
	if patch.Index != nil && *patch.Index < 0 {
		writeAPIError(w, http.StatusBadRequest, "INVALID_PARAMETER",
			"index must be greater than or equal to 0", map[string]any{"field": "index"})
		return
	}

	channel, err := mixer.GetChannel(name)
	if err != nil {
		writeMixerChannelNotFound(w, name)
		return
	}

	if patch.Index != nil {
		channel.SetIndex(*patch.Index)
	}
	if patch.GainDB != nil {
		channel.SetGain(lib.GainDB(*patch.GainDB))
	}
	if patch.Solo != nil {
		channel.SetSolo(*patch.Solo)
	}
	if patch.Mute != nil {
		channel.SetMute(*patch.Mute)
	}
	if patch.Enabled != nil {
		channel.Enable(*patch.Enabled)
	}

	writeJSON(w, http.StatusOK, makeMixerChannelResource(channel))
}

func (inst *innerWebServer) closeMixerChannel(
	w http.ResponseWriter,
	mixer lib.Mixer,
	name lib.MixerChannelName,
) {
	if name == lib.MixerChannelNameMaster {
		writeAPIError(w, http.StatusConflict, "INVALID_STATE",
			"master mixer channel cannot be closed", map[string]any{"name": name})
		return
	}

	channel, err := mixer.GetChannel(name)
	if err != nil {
		writeJSON(w, http.StatusNoContent, nil)
		return
	}
	if err := mixer.CloseChannel(channel); err != nil {
		writeMixerOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusNoContent, nil)
}

func (inst *innerWebServer) handleMixerChannelLevels(w http.ResponseWriter, r *http.Request) {
	if !allowMethods(w, r, http.MethodGet, http.MethodHead) {
		return
	}

	mixer, ok := inst.requireMixer(w)
	if !ok {
		return
	}
	name, ok := readMixerChannelName(w, r)
	if !ok {
		return
	}

	channel, err := mixer.GetChannel(name)
	if err != nil {
		writeMixerChannelNotFound(w, name)
		return
	}
	writeJSON(w, http.StatusOK, makeMixerLevelsResponse(channel))
}

func (inst *innerWebServer) handleMixerResetLevelMax(w http.ResponseWriter, r *http.Request) {
	if !allowMethods(w, r, http.MethodPost) {
		return
	}

	mixer, ok := inst.requireMixer(w)
	if !ok {
		return
	}
	name, ok := readMixerChannelName(w, r)
	if !ok {
		return
	}

	channel, err := mixer.GetChannel(name)
	if err != nil {
		writeMixerChannelNotFound(w, name)
		return
	}
	channel.ResetLevelMax()
	writeJSON(w, http.StatusOK, makeMixerLevelsResponse(channel))
}

func (inst *innerWebServer) requireMixer(w http.ResponseWriter) (lib.Mixer, bool) {
	if inst.context == nil || inst.context.Mixer == nil {
		writeAPIError(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE",
			"mixer is not available", nil)
		return nil, false
	}
	return inst.context.Mixer, true
}

func readMixerChannelName(
	w http.ResponseWriter,
	r *http.Request,
) (lib.MixerChannelName, bool) {
	name := lib.MixerChannelName(r.PathValue("channelName"))
	if strings.TrimSpace(string(name)) == "" {
		writeAPIError(w, http.StatusBadRequest, "INVALID_PATH_PARAMETER",
			"channelName is required and must not be empty", nil)
		return "", false
	}
	return name, true
}

func makeMixerChannelResources(mixer lib.Mixer) []mixerChannelResource {
	names := mixer.ListChannelNames()
	items := make([]mixerChannelResource, 0, len(names))
	for _, name := range names {
		channel, err := mixer.GetChannel(name)
		if err != nil {
			continue
		}
		items = append(items, makeMixerChannelResource(channel))
	}
	return items
}

func makeMixerChannelResource(channel lib.MixerChannel) mixerChannelResource {
	if channel == nil {
		return mixerChannelResource{}
	}

	var info lib.MixerChannelInfo
	channel.GetInfo(&info)
	return mixerChannelResource{
		Name:    string(info.Name),
		Label:   info.Label,
		Index:   info.Index,
		Enabled: info.Enabled,
		Solo:    info.Solo,
		Mute:    info.Mute,
		GainDB:  float64(info.Gain),
		Levels:  makeMixerLevelsResource(channel),
	}
}

func makeMixerLevelsResponse(channel lib.MixerChannel) mixerLevelsResponse {
	if channel == nil {
		return mixerLevelsResponse{}
	}

	var info lib.MixerChannelInfo
	channel.GetInfo(&info)
	return mixerLevelsResponse{
		Name:   string(info.Name),
		Index:  info.Index,
		Levels: makeMixerLevelsResource(channel),
	}
}

func makeMixerLevelsResource(channel lib.MixerChannel) mixerLevelsResource {
	if channel == nil {
		return mixerLevelsResource{}
	}
	return mixerLevelsResource{
		HFDB:  float64(channel.GetLevelHF()),
		LFDB:  float64(channel.GetLevelLF()),
		MaxDB: float64(channel.GetLevelMax()),
	}
}

func writeMixerChannelNotFound(w http.ResponseWriter, name lib.MixerChannelName) {
	writeAPIError(w, http.StatusNotFound, "NOT_FOUND",
		"mixer channel not found", map[string]any{"name": name})
}

func writeMixerOperationError(w http.ResponseWriter, err error) {
	writeAPIError(w, http.StatusInternalServerError, "MIXER_OPERATION_FAILED",
		fmt.Sprintf("mixer operation failed: %s", err), nil)
}
