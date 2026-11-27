package restful

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/ak47less/step1go/lite2/lib"
)

func attachTestMixer(t *testing.T, web *innerWebServer) lib.Mixer {
	t.Helper()
	if web.context.Mixer != nil {
		return web.context.Mixer
	}
	mixer := lib.NewMixer()
	mixer.Update(web.context)
	web.context.Mixer = mixer
	return mixer
}

func TestMixerResourcesAndControl(t *testing.T) {
	web, _ := newTestWebServer(t)
	mixer := attachTestMixer(t, web)
	handler := web.handler()

	response := performRequest(handler, http.MethodGet, "/api/v1/mixer", "")
	if response.Code != http.StatusOK {
		t.Fatalf("get mixer = %d, body = %s", response.Code, response.Body.String())
	}
	var snapshot mixerResource
	if err := json.Unmarshal(response.Body.Bytes(), &snapshot); err != nil {
		t.Fatal(err)
	}
	if snapshot.ChannelCount != 3 || snapshot.MasterChannel != "master" ||
		len(snapshot.Channels) != 3 || snapshot.Channels[0].Name != "master" ||
		snapshot.Channels[1].Name != "track_0" ||
		snapshot.Channels[2].Name != "track_1" {
		t.Fatalf("unexpected mixer snapshot: %+v", snapshot)
	}
	if snapshot.Channels[0].Levels.HFDB != -100 ||
		snapshot.Channels[0].Levels.LFDB != -100 ||
		snapshot.Channels[0].Levels.MaxDB != -100 {
		t.Fatalf("unexpected initial levels: %+v", snapshot.Channels[0].Levels)
	}

	response = performRequest(handler, http.MethodPost, "/api/v1/mixer/channels",
		`{"name":"track 0"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("open mixer channel = %d, body = %s", response.Code, response.Body.String())
	}
	var channel mixerChannelResource
	if err := json.Unmarshal(response.Body.Bytes(), &channel); err != nil {
		t.Fatal(err)
	}
	if channel.Name != "track 0" || channel.Index != 3 || !channel.Enabled {
		t.Fatalf("unexpected opened channel: %+v", channel)
	}

	response = performRequest(handler, http.MethodPost, "/api/v1/mixer/channels",
		`{"name":"track 0"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("open duplicate = %d", response.Code)
	}
	if got := mixer.CountChannels(); got != 4 {
		t.Fatalf("channel count after duplicate open = %d, want 4", got)
	}

	response = performRequest(handler, http.MethodPatch, "/api/v1/mixer/channels/track%200",
		`{"enabled":false,"solo":true,"mute":true,"gainDb":-6,"index":7}`)
	if response.Code != http.StatusOK {
		t.Fatalf("patch mixer channel = %d, body = %s", response.Code, response.Body.String())
	}
	if err := json.Unmarshal(response.Body.Bytes(), &channel); err != nil {
		t.Fatal(err)
	}
	if channel.Enabled || !channel.Solo || !channel.Mute ||
		channel.GainDB != -6 || channel.Index != 7 {
		t.Fatalf("unexpected patched channel: %+v", channel)
	}

	response = performRequest(handler, http.MethodGet,
		"/api/v1/mixer/channels/track%200/levels", "")
	if response.Code != http.StatusOK {
		t.Fatalf("get levels = %d, body = %s", response.Code, response.Body.String())
	}
	var levels mixerLevelsResponse
	if err := json.Unmarshal(response.Body.Bytes(), &levels); err != nil {
		t.Fatal(err)
	}
	if levels.Name != "track 0" || levels.Index != 7 ||
		levels.Levels.HFDB != -100 || levels.Levels.LFDB != -100 ||
		levels.Levels.MaxDB != -100 {
		t.Fatalf("unexpected levels response: %+v", levels)
	}

	response = performRequest(handler, http.MethodPost,
		"/api/v1/mixer/channels/track%200/levels/reset-max", "{}")
	if response.Code != http.StatusOK {
		t.Fatalf("reset max = %d, body = %s", response.Code, response.Body.String())
	}

	response = performRequest(handler, http.MethodGet, "/api/v1/mixer/channels", "")
	if response.Code != http.StatusOK {
		t.Fatalf("list mixer channels = %d", response.Code)
	}
	var list mixerChannelListResource
	if err := json.Unmarshal(response.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Items) != 4 || list.Items[0].Name != "master" ||
		list.Items[3].Name != "track 0" {
		t.Fatalf("unexpected mixer channel list: %+v", list.Items)
	}

	response = performRequest(handler, http.MethodDelete,
		"/api/v1/mixer/channels/track%200", "")
	if response.Code != http.StatusNoContent {
		t.Fatalf("delete mixer channel = %d, body = %s", response.Code, response.Body.String())
	}
	response = performRequest(handler, http.MethodGet,
		"/api/v1/mixer/channels/track%200", "")
	if response.Code != http.StatusNotFound {
		t.Fatalf("get deleted channel = %d, want %d", response.Code, http.StatusNotFound)
	}
	response = performRequest(handler, http.MethodDelete,
		"/api/v1/mixer/channels/track%200", "")
	if response.Code != http.StatusNoContent {
		t.Fatalf("delete missing channel = %d, want %d", response.Code, http.StatusNoContent)
	}

	response = performRequest(handler, http.MethodDelete,
		"/api/v1/mixer/channels/master", "")
	if response.Code != http.StatusConflict {
		t.Fatalf("delete master = %d, want %d", response.Code, http.StatusConflict)
	}
	if code := decodeErrorCode(t, response); code != "INVALID_STATE" {
		t.Fatalf("delete master error code = %q", code)
	}
}

func TestMixerValidationAndUnavailable(t *testing.T) {
	web, _ := newTestWebServer(t)
	web.context.Mixer = nil
	handler := web.handler()

	response := performRequest(handler, http.MethodGet, "/api/v1/mixer", "")
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("unavailable mixer = %d, want %d", response.Code, http.StatusServiceUnavailable)
	}

	attachTestMixer(t, web)
	tests := []struct {
		name   string
		method string
		target string
		body   string
		status int
		code   string
	}{
		{
			name:   "missing open name",
			method: http.MethodPost,
			target: "/api/v1/mixer/channels",
			body:   `{}`,
			status: http.StatusBadRequest,
			code:   "INVALID_PARAMETER",
		},
		{
			name:   "unknown open field",
			method: http.MethodPost,
			target: "/api/v1/mixer/channels",
			body:   `{"name":"aux","label":"Aux"}`,
			status: http.StatusBadRequest,
			code:   "INVALID_JSON",
		},
		{
			name:   "empty patch",
			method: http.MethodPatch,
			target: "/api/v1/mixer/channels/master",
			body:   `{}`,
			status: http.StatusBadRequest,
			code:   "INVALID_PARAMETER",
		},
		{
			name:   "invalid gain",
			method: http.MethodPatch,
			target: "/api/v1/mixer/channels/master",
			body:   `{"gainDb":"loud"}`,
			status: http.StatusBadRequest,
			code:   "INVALID_JSON",
		},
		{
			name:   "negative index",
			method: http.MethodPatch,
			target: "/api/v1/mixer/channels/master",
			body:   `{"index":-1}`,
			status: http.StatusBadRequest,
			code:   "INVALID_PARAMETER",
		},
		{
			name:   "missing channel",
			method: http.MethodGet,
			target: "/api/v1/mixer/channels/missing",
			status: http.StatusNotFound,
			code:   "NOT_FOUND",
		},
		{
			name:   "method not allowed",
			method: http.MethodPost,
			target: "/api/v1/mixer",
			body:   `{}`,
			status: http.StatusMethodNotAllowed,
			code:   "METHOD_NOT_ALLOWED",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := performRequest(handler, test.method, test.target, test.body)
			if response.Code != test.status {
				t.Fatalf("status = %d, want %d, body = %s",
					response.Code, test.status, response.Body.String())
			}
			if code := decodeErrorCode(t, response); code != test.code {
				t.Fatalf("error code = %q, want %q", code, test.code)
			}
		})
	}
}
