    (() => {
      "use strict";

      const API_ROOT = "/api/v1";
      const STATUS_KEYS = [
        "engine.started",
        "transport.playing",
        "transport.recording",
        "transport.paused",
        "audio.state"
      ];
      const COMMANDS = [
        ["engine-start", "启动引擎"],
        ["engine-restart", "重启引擎"],
        ["engine-stop", "停止引擎"],
        ["play", "播放"],
        ["record", "录制"],
        ["stop", "停止走带"]
      ];
      const MIDI_NOTE_NAMES = [
        "C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"
      ];
      const MIDI_BLACK_PITCH_CLASSES = new Set([1, 3, 6, 8, 10]);
      const MIDI_PC_KEYS = Object.freeze({
        KeyA: 0,
        KeyW: 1,
        KeyS: 2,
        KeyE: 3,
        KeyD: 4,
        KeyF: 5,
        KeyT: 6,
        KeyG: 7,
        KeyY: 8,
        KeyH: 9,
        KeyU: 10,
        KeyJ: 11,
        KeyK: 12
      });

      const state = {
        health: null,
        status: null,
        engine: null,
        transport: null,
        positions: null,
        cube: null,
        banks: [],
        steps: [],
        tracks: [],
        instruments: [],
        cells: [],
        mixer: null,
        mixerSignature: "",
        selectedBank: 0,
        selectedTrack: 0,
        selectedCell: null,
        selectedInstrument: null,
        instrumentError: "",
        instrumentLoading: false,
        instrumentSaving: false,
        quickEditMode: false,
        quickEditSaving: false,
        quickEditCellName: "",
        cellSaving: false,
        mixerBusy: false,
        busy: false,
        loading: false,
        midiOctave: 3,
        midiChannel: 0,
        midiVelocity: 100
      };

      const activeMidiSources = new Map();
      const activeMidiNoteCounts = new Map();
      let midiRequestChain = Promise.resolve();
      let midiLastErrorAt = 0;
      let mixerPollInFlight = false;
      let mixerLastErrorAt = 0;
      let transportPollInFlight = false;
      let transportLastErrorAt = 0;
      let instrumentLoadSequence = 0;

      const $ = (selector, root = document) => root.querySelector(selector);
      const $$ = (selector, root = document) => Array.from(root.querySelectorAll(selector));

      const els = {
        connection: $("#connection"),
        connectionLabel: $("#connection-label"),
        refreshButton: $("#refresh-button"),
        errorBanner: $("#error-banner"),
        errorMessage: $("#error-message"),
        dismissError: $("#dismiss-error"),
        transportState: $("#transport-state"),
        positionDisplay: $("#position-display"),
        timelineLabel: $("#timeline-label"),
        positionSeconds: $("#position-seconds"),
        positionPlayback: $("#position-playback"),
        positionPreload: $("#position-preload"),
        positionSelection: $("#position-selection"),
        positionRaw: $("#position-raw"),
        positionStopAt: $("#position-stop-at"),
        positionFrameStep: $("#position-frame-step"),
        seekForm: $("#seek-form"),
        seekPosition: $("#seek-position"),
        timelineSelect: $("#timeline-select"),
        pauseButton: $("#pause-button"),
        engineState: $("#engine-state"),
        audioState: $("#audio-state"),
        bankTabs: $("#bank-tabs"),
        quickEditMode: $("#quick-edit-mode"),
        sequenceGrid: $("#sequence-grid"),
        sequenceMeta: $("#sequence-meta"),
        trackNumber: $("#track-number"),
        trackHeading: $("#track-heading"),
        trackSubheading: $("#track-subheading"),
        trackForm: $("#track-form"),
        saveTrack: $("#save-track"),
        trackInstrumentForm: $("#track-instrument-form"),
        trackInstrumentCurrent: $("#track-instrument-current"),
        trackInstrumentMeta: $("#track-instrument-meta"),
        trackInstrumentSelect: $("#track-instrument-select"),
        saveTrackInstrument: $("#save-track-instrument"),
        bankForm: $("#bank-form"),
        bankLabel: $("#bank-label"),
        bankDescription: $("#bank-description"),
        saveBank: $("#save-bank"),
        cellReadout: $("#cell-readout"),
        cellForm: $("#cell-form"),
        noteNumber: $("#note-number"),
        noteVelocity: $("#note-velocity"),
        saveCellNote: $("#save-cell-note"),
        clearCellNote: $("#clear-cell-note"),
        midiKeyboard: $("#midi-keyboard"),
        midiOctave: $("#midi-octave"),
        midiChannel: $("#midi-channel"),
        midiVelocity: $("#midi-velocity"),
        midiVelocityValue: $("#midi-velocity-value"),
        midiActivity: $("#midi-activity"),
        mixerSummary: $("#mixer-summary"),
        mixerOpenForm: $("#mixer-open-form"),
        mixerChannelName: $("#mixer-channel-name"),
        mixerOpenChannel: $("#mixer-open-channel"),
        mixerResetAll: $("#mixer-reset-all"),
        mixerChannels: $("#mixer-channels"),
        actionEditor: $("#action-editor"),
        actionResponse: $("#action-response"),
        executeActions: $("#execute-actions"),
        toastStack: $("#toast-stack"),
        lastUpdated: $("#last-updated")
      };

      function escapeHTML(value) {
        return String(value ?? "")
          .replaceAll("&", "&amp;")
          .replaceAll("<", "&lt;")
          .replaceAll(">", "&gt;")
          .replaceAll('"', "&quot;")
          .replaceAll("'", "&#039;");
      }

      function pad(value, width = 2) {
        return String(value).padStart(width, "0");
      }

      function formatTime(seconds) {
        const total = Math.max(0, Number(seconds) || 0);
        const whole = Math.floor(total * 1000);
        const hours = Math.floor(whole / 3600000);
        const minutes = Math.floor((whole % 3600000) / 60000);
        const secs = Math.floor((whole % 60000) / 1000);
        const millis = whole % 1000;
        if (hours > 0) {
          return `${hours}:${pad(minutes)}:${pad(secs)}.${pad(millis, 3)}`;
        }
        return `${pad(minutes)}:${pad(secs)}.${pad(millis, 3)}`;
      }

      function formatNumber(value, digits = 3) {
        const number = Number(value);
        return Number.isFinite(number) ? number.toFixed(digits) : "0.000";
      }

      const MIDI_PC_SHORTCUTS = Object.freeze(Object.fromEntries(
        Object.entries(MIDI_PC_KEYS).map(([code, semitone]) => [semitone, code.slice(3)])
      ));

      function midiNoteName(note) {
        const pitch = ((note % 12) + 12) % 12;
        return `${MIDI_NOTE_NAMES[pitch]}${Math.floor(note / 12) - 1}`;
      }

      function setMidiActivity(message, mode = "idle") {
        els.midiActivity.textContent = message;
        els.midiActivity.dataset.state = mode;
      }

      function sendMidiEvent(type, note, channel) {
        const velocity = type === "note_on" ? state.midiVelocity : 0;
        const label = `${type === "note_on" ? "Note On" : "Note Off"} · ${midiNoteName(note)}`;
        const payload = {
          events: [{
            type,
            time: -1,
            channel,
            note: {
              number: note,
              velocity
            }
          }]
        };

        setMidiActivity(`${label} · 排队`, "pending");
        midiRequestChain = midiRequestChain
          .then(async () => {
            await api("/midi/events", { method: "POST", body: payload });
            setMidiActivity(`${label} · CH ${channel}`, "active");
          })
          .catch((error) => {
            setMidiActivity(`${label} 失败`, "error");
            const now = Date.now();
            if (now - midiLastErrorAt > 3000) {
              midiLastErrorAt = now;
              showError(`MIDI 发送失败：${describeError(error)}`);
              toast(describeError(error), "error");
            }
          });
      }

      function renderMidiChannels() {
        els.midiChannel.innerHTML = Array.from({ length: 16 }, (_, channel) => (
          `<option value="${channel}">CH ${channel + 1}</option>`
        )).join("");
        els.midiChannel.value = String(state.midiChannel);
      }

      function renderMidiKeyboard() {
        releaseAllMidiNotes();
        const baseNote = (state.midiOctave + 1) * 12;
        const offsets = Array.from({ length: 25 }, (_, offset) => offset);
        const whiteTotal = offsets.filter((offset) => (
          !MIDI_BLACK_PITCH_CLASSES.has((baseNote + offset) % 12)
        )).length;
        const bars = [];
        let whiteSeen = 0;

        for (const offset of offsets) {
          const note = baseNote + offset;
          const pitch = note % 12;
          const black = MIDI_BLACK_PITCH_CLASSES.has(pitch);
          const shortcut = offset <= 12 ? MIDI_PC_SHORTCUTS[offset] || "" : "";
          const shortcutMarkup = shortcut
            ? `<span class="piano-key-shortcut">${escapeHTML(shortcut)}</span>`
            : "";
          const caption = `<span class="piano-key-caption">${escapeHTML(midiNoteName(note))}</span>`;
          const classes = [
            "piano-key",
            black ? "piano-black-key" : "piano-white-key"
          ];

          if (black) {
            const unit = 100 / whiteTotal;
            const width = unit * 0.62;
            const left = whiteSeen * unit - width / 2;
            bars.push(`
              <button class="${classes.join(" ")}" type="button" tabindex="-1"
                data-midi-note="${note}"
                aria-label="${escapeHTML(midiNoteName(note))}，MIDI ${note}"
                style="left:${left.toFixed(3)}%;width:${width.toFixed(3)}%">
                ${shortcutMarkup}${caption}
              </button>
            `);
            continue;
          }

          whiteSeen += 1;
          bars.push(`
            <button class="${classes.join(" ")}" type="button" tabindex="-1"
              data-midi-note="${note}"
              aria-label="${escapeHTML(midiNoteName(note))}，MIDI ${note}">
              ${shortcutMarkup}${caption}
            </button>
          `);
        }
        els.midiKeyboard.innerHTML = bars.join("");
        renderMidiActiveNotes();
      }

      function renderMidiActiveNotes() {
        const activeNotes = new Set(
          Array.from(activeMidiSources.values(), (source) => source.note)
        );
        $$("[data-midi-note]", els.midiKeyboard).forEach((key) => {
          key.classList.toggle("is-active", activeNotes.has(Number(key.dataset.midiNote)));
        });
      }

      function startMidiNote(note, source) {
        if (!Number.isInteger(note) || note < 0 || note > 127 || activeMidiSources.has(source)) {
          return;
        }
        const channel = state.midiChannel;
        const countKey = `${channel}:${note}`;
        const count = activeMidiNoteCounts.get(countKey) || 0;
        activeMidiSources.set(source, { note, channel });
        activeMidiNoteCounts.set(countKey, count + 1);
        if (count === 0) sendMidiEvent("note_on", note, channel);
        renderMidiActiveNotes();
      }

      function stopMidiNote(source) {
        const active = activeMidiSources.get(source);
        if (!active) return;
        activeMidiSources.delete(source);
        const countKey = `${active.channel}:${active.note}`;
        const count = Math.max(0, (activeMidiNoteCounts.get(countKey) || 0) - 1);
        if (count === 0) {
          activeMidiNoteCounts.delete(countKey);
          sendMidiEvent("note_off", active.note, active.channel);
        } else {
          activeMidiNoteCounts.set(countKey, count);
        }
        renderMidiActiveNotes();
      }

      function releaseAllMidiNotes() {
        for (const source of Array.from(activeMidiSources.keys())) {
          stopMidiNote(source);
        }
      }

      function midiPointerSource(pointerId) {
        return `pointer:${pointerId}`;
      }

      function startMidiPointer(event) {
        if (event.pointerType === "mouse" && event.button !== 0) return;
        const key = event.target.closest?.("[data-midi-note]");
        if (!key || !els.midiKeyboard.contains(key)) return;
        event.preventDefault();
        try {
          els.midiKeyboard.setPointerCapture(event.pointerId);
        } catch {
          // Pointer capture is best-effort; the pointerup handler still releases the note.
        }
        stopMidiNote(midiPointerSource(event.pointerId));
        startMidiNote(Number(key.dataset.midiNote), midiPointerSource(event.pointerId));
      }

      function moveMidiPointer(event) {
        const source = midiPointerSource(event.pointerId);
        const current = activeMidiSources.get(source);
        if (!current) return;

        const hit = document.elementFromPoint(event.clientX, event.clientY);
        const key = hit?.closest?.("[data-midi-note]");
        if (!key || !els.midiKeyboard.contains(key)) {
          stopMidiNote(source);
          return;
        }
        const note = Number(key.dataset.midiNote);
        if (note === current.note) return;
        stopMidiNote(source);
        startMidiNote(note, source);
      }

      function stopMidiPointer(event) {
        stopMidiNote(midiPointerSource(event.pointerId));
      }

      function setConnection(mode, label) {
        els.connection.dataset.state = mode;
        els.connectionLabel.textContent = label;
      }

      function showError(message) {
        els.errorMessage.textContent = message;
        els.errorBanner.hidden = false;
      }

      function clearError() {
        els.errorBanner.hidden = true;
      }

      function toast(message, type = "success") {
        const node = document.createElement("div");
        node.className = `toast${type === "error" ? " is-error" : ""}`;
        node.textContent = message;
        els.toastStack.append(node);
        window.setTimeout(() => node.remove(), 3600);
      }

      function describeError(error) {
        if (!error) return "未知错误";
        if (error.code && error.status) {
          return `${error.code} · HTTP ${error.status} · ${error.message}`;
        }
        return error.message || String(error);
      }

      async function api(path, options = {}) {
        const request = {
          ...options,
          headers: {
            Accept: "application/json",
            ...(options.headers || {})
          }
        };
        if (request.body && typeof request.body !== "string") {
          request.body = JSON.stringify(request.body);
          request.headers["Content-Type"] = "application/json";
        }

        let response;
        try {
          response = await fetch(API_ROOT + path, request);
        } catch (cause) {
          setConnection("offline", "连接失败");
          const error = new Error("无法连接后端服务");
          error.cause = cause;
          throw error;
        }

        setConnection("online", "已连接");
        const text = await response.text();
        let data = null;
        if (text) {
          try {
            data = JSON.parse(text);
          } catch {
            data = { raw: text };
          }
        }

        if (!response.ok) {
          const payload = data?.error || {};
          const error = new Error(payload.message || `请求失败（HTTP ${response.status}）`);
          error.status = response.status;
          error.code = payload.code || "HTTP_ERROR";
          error.details = payload.details;
          error.payload = data;
          throw error;
        }
        return data;
      }

      function settle(name, result, failures) {
        if (result.status === "fulfilled") {
          state[name] = result.value;
          return;
        }
        failures.push(`${name}: ${describeError(result.reason)}`);
      }

      async function loadDashboard(options = {}) {
        if (state.loading) return;
        state.loading = true;
        document.body.classList.add("is-loading");
        els.refreshButton.disabled = true;

        const requests = [
          ["health", api("/health")],
          ["status", api("/status")],
          ["engine", api("/engine")],
          ["transport", api("/transport")],
          ["positions", api("/transport/positions")],
          ["cube", api("/cube")],
          ["banksResponse", api("/banks")],
          ["stepsResponse", api("/steps")],
          ["tracksResponse", api("/tracks")],
          ["instrumentsResponse", api("/instruments")],
          ["mixer", api("/mixer")]
        ];
        const settled = await Promise.allSettled(requests.map(([, promise]) => promise));
        const failures = [];

        settled.forEach((result, index) => {
          const name = requests[index][0];
          if (name === "banksResponse") {
            if (result.status === "fulfilled") {
              state.banks = Array.isArray(result.value?.items) ? result.value.items : [];
            } else {
              failures.push(`banks: ${describeError(result.reason)}`);
            }
            return;
          }
          if (name === "stepsResponse") {
            if (result.status === "fulfilled") {
              state.steps = Array.isArray(result.value?.items) ? result.value.items : [];
            } else {
              failures.push(`steps: ${describeError(result.reason)}`);
            }
            return;
          }
          if (name === "tracksResponse") {
            if (result.status === "fulfilled") {
              state.tracks = Array.isArray(result.value?.items) ? result.value.items : [];
            } else {
              failures.push(`tracks: ${describeError(result.reason)}`);
            }
            return;
          }
          if (name === "instrumentsResponse") {
            if (result.status === "fulfilled") {
              state.instruments = Array.isArray(result.value?.items) ? result.value.items : [];
            } else {
              failures.push(`instruments: ${describeError(result.reason)}`);
            }
            return;
          }
          settle(name, result, failures);
        });

        if (state.banks.length > 0) {
          const exists = state.banks.some((bank) => bank.index === state.selectedBank);
          if (!exists) state.selectedBank = state.banks[0].index;
        }
        if (state.tracks.length > 0) {
          const exists = state.tracks.some((track) => track.index === state.selectedTrack);
          if (!exists) state.selectedTrack = state.tracks[0].index;
        }

        const auxiliary = [loadCells(failures)];
        if (state.tracks.length > 0) {
          auxiliary.push(loadTrackInstrument(state.selectedTrack));
        }
        const auxiliaryResults = await Promise.all(auxiliary);
        const instrumentError = auxiliaryResults[1];
        if (instrumentError) {
          failures.push(`instrument: ${instrumentError}`);
        }
        renderAll();

        if (failures.length > 0) {
          showError(`部分数据读取失败：${failures.slice(0, 3).join("；")}${failures.length > 3 ? `；另有 ${failures.length - 3} 项` : ""}`);
        } else if (!options.quiet) {
          clearError();
        }

        state.loading = false;
        document.body.classList.remove("is-loading");
        els.refreshButton.disabled = false;
        els.lastUpdated.textContent = `同步于 ${new Date().toLocaleTimeString("zh-CN", { hour12: false })}`;
      }

      async function loadCells(failures = []) {
        if (!state.banks.length) {
          state.cells = [];
          return;
        }
        try {
          const data = await api(`/cells?bankIndex=${encodeURIComponent(state.selectedBank)}`);
          state.cells = Array.isArray(data?.items) ? data.items : [];
          if (state.selectedCell) {
            const selectedName = state.selectedCell.name;
            state.selectedCell = state.cells.find((cell) => cell.name === selectedName) || null;
          }
        } catch (error) {
          state.cells = [];
          failures.push(`cells: ${describeError(error)}`);
        }
      }

      async function loadTrackInstrument(index) {
        const sequence = ++instrumentLoadSequence;
        state.instrumentLoading = true;
        state.instrumentError = "";
        state.selectedInstrument = null;
        if (state.selectedTrack === index) {
          renderTrackInstrumentEditor();
        }

        try {
          const instrument = await api(
            `/tracks/${encodeURIComponent(index)}/instrument`
          );
          if (sequence !== instrumentLoadSequence || state.selectedTrack !== index) {
            return "";
          }
          state.selectedInstrument = instrument;
          return "";
        } catch (error) {
          if (sequence !== instrumentLoadSequence || state.selectedTrack !== index) {
            return "";
          }
          state.instrumentError = describeError(error);
          return state.instrumentError;
        } finally {
          if (sequence === instrumentLoadSequence) {
            state.instrumentLoading = false;
            if (state.selectedTrack === index) {
              renderTrackInstrumentEditor();
            }
          }
        }
      }

      function renderAll() {
        renderEngine();
        renderTransport();
        renderPositions();
        renderStatus();
        renderMixer();
        renderTimelines();
        renderBanks();
        renderSequence();
        renderTrackEditor();
        renderTrackInstrumentEditor();
        renderBankEditor();
        renderCellReadout();
      }

      function renderEngine() {
        const engine = state.engine;
        const engineName = engine?.state ? String(engine.state).toUpperCase() : "UNKNOWN";
        els.engineState.textContent = engineName;
        els.audioState.textContent = engine?.audio?.state
          ? `Audio · ${engine.audio.state}`
          : "音频状态未知";
      }

      function renderTransport() {
        const transport = state.transport;
        const transportState = transport?.state || "unknown";
        const labels = {
          stopped: "已停止",
          playing: "播放中",
          recording: "录制中",
          paused: "已暂停",
          unknown: "未知状态"
        };
        els.transportState.textContent = labels[transportState] || transportState;
        els.transportState.classList.toggle("is-active", ["playing", "recording", "paused"].includes(transportState));
        els.transportState.classList.toggle("is-recording", transportState === "recording");

        const position = Number(transport?.position) || 0;
        els.positionDisplay.textContent = formatTime(position);
        els.positionSeconds.textContent = `${formatNumber(position)} s`;
        const timeline = transport?.timeline || "@document";
        els.timelineLabel.textContent = timeline;
        if (document.activeElement !== els.seekPosition) {
          els.seekPosition.value = String(position);
        }
        if (document.activeElement !== els.timelineSelect) {
          els.timelineSelect.value = timeline;
        }

        const paused = Boolean(transport?.paused) || transportState === "paused";
        els.pauseButton.querySelector("span").textContent = paused ? "继续" : "暂停";
        els.pauseButton.dataset.mode = paused ? "resume" : "pause";
      }

      function renderPositions() {
        const positions = state.positions;
        if (!positions) {
          [
            els.positionPlayback,
            els.positionPreload,
            els.positionSelection,
            els.positionRaw,
            els.positionStopAt,
            els.positionFrameStep
          ].forEach((node) => {
            node.textContent = "—";
          });
          renderCurrentStep();
          return;
        }

        const raw = positions.raw;
        const stopAt = positions.stopAt;
        const frame = Number(positions.frame);
        const stepIndex = Number(positions.stepIndex);
        const stepPosition = Number(positions.stepPosition);

        els.positionPlayback.textContent = `${formatNumber(positions.playback)} s`;
        els.positionPreload.textContent = `${formatNumber(positions.preload)} s`;
        els.positionSelection.textContent =
          `${formatNumber(positions.selectionBegin)} → ${formatNumber(positions.selectionEnd)} s`;
        els.positionRaw.textContent = raw
          ? `${formatNumber(raw.position)} s · ${raw.timeline || "—"}`
          : "—";
        els.positionStopAt.textContent = stopAt
          ? `${formatNumber(stopAt.position)} s · ${stopAt.timeline || "—"}`
          : "未设置";
        els.positionFrameStep.textContent = Number.isFinite(frame) &&
          Number.isFinite(stepIndex) && Number.isFinite(stepPosition)
          ? `F ${frame} · STEP ${stepPosition} / #${stepIndex}`
          : "—";
        renderCurrentStep();
      }

      function renderStatus() {
        const status = state.status?.status || {};
        STATUS_KEYS.forEach((key) => {
          const card = $(`[data-status-card="${key}"]`);
          const valueNode = $("[data-status-value]", card);
          if (!card || !valueNode) return;
          const value = status[key];
          card.classList.remove("is-on", "is-recording");
          if (value === undefined || value === null) {
            valueNode.textContent = "—";
            return;
          }
          if (typeof value === "number" || value === "0" || value === "1") {
            const active = Number(value) === 1;
            valueNode.textContent = active ? "ON" : "OFF";
            card.classList.toggle("is-on", active && key !== "transport.recording");
            card.classList.toggle("is-recording", active && key === "transport.recording");
            return;
          }
          valueNode.textContent = String(value).toUpperCase();
          card.classList.toggle("is-on", key === "audio.state" && value === "running");
        });
      }

      function mixerChannels() {
        return Array.isArray(state.mixer?.channels) ? state.mixer.channels : [];
      }

      function formatMixerDB(value) {
        const number = Number(value);
        return Number.isFinite(number) ? `${number.toFixed(1)} dB` : "−∞ dB";
      }

      function mixerLevelPercent(value) {
        const number = Number(value);
        if (!Number.isFinite(number)) return 0;
        return Math.max(0, Math.min(100, ((number + 60) / 66) * 100));
      }

      function makeMixerLevelPercent(value) {
        return `${mixerLevelPercent(value).toFixed(2)}%`;
      }

      const MIXER_LEVEL_SCALE = Object.freeze([6, 0, -6, -12, -24, -36, -48, -60]);

      function renderMixerLevelScale() {
        return MIXER_LEVEL_SCALE.map((level) => `
          <span data-level-db="${level}" style="bottom:${makeMixerLevelPercent(level)}">
            ${level > 0 ? `+${level}` : level}
          </span>
        `).join("");
      }

      function mixerChannelSignature(mixer) {
        const channels = Array.isArray(mixer?.channels) ? mixer.channels : [];
        return [
          mixer?.masterChannel || "master",
          ...channels.map((channel) => `${channel.name}:${channel.index}`)
        ].join("|");
      }

      function renderMixerChannel(channel, masterChannel) {
        const isMaster = channel.name === masterChannel;
        const name = escapeHTML(channel.name);
        const label = escapeHTML(channel.label || channel.name);
        const indexLabel = isMaster ? "M" : pad(Number(channel.index) || 0);
        const gain = Number.isFinite(Number(channel.gainDb)) ? Number(channel.gainDb) : 0;
        const closeButton = isMaster ? "" : `
          <button class="mixer-action mixer-action-danger" type="button"
            data-mixer-action="close" title="关闭通道">
            关闭
          </button>
        `;
        return `
          <article class="mixer-strip${isMaster ? " is-master" : ""}"
            data-mixer-channel="${name}">
            <div class="mixer-strip-head">
              <span class="mixer-index">${indexLabel}</span>
              <div class="mixer-channel-copy">
                <strong>${label}</strong>
                <small>${name}</small>
              </div>
              <span class="mixer-state" data-mixer-state>—</span>
            </div>

            <div class="mixer-control-deck">
              <div class="mixer-meter-list" aria-label="${label} 电平">
                <div class="mixer-meter-row">
                  <span>LEVEL</span>
                  <div class="mixer-meter-frame">
                    <div class="mixer-meter-track">
                      <b data-mixer-level="hf"></b>
                      <i class="mixer-level-marker mixer-lf-marker"
                        data-mixer-marker="lf"></i>
                      <i class="mixer-level-marker mixer-max-marker"
                        data-mixer-marker="max"></i>
                    </div>
                    <div class="mixer-meter-scale" aria-hidden="true">
                      ${renderMixerLevelScale()}
                    </div>
                  </div>
                  <div class="mixer-meter-footer">
                    <output data-mixer-level-value="hf">—</output>
                    <div class="mixer-meter-key" aria-label="HF 柱状，LF 与 Max 横线">
                      <span class="mixer-key-hf">HF</span>
                      <span class="mixer-key-lf">LF</span>
                      <span class="mixer-key-max">MAX</span>
                    </div>
                  </div>
                </div>
              </div>

              <label class="mixer-gain-control">
                <output data-mixer-gain-value>${formatMixerDB(gain)}</output>
                <input type="range" min="-60" max="24" step="0.5" value="${gain}"
                  data-mixer-control="gain" aria-label="${label} 增益">
                <span>Gain</span>
              </label>
            </div>

            <div class="mixer-toggle-row">
              <label class="mixer-toggle">
                <input type="checkbox" data-mixer-control="enabled"
                  ${channel.enabled ? "checked" : ""}> 启用
              </label>
              <label class="mixer-toggle">
                <input type="checkbox" data-mixer-control="solo"
                  ${channel.solo ? "checked" : ""}> Solo
              </label>
              <label class="mixer-toggle">
                <input type="checkbox" data-mixer-control="mute"
                  ${channel.mute ? "checked" : ""}> Mute
              </label>
            </div>

            <div class="mixer-strip-actions">
              <button class="mixer-action" type="button" data-mixer-action="reset-max">
                重置峰值
              </button>
              ${closeButton}
            </div>
          </article>
        `;
      }

      function updateMixerChannelCard(card, channel) {
        const name = String(channel.name);
        const isMaster = name === (state.mixer?.masterChannel || "master");
        const disabled = !channel.enabled;
        card.classList.toggle("is-master", isMaster);
        card.classList.toggle("is-disabled", disabled);
        card.classList.toggle("is-muted", Boolean(channel.mute));
        card.classList.toggle("is-solo", Boolean(channel.solo));

        const stateLabel = $("[data-mixer-state]", card);
        if (stateLabel) {
          stateLabel.textContent = disabled
            ? "OFF"
            : channel.mute
              ? "MUTE"
              : channel.solo
                ? "SOLO"
                : "ON";
          stateLabel.dataset.state = disabled
            ? "off"
            : channel.mute
              ? "mute"
              : channel.solo
                ? "solo"
                : "on";
        }

        const levels = channel.levels || {};
        const hf = Number(levels.hfDb);
        const lf = Number(levels.lfDb);
        const max = Number(levels.maxDb);
        const hfFill = $('[data-mixer-level="hf"]', card);
        const lfMarker = $('[data-mixer-marker="lf"]', card);
        const maxMarker = $('[data-mixer-marker="max"]', card);
        if (hfFill) hfFill.style.height = makeMixerLevelPercent(hf);
        if (lfMarker) {
          lfMarker.style.bottom = makeMixerLevelPercent(lf);
          lfMarker.title = `LF ${formatMixerDB(lf)}`;
        }
        if (maxMarker) {
          maxMarker.style.bottom = makeMixerLevelPercent(max);
          maxMarker.title = `Max ${formatMixerDB(max)}`;
        }
        const hfValue = $('[data-mixer-level-value="hf"]', card);
        if (hfValue) hfValue.textContent = formatMixerDB(hf);

        if (!state.mixerBusy) {
          const gain = $('[data-mixer-control="gain"]', card);
          if (gain && document.activeElement !== gain) {
            gain.value = String(Number(channel.gainDb) || 0);
          }
          const gainValue = $("[data-mixer-gain-value]", card);
          if (gainValue) gainValue.textContent = formatMixerDB(channel.gainDb);
          ["enabled", "solo", "mute"].forEach((field) => {
            const checkbox = $(`[data-mixer-control="${field}"]`, card);
            if (checkbox && document.activeElement !== checkbox) {
              checkbox.checked = Boolean(channel[field]);
            }
          });
        }
      }

      function renderMixer() {
        const mixer = state.mixer;
        const channels = mixerChannels();
        const count = Number(mixer?.channelCount) || channels.length;
        els.mixerSummary.textContent = channels.length
          ? `${count} CH · ${channels.length - 1} TRACK`
          : "Mixer 不可用";
        els.mixerSummary.classList.toggle("is-active", channels.length > 0);
        els.mixerOpenChannel.disabled = state.mixerBusy;
        els.mixerResetAll.disabled = state.mixerBusy || channels.length === 0;

        if (!channels.length) {
          state.mixerSignature = "";
          els.mixerChannels.innerHTML = '<div class="mixer-empty">暂无调音台通道。</div>';
          return;
        }

        const signature = mixerChannelSignature(mixer);
        if (signature !== state.mixerSignature) {
          const masterChannel = mixer?.masterChannel || "master";
          els.mixerChannels.innerHTML = channels
            .map((channel) => renderMixerChannel(channel, masterChannel))
            .join("");
          state.mixerSignature = signature;
        }

        $$("input, button", els.mixerChannels).forEach((control) => {
          control.disabled = state.mixerBusy;
        });
        const cards = $$("[data-mixer-channel]", els.mixerChannels);
        channels.forEach((channel) => {
          const card = cards.find((item) => (
            item.dataset.mixerChannel === String(channel.name)
          ));
          if (card) updateMixerChannelCard(card, channel);
        });
      }

      function renderTimelines() {
        const timelines = state.cube?.timelines || {
          document: "@document",
          transport: "@transport",
          step: "@step",
          frame: "@frame"
        };
        const currentValue = els.timelineSelect.value;
        els.timelineSelect.innerHTML = Object.entries(timelines)
          .map(([label, value]) => `<option value="${escapeHTML(value)}">${escapeHTML(value || label)}</option>`)
          .join("");
        if (timelines.document) els.timelineSelect.value = timelines.document;
        const preferred = state.transport?.timeline || currentValue;
        if (preferred && $$("option", els.timelineSelect).some((option) => option.value === preferred)) {
          els.timelineSelect.value = preferred;
        }
      }

      function renderBanks() {
        els.bankTabs.innerHTML = state.banks.map((bank) => `
          <button class="bank-tab${bank.index === state.selectedBank ? " is-active" : ""}"
            type="button" data-bank-index="${bank.index}">
            ${escapeHTML(bank.label || `Bank ${bank.index}`)}
          </button>
        `).join("");

        const bank = selectedBank();
        if (bank) {
          els.bankLabel.value = bank.label || "";
          els.bankDescription.value = bank.description || "";
          els.saveBank.disabled = false;
        } else {
          els.bankLabel.value = "";
          els.bankDescription.value = "";
          els.saveBank.disabled = true;
        }
      }

      function selectedBank() {
        return state.banks.find((bank) => bank.index === state.selectedBank) || null;
      }

      function selectedTrack() {
        return state.tracks.find((track) => track.index === state.selectedTrack) || null;
      }

      function renderSequence() {
        const stepCount = state.steps.length || state.cube?.steps?.length || 0;
        const currentStep = currentStepIndex();
        els.sequenceGrid.style.setProperty("--step-count", Math.max(stepCount, 1));
        els.sequenceGrid.classList.toggle("is-quick-edit", state.quickEditMode);
        els.sequenceGrid.setAttribute("aria-busy", String(state.quickEditSaving));
        const bank = selectedBank();
        const sequenceSummary = bank
          ? `${bank.label || `Bank ${bank.index}`} · ${state.tracks.length} Tracks · ${stepCount} Steps`
          : "等待 Cube 数据";
        els.sequenceMeta.textContent = `${sequenceSummary}${
          state.quickEditMode ? " · 快速编辑：单击切换 Note" : ""
        }`;

        if (!state.tracks.length || !stepCount) {
          els.sequenceGrid.innerHTML = '<div class="sequence-empty">暂无可用轨道或 Step。</div>';
          return;
        }

        const cellMap = new Map(state.cells.map((cell) => [cell.name, cell]));
        const blocks = ['<div class="sequence-corner">Tracks / Steps</div>'];
        for (const step of state.steps) {
          const current = step.index === currentStep;
          blocks.push(`
            <div class="step-head${current ? " is-current-step" : ""}"
              data-step-index="${step.index}"${current ? ' aria-current="step"' : ""}>
              S${pad(step.index + 1)}
            </div>
          `);
        }

        state.tracks.forEach((track) => {
          const hue = 72 + (track.index * 47) % 180;
          blocks.push(`
            <button class="track-label${track.index === state.selectedTrack ? " is-active" : ""}"
              type="button" data-track-index="${track.index}"
              style="--track-hue:${hue}">
              <span class="track-index">${pad(track.index + 1)}</span>
              <span class="track-copy">
                <strong>${escapeHTML(track.label || track.name || `Track ${track.index}`)}</strong>
                <small>CH ${track.channel} · ${Number(track.gainDb).toFixed(1)} dB</small>
              </span>
            </button>
          `);
          for (const step of state.steps) {
            const name = `b${state.selectedBank}_s${step.index}_t${track.index}`;
            const cell = cellMap.get(name);
            const selected = state.selectedCell?.name === name;
            const note = cell?.note || null;
            const classes = ["seq-cell"];
            if (note) classes.push("has-note");
            if (selected) classes.push("is-selected");
            if (step.index === currentStep) classes.push("is-current-step");
            if (state.quickEditCellName === name) classes.push("is-quick-pending");
            const noteLabel = note ? String(note.number) : cell ? "·" : "–";
            const stateLabel = note
              ? `Note ${note.number} · Velocity ${note.velocity}`
              : "无 Note";
            const actionLabel = state.quickEditMode
              ? (note ? "单击清除 Note" : "单击写入 Note")
              : "单击选择 Cell";
            const title = `${name} · ${stateLabel} · ${actionLabel}`;
            blocks.push(`
              <button class="${classes.join(" ")}" type="button"
                data-cell-name="${escapeHTML(name)}"
                data-step-index="${step.index}"
                aria-label="Cell ${escapeHTML(name)}"
                title="${escapeHTML(title)}">
                <span>${escapeHTML(noteLabel)}</span>
              </button>
            `);
          }
        });
        els.sequenceGrid.innerHTML = blocks.join("");
      }

      function currentStepIndex() {
        if (!state.positions) return null;
        const index = Number(state.positions.stepIndex);
        if (!Number.isInteger(index)) return null;
        return state.steps.some((step) => step.index === index) ? index : null;
      }

      function renderCurrentStep() {
        const currentStep = currentStepIndex();
        $$(".step-head[data-step-index]", els.sequenceGrid).forEach((head) => {
          const current = Number(head.dataset.stepIndex) === currentStep;
          head.classList.toggle("is-current-step", current);
          if (current) {
            head.setAttribute("aria-current", "step");
          } else {
            head.removeAttribute("aria-current");
          }
        });
        $$(".seq-cell[data-step-index]", els.sequenceGrid).forEach((cell) => {
          cell.classList.toggle(
            "is-current-step",
            Number(cell.dataset.stepIndex) === currentStep
          );
        });
      }

      function renderTrackEditor() {
        const track = selectedTrack();
        const controls = $$("input, textarea, select", els.trackForm);
        if (!track) {
          els.trackNumber.textContent = "—";
          els.trackHeading.textContent = "未选择轨道";
          els.trackSubheading.textContent = "选择左侧轨道开始编辑";
          els.saveTrack.disabled = true;
          controls.forEach((control) => {
            control.disabled = true;
          });
          return;
        }

        controls.forEach((control) => {
          control.disabled = false;
        });
        els.saveTrack.disabled = false;
        els.trackNumber.textContent = pad(track.index + 1);
        els.trackHeading.textContent = track.label || track.name || `Track ${track.index}`;
        els.trackSubheading.textContent = `INDEX ${track.index} · MIDI CH ${track.channel}`;
        $("#track-name").value = track.name || "";
        $("#track-label").value = track.label || "";
        $("#track-description").value = track.description || "";
        $("#track-order").value = Number(track.order) || 0;
        $("#track-channel").value = Number(track.channel);
        $("#track-gain").value = Number(track.gainDb) || 0;
        $('[name="enabled"]', els.trackForm).checked = Boolean(track.enabled);
        $('[name="solo"]', els.trackForm).checked = Boolean(track.solo);
        $('[name="mute"]', els.trackForm).checked = Boolean(track.mute);
      }

      function sameInstrument(left, right) {
        return Boolean(left && right &&
          left.name === right.name &&
          left.preset === right.preset);
      }

      function selectedInstrumentOption() {
        const raw = els.trackInstrumentSelect.value;
        if (raw === "") return null;
        const index = Number(raw);
        return Number.isInteger(index) ? state.instruments[index] || null : null;
      }

      function updateTrackInstrumentActionState() {
        const track = selectedTrack();
        const disabled = !track ||
          state.instrumentLoading ||
          state.instrumentSaving ||
          state.busy ||
          state.instruments.length === 0;
        const selected = selectedInstrumentOption();
        els.trackInstrumentSelect.disabled = disabled;
        els.saveTrackInstrument.disabled = disabled ||
          !selected ||
          sameInstrument(selected, state.selectedInstrument);
      }

      function renderTrackInstrumentEditor() {
        const track = selectedTrack();
        if (!track) {
          els.trackInstrumentCurrent.textContent = "未选择轨道";
          els.trackInstrumentMeta.textContent = "选择左侧轨道后加载可用乐器。";
          els.trackInstrumentSelect.innerHTML = '<option value="">未选择轨道</option>';
          updateTrackInstrumentActionState();
          return;
        }

        const current = state.selectedInstrument;
        if (state.instrumentLoading) {
          els.trackInstrumentCurrent.textContent = "正在读取乐器…";
          els.trackInstrumentMeta.textContent = `Track ${track.index} · ${state.instruments.length} 个可用选项`;
        } else if (current) {
          els.trackInstrumentCurrent.textContent = current.label || current.name || "未知乐器";
          els.trackInstrumentMeta.textContent = state.instrumentError ||
            `NAME ${current.name || "—"} · PRESET ${current.preset || "—"} · ${state.instruments.length} 个可用选项`;
        } else if (state.instrumentError) {
          els.trackInstrumentCurrent.textContent = "乐器状态读取失败";
          els.trackInstrumentMeta.textContent = state.instrumentError;
        } else {
          els.trackInstrumentCurrent.textContent = "尚未选择乐器";
          els.trackInstrumentMeta.textContent = `${state.instruments.length} 个可用选项`;
        }

        if (state.instruments.length === 0) {
          els.trackInstrumentSelect.innerHTML = '<option value="">暂无可用乐器</option>';
        } else {
          els.trackInstrumentSelect.innerHTML = state.instruments.map((instrument, index) => {
            const label = instrument.label || instrument.name || `Instrument ${index}`;
            return `<option value="${index}">${escapeHTML(label)}</option>`;
          }).join("");
          const currentIndex = current
            ? state.instruments.findIndex((instrument) => sameInstrument(instrument, current))
            : -1;
          els.trackInstrumentSelect.value = String(currentIndex >= 0 ? currentIndex : 0);
        }

        updateTrackInstrumentActionState();
      }

      function renderBankEditor() {
        const bank = selectedBank();
        if (!bank) {
          els.bankLabel.value = "";
          els.bankDescription.value = "";
          els.saveBank.disabled = true;
          return;
        }
        els.bankLabel.value = bank.label || "";
        els.bankDescription.value = bank.description || "";
        els.saveBank.disabled = false;
      }

      function renderCellReadout() {
        const cell = state.selectedCell;
        if (!cell) {
          els.cellReadout.innerHTML = "<strong>未选择 Cell</strong><p>点击序列网格中的单元格编辑 MIDI Note。</p>";
          els.noteNumber.value = 60;
          els.noteVelocity.value = 100;
          updateCellEditorState();
          return;
        }
        const note = cell.note || null;
        const noteState = note
          ? `Note <strong>${escapeHTML(note.number)}</strong> · Velocity <strong>${escapeHTML(note.velocity)}</strong>`
          : "尚未设置 Note";
        els.cellReadout.innerHTML = `
          <strong>${escapeHTML(cell.name)}</strong>
          <p>Bank ${cell.bankIndex} · Step ${cell.stepIndex} · Track ${cell.trackIndex}<br>
          ${noteState}</p>
        `;
        els.noteNumber.value = note ? note.number : 60;
        els.noteVelocity.value = note ? note.velocity : 100;
        updateCellEditorState();
      }

      function updateCellEditorState() {
        const cell = state.selectedCell;
        const disabled = !cell || state.cellSaving || state.quickEditSaving || state.busy;
        els.noteNumber.disabled = disabled;
        els.noteVelocity.disabled = disabled;
        els.saveCellNote.disabled = disabled;
        els.clearCellNote.disabled = disabled || !cell?.note;
      }

      function setMixerBusy(busy) {
        state.mixerBusy = busy;
        els.mixerChannelName.disabled = busy;
        els.mixerOpenChannel.disabled = busy;
        els.mixerResetAll.disabled = busy || mixerChannels().length === 0;
        $$("input, button", els.mixerChannels).forEach((control) => {
          control.disabled = busy;
        });
      }

      function upsertMixerChannel(channel) {
        const masterChannel = state.mixer?.masterChannel || "master";
        const channels = mixerChannels().slice();
        const index = channels.findIndex((item) => item.name === channel.name);
        if (index >= 0) {
          channels[index] = channel;
        } else {
          channels.push(channel);
        }
        state.mixer = {
          ...(state.mixer || {}),
          masterChannel,
          channelCount: channels.length,
          channels
        };
      }

      function removeMixerChannel(name) {
        if (!state.mixer) return;
        const channels = mixerChannels().filter((channel) => channel.name !== name);
        state.mixer = {
          ...state.mixer,
          channelCount: channels.length,
          channels
        };
        state.mixerSignature = "";
      }

      async function openMixerChannel(event) {
        event.preventDefault();
        if (state.mixerBusy) return;
        const name = els.mixerChannelName.value.trim();
        if (!name) {
          showError("请输入要打开的 Mixer 通道名称。");
          els.mixerChannelName.focus();
          return;
        }

        setMixerBusy(true);
        try {
          const channel = await api("/mixer/channels", {
            method: "POST",
            body: { name }
          });
          upsertMixerChannel(channel);
          els.mixerChannelName.value = "";
          renderMixer();
          toast(`Mixer 通道 ${name} 已打开`);
          clearError();
        } catch (error) {
          showError(describeError(error));
          toast(describeError(error), "error");
        } finally {
          setMixerBusy(false);
          renderMixer();
        }
      }

      async function patchMixerChannel(name, patch, message) {
        if (state.mixerBusy) return;
        setMixerBusy(true);
        try {
          const channel = await api(`/mixer/channels/${encodeURIComponent(name)}`, {
            method: "PATCH",
            body: patch
          });
          upsertMixerChannel(channel);
          renderMixer();
          toast(message);
          clearError();
        } catch (error) {
          showError(describeError(error));
          toast(describeError(error), "error");
          await refreshMixerLevels();
        } finally {
          setMixerBusy(false);
          renderMixer();
        }
      }

      function updateMixerChannelLevels(name, levels) {
        if (!state.mixer || !levels) return;
        const channels = mixerChannels().map((channel) => (
          channel.name === name ? { ...channel, levels } : channel
        ));
        state.mixer = { ...state.mixer, channels };
      }

      async function resetMixerChannelMax(name) {
        if (state.mixerBusy) return;
        setMixerBusy(true);
        try {
          const result = await api(
            `/mixer/channels/${encodeURIComponent(name)}/levels/reset-max`,
            { method: "POST", body: {} }
          );
          updateMixerChannelLevels(name, result?.levels);
          renderMixer();
          toast(`${name} 的峰值已重置`);
          clearError();
        } catch (error) {
          showError(describeError(error));
          toast(describeError(error), "error");
        } finally {
          setMixerBusy(false);
          renderMixer();
        }
      }

      async function resetAllMixerMax() {
        const channels = mixerChannels();
        if (state.mixerBusy || !channels.length) return;
        setMixerBusy(true);
        const results = await Promise.allSettled(channels.map((channel) => (
          api(`/mixer/channels/${encodeURIComponent(channel.name)}/levels/reset-max`, {
            method: "POST",
            body: {}
          })
        )));
        const failures = results.filter((result) => result.status === "rejected");
        await refreshMixerLevels();
        setMixerBusy(false);
        renderMixer();
        if (failures.length) {
          showError(`有 ${failures.length} 个通道峰值重置失败。`);
        } else {
          toast("全部通道峰值已重置");
          clearError();
        }
      }

      async function closeMixerChannel(name) {
        if (state.mixerBusy || name === (state.mixer?.masterChannel || "master")) return;
        setMixerBusy(true);
        try {
          await api(`/mixer/channels/${encodeURIComponent(name)}`, { method: "DELETE" });
          removeMixerChannel(name);
          renderMixer();
          toast(`Mixer 通道 ${name} 已关闭`);
          clearError();
        } catch (error) {
          showError(describeError(error));
          toast(describeError(error), "error");
        } finally {
          setMixerBusy(false);
          renderMixer();
        }
      }

      async function refreshMixerLevels() {
        if (document.hidden || state.loading || mixerPollInFlight) return;
        mixerPollInFlight = true;
        try {
          state.mixer = await api("/mixer");
          renderMixer();
        } catch (error) {
          const now = Date.now();
          if (now - mixerLastErrorAt > 10000) {
            mixerLastErrorAt = now;
            showError(`Mixer 电平刷新失败：${describeError(error)}`);
          }
        } finally {
          mixerPollInFlight = false;
        }
      }

      function setBusy(busy) {
        state.busy = busy;
        $$("[data-command]").forEach((button) => {
          button.disabled = busy;
        });
        $("button[type='submit']", els.seekForm).disabled = busy;
        updateCellEditorState();
        renderTrackInstrumentEditor();
      }

      async function runCommand(name) {
        if (state.busy) return;
        const paths = {
          "engine-start": ["/engine/start", "引擎启动请求已发送"],
          "engine-restart": ["/engine/restart", "引擎已重启"],
          "engine-stop": ["/engine/stop", "引擎已停止"],
          play: ["/transport/play", "已开始播放"],
          record: ["/transport/record", "已开始录制"],
          stop: ["/transport/stop", "走带已停止"]
        };
        let command = paths[name];
        if (name === "pause-resume") {
          command = els.pauseButton.dataset.mode === "resume"
            ? ["/transport/resume", "已从暂停恢复"]
            : ["/transport/pause", "已暂停"];
        }
        if (!command) return;

        setBusy(true);
        try {
          await api(command[0], { method: "POST", body: {} });
          toast(command[1]);
          await loadDashboard({ quiet: true });
          clearError();
        } catch (error) {
          showError(describeError(error));
          toast(describeError(error), "error");
        } finally {
          setBusy(false);
        }
      }

      async function seek(event) {
        event.preventDefault();
        const position = Number(els.seekPosition.value);
        if (!Number.isFinite(position) || position < 0) {
          showError("定位位置必须是大于等于 0 的秒数。");
          return;
        }
        setBusy(true);
        try {
          await api("/transport/position", {
            method: "PUT",
            body: {
              position,
              timeline: els.timelineSelect.value || "@document"
            }
          });
          toast(`已定位到 ${formatTime(position)}`);
          await loadDashboard({ quiet: true });
          clearError();
        } catch (error) {
          showError(describeError(error));
        } finally {
          setBusy(false);
        }
      }

      async function selectBank(index) {
        if (index === state.selectedBank) return;
        state.selectedBank = index;
        state.selectedCell = null;
        renderBanks();
        renderSequence();
        renderBankEditor();
        renderCellReadout();
        const failures = [];
        await loadCells(failures);
        renderSequence();
        if (failures.length) showError(failures.join("；"));
      }

      async function selectTrack(index) {
        if (index === state.selectedTrack) {
          renderTrackEditor();
          renderTrackInstrumentEditor();
          return;
        }
        state.selectedTrack = index;
        state.selectedInstrument = null;
        state.instrumentError = "";
        renderSequence();
        renderTrackEditor();
        const error = await loadTrackInstrument(index);
        if (error) {
          showError(`轨道乐器读取失败：${error}`);
          toast(`轨道乐器读取失败：${error}`, "error");
        }
      }

      function selectCell(name) {
        const cell = state.cells.find((item) => item.name === name);
        state.selectedCell = cell || {
          name,
          bankIndex: state.selectedBank,
          stepIndex: null,
          trackIndex: null
        };
        renderSequence();
        renderCellReadout();
      }

      function setQuickEditMode(enabled) {
        state.quickEditMode = Boolean(enabled);
        els.quickEditMode.checked = state.quickEditMode;
        renderSequence();
        if (state.quickEditMode) {
          toast("快速编辑已开启：使用 Cell Note 的音高和力度切换单元格");
        }
      }

      async function quickToggleCellNote(name) {
        if (!state.quickEditMode || state.quickEditSaving ||
          state.cellSaving || state.busy) {
          return;
        }

        const cell = state.cells.find((item) => item.name === name);
        if (!cell) {
          selectCell(name);
          showError(`无法快速编辑 ${name}：Cell 数据尚未加载。`);
          return;
        }

        let note = null;
        let stamp = {
          number: Number(cell.note?.number ?? 60),
          velocity: Number(cell.note?.velocity ?? 100)
        };
        if (!cell.note) {
          const number = readNoteValue(els.noteNumber, "MIDI 音高");
          if (number === null) return;
          const velocity = readNoteValue(els.noteVelocity, "力度");
          if (velocity === null) return;
          note = { number, velocity };
          stamp = { number, velocity };
        }

        state.quickEditSaving = true;
        state.quickEditCellName = name;
        selectCell(name);
        try {
          const updated = await api(`/cells/${encodeURIComponent(name)}`, {
            method: "PATCH",
            body: { note }
          });
          replaceCell(updated);
          if (state.quickEditMode) {
            els.noteNumber.value = String(stamp.number);
            els.noteVelocity.value = String(stamp.velocity);
          }
          toast(note
            ? `${name} 已写入 Note ${stamp.number}`
            : `${name} 的 Note 已清除`);
          clearError();
        } catch (error) {
          showError(`快速编辑失败：${describeError(error)}`);
          toast(`快速编辑失败：${describeError(error)}`, "error");
        } finally {
          state.quickEditSaving = false;
          state.quickEditCellName = "";
          renderSequence();
          renderCellReadout();
        }
      }

      function setCellSaving(saving) {
        state.cellSaving = saving;
        updateCellEditorState();
      }

      function replaceCell(updated) {
        state.cells = state.cells.map((cell) => cell.name === updated.name ? updated : cell);
        if (state.selectedCell?.name === updated.name) {
          state.selectedCell = updated;
        }
        renderSequence();
        renderCellReadout();
      }

      function readNoteValue(input, label) {
        const raw = input.value.trim();
        const value = Number(raw);
        if (raw === "" || !Number.isInteger(value) || value < 0 || value > 127) {
          showError(`${label}必须是 0 到 127 之间的整数。`);
          input.focus();
          return null;
        }
        return value;
      }

      async function saveCellNote(event) {
        event.preventDefault();
        const cell = state.selectedCell;
        if (!cell || state.cellSaving || state.quickEditSaving || state.busy) return;

        const number = readNoteValue(els.noteNumber, "MIDI 音高");
        if (number === null) return;
        const velocity = readNoteValue(els.noteVelocity, "力度");
        if (velocity === null) return;

        const cellName = cell.name;
        setCellSaving(true);
        try {
          const updated = await api(`/cells/${encodeURIComponent(cellName)}`, {
            method: "PATCH",
            body: { note: { number, velocity } }
          });
          replaceCell(updated);
          toast(`${cellName} 的 Note 已保存`);
          clearError();
        } catch (error) {
          showError(describeError(error));
          toast(describeError(error), "error");
        } finally {
          setCellSaving(false);
        }
      }

      async function clearCellNote() {
        const cell = state.selectedCell;
        if (!cell?.note || state.cellSaving || state.quickEditSaving || state.busy) return;

        const cellName = cell.name;
        setCellSaving(true);
        try {
          const updated = await api(`/cells/${encodeURIComponent(cellName)}`, {
            method: "PATCH",
            body: { note: null }
          });
          replaceCell(updated);
          toast(`${cellName} 的 Note 已清除`);
          clearError();
        } catch (error) {
          showError(describeError(error));
          toast(describeError(error), "error");
        } finally {
          setCellSaving(false);
        }
      }

      async function saveTrack(event) {
        event.preventDefault();
        const track = selectedTrack();
        if (!track) return;
        const payload = {
          name: $("#track-name").value,
          label: $("#track-label").value,
          description: $("#track-description").value,
          order: Number($("#track-order").value),
          channel: Number($("#track-channel").value),
          gainDb: Number($("#track-gain").value),
          enabled: $('[name="enabled"]', els.trackForm).checked,
          solo: $('[name="solo"]', els.trackForm).checked,
          mute: $('[name="mute"]', els.trackForm).checked
        };
        els.saveTrack.disabled = true;
        try {
          const updated = await api(`/tracks/${track.index}`, { method: "PATCH", body: payload });
          state.tracks = state.tracks.map((item) => item.index === track.index ? updated : item);
          renderSequence();
          renderTrackEditor();
          toast("Track 已保存");
          clearError();
        } catch (error) {
          showError(describeError(error));
          toast(describeError(error), "error");
        } finally {
          els.saveTrack.disabled = false;
        }
      }

      async function saveTrackInstrument(event) {
        event.preventDefault();
        const track = selectedTrack();
        const selected = selectedInstrumentOption();
        if (!track || !selected || state.instrumentSaving ||
          state.instrumentLoading || state.busy) {
          return;
        }
        if (sameInstrument(selected, state.selectedInstrument)) return;

        const trackIndex = track.index;
        state.instrumentSaving = true;
        state.instrumentError = "";
        renderTrackInstrumentEditor();
        try {
          const updated = await api(
            `/tracks/${encodeURIComponent(trackIndex)}/instrument`,
            {
              method: "PUT",
              body: {
                name: selected.name,
                preset: selected.preset
              }
            }
          );
          if (state.selectedTrack === trackIndex) {
            state.selectedInstrument = updated;
          }
          toast(`${track.label || track.name || `Track ${trackIndex}`} 已切换为 ${updated.label || updated.name}`);
          clearError();
        } catch (error) {
          const message = describeError(error);
          if (state.selectedTrack === trackIndex) {
            state.instrumentError = message;
          }
          showError(`轨道乐器切换失败：${message}`);
          toast(`轨道乐器切换失败：${message}`, "error");
        } finally {
          state.instrumentSaving = false;
          renderTrackInstrumentEditor();
        }
      }

      async function saveBank(event) {
        event.preventDefault();
        const bank = selectedBank();
        if (!bank) return;
        els.saveBank.disabled = true;
        try {
          const updated = await api(`/banks/${bank.index}`, {
            method: "PATCH",
            body: {
              label: els.bankLabel.value,
              description: els.bankDescription.value
            }
          });
          state.banks = state.banks.map((item) => item.index === bank.index ? updated : item);
          renderBanks();
          renderSequence();
          toast("Bank 已保存");
          clearError();
        } catch (error) {
          showError(describeError(error));
          toast(describeError(error), "error");
        } finally {
          els.saveBank.disabled = false;
        }
      }

      async function refreshLive() {
        if (document.hidden || state.loading || state.busy) return;
        const requests = [
          ["status", "/status"],
          ["engine", "/engine"]
        ];
        const results = await Promise.allSettled(requests.map(([, path]) => api(path)));
        results.forEach((result, index) => {
          if (result.status === "fulfilled") state[requests[index][0]] = result.value;
        });
        renderEngine();
        renderStatus();
      }

      async function refreshTransportPosition() {
        if (document.hidden || state.loading || state.busy || transportPollInFlight) return;
        transportPollInFlight = true;
        try {
          const results = await Promise.allSettled([
            api("/transport"),
            api("/transport/positions")
          ]);
          const failures = [];
          if (results[0].status === "fulfilled") {
            state.transport = results[0].value;
          } else {
            failures.push(describeError(results[0].reason));
          }
          if (results[1].status === "fulfilled") {
            state.positions = results[1].value;
          } else {
            failures.push(describeError(results[1].reason));
          }
          renderTransport();
          renderPositions();
          if (failures.length > 0) {
            const now = Date.now();
            if (now - transportLastErrorAt > 10000) {
              transportLastErrorAt = now;
              showError(`走带位置刷新失败：${failures.join("；")}`);
            }
          }
        } finally {
          transportPollInFlight = false;
        }
      }

      async function executeActions() {
        let payload;
        try {
          payload = JSON.parse(els.actionEditor.value);
        } catch (error) {
          showError(`Action JSON 无效：${error.message}`);
          els.actionResponse.textContent = error.message;
          return;
        }

        els.executeActions.disabled = true;
        els.actionResponse.textContent = "执行中…";
        try {
          const data = await api("/actions", { method: "POST", body: payload });
          els.actionResponse.textContent = JSON.stringify(data, null, 2);
          toast("Action 执行完成");
          await loadDashboard({ quiet: true });
        } catch (error) {
          els.actionResponse.textContent = JSON.stringify(error.payload || {
            error: {
              code: error.code || "HTTP_ERROR",
              message: error.message
            }
          }, null, 2);
          showError(describeError(error));
        } finally {
          els.executeActions.disabled = false;
        }
      }

      function fillStatusAction() {
        els.actionEditor.value = JSON.stringify({
          actions: [{
            name: "status",
            params: { all: true }
          }]
        }, null, 2);
      }

      function fillStartAction() {
        els.actionEditor.value = JSON.stringify({
          actions: [
            { name: "start_engine", params: {} },
            { name: "play", params: {} },
            {
              name: "status",
              params: {
                all: false,
                keys: ["engine.started", "transport.playing"]
              }
            }
          ]
        }, null, 2);
      }

      function wireEvents() {
        els.refreshButton.addEventListener("click", () => loadDashboard());
        els.dismissError.addEventListener("click", clearError);
        els.seekForm.addEventListener("submit", seek);
        els.trackForm.addEventListener("submit", saveTrack);
        els.trackInstrumentForm.addEventListener("submit", saveTrackInstrument);
        els.trackInstrumentSelect.addEventListener("change", updateTrackInstrumentActionState);
        els.quickEditMode.addEventListener("change", () => {
          setQuickEditMode(els.quickEditMode.checked);
        });
        els.cellForm.addEventListener("submit", saveCellNote);
        els.clearCellNote.addEventListener("click", clearCellNote);
        els.bankForm.addEventListener("submit", saveBank);
        els.mixerOpenForm.addEventListener("submit", openMixerChannel);
        els.mixerResetAll.addEventListener("click", resetAllMixerMax);
        els.mixerChannels.addEventListener("input", (event) => {
          const gain = event.target.closest?.('[data-mixer-control="gain"]');
          if (!gain) return;
          const card = gain.closest("[data-mixer-channel]");
          const value = $("[data-mixer-gain-value]", card);
          if (value) value.textContent = formatMixerDB(gain.value);
        });
        els.mixerChannels.addEventListener("change", (event) => {
          const control = event.target.closest?.("[data-mixer-control]");
          const card = control?.closest("[data-mixer-channel]");
          if (!control || !card) return;
          const name = card.dataset.mixerChannel;
          const field = control.dataset.mixerControl;
          if (field === "gain") {
            const gain = Number(control.value);
            if (Number.isFinite(gain)) {
              patchMixerChannel(name, { gainDb: gain },
                `${name} 增益已设为 ${formatMixerDB(gain)}`);
            }
            return;
          }
          const labels = {
            enabled: control.checked ? "已启用" : "已禁用",
            solo: control.checked ? "Solo 已开启" : "Solo 已关闭",
            mute: control.checked ? "已静音" : "已取消静音"
          };
          patchMixerChannel(name, { [field]: control.checked },
            `${name} ${labels[field] || "状态已更新"}`);
        });
        els.mixerChannels.addEventListener("click", (event) => {
          const action = event.target.closest?.("[data-mixer-action]");
          const card = action?.closest("[data-mixer-channel]");
          if (!action || !card) return;
          const name = card.dataset.mixerChannel;
          if (action.dataset.mixerAction === "reset-max") {
            resetMixerChannelMax(name);
          } else if (action.dataset.mixerAction === "close") {
            closeMixerChannel(name);
          }
        });
        els.executeActions.addEventListener("click", executeActions);
        $("#fill-status-action").addEventListener("click", fillStatusAction);
        $("#fill-start-action").addEventListener("click", fillStartAction);

        els.midiOctave.addEventListener("change", () => {
          state.midiOctave = Number(els.midiOctave.value) || 3;
          renderMidiKeyboard();
        });
        els.midiChannel.addEventListener("change", () => {
          state.midiChannel = Number(els.midiChannel.value) || 0;
          setMidiActivity(`输入通道切换为 CH ${state.midiChannel + 1}`, "idle");
        });
        els.midiVelocity.addEventListener("input", () => {
          state.midiVelocity = Math.max(1, Math.min(127, Number(els.midiVelocity.value) || 1));
          els.midiVelocityValue.textContent = String(state.midiVelocity);
        });
        els.midiKeyboard.addEventListener("pointerdown", startMidiPointer);
        els.midiKeyboard.addEventListener("pointermove", moveMidiPointer);
        els.midiKeyboard.addEventListener("pointerup", stopMidiPointer);
        els.midiKeyboard.addEventListener("pointercancel", stopMidiPointer);
        els.midiKeyboard.addEventListener("lostpointercapture", stopMidiPointer);

        document.addEventListener("click", (event) => {
          const commandButton = event.target.closest("[data-command]");
          if (commandButton) {
            runCommand(commandButton.dataset.command);
            return;
          }
          const bankButton = event.target.closest("[data-bank-index]");
          if (bankButton) {
            selectBank(Number(bankButton.dataset.bankIndex));
            return;
          }
          const trackButton = event.target.closest("[data-track-index]");
          if (trackButton) {
            selectTrack(Number(trackButton.dataset.trackIndex));
            return;
          }
          const cellButton = event.target.closest("[data-cell-name]");
          if (cellButton) {
            if (state.quickEditMode) {
              quickToggleCellNote(cellButton.dataset.cellName);
            } else {
              selectCell(cellButton.dataset.cellName);
            }
          }
        });

        document.addEventListener("keydown", (event) => {
          const target = event.target;
          const editing = target instanceof HTMLInputElement ||
            target instanceof HTMLTextAreaElement ||
            target instanceof HTMLSelectElement;
          if (editing || event.ctrlKey || event.metaKey || event.altKey) return;

          const semitone = MIDI_PC_KEYS[event.code];
          if (semitone !== undefined) {
            event.preventDefault();
            if (!event.repeat) {
              const note = (state.midiOctave + 1) * 12 + semitone;
              startMidiNote(note, `keyboard:${event.code}`);
            }
            return;
          }

          if (event.repeat || event.code !== "Space") return;
          event.preventDefault();
          runCommand("pause-resume");
        });

        document.addEventListener("keyup", (event) => {
          const source = `keyboard:${event.code}`;
          if (!activeMidiSources.has(source)) return;
          event.preventDefault();
          stopMidiNote(source);
        });

        window.addEventListener("blur", releaseAllMidiNotes);

        document.addEventListener("visibilitychange", () => {
          if (document.hidden) {
            releaseAllMidiNotes();
          } else {
            refreshLive();
            refreshTransportPosition();
          }
        });
      }

      function init() {
        wireEvents();
        renderMidiChannels();
        els.midiVelocityValue.textContent = String(state.midiVelocity);
        renderMidiKeyboard();
        loadDashboard();
        window.setInterval(refreshLive, 4000);
        window.setInterval(refreshTransportPosition, 100);
        window.setInterval(refreshMixerLevels, 120);
      }

      init();
    })();
  
