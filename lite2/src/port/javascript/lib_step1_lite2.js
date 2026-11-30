"use strict";

//////////////////////////////////////////////////////////////////////////////
// constants and helpers

const theModuleName = "github.com/ak47less/step1go/lite2";
const theModuleVersion = "v0.0.1-20261130-r2";
const theModuleRevision = 2;

const ConfiguratorOrderNone = 0;
const ConfiguratorOrderDefault = 1;
const ConfiguratorOrderLib = 2;
const ConfiguratorOrderCli = 3;
const ConfiguratorOrderFinal = 4;

const MixerChannelNameMaster = "master";
const innerMixerLevelSilence = -100;
const innerMixerLevelLfAttackRate = 0.9;
const innerMixerLevelLfReleaseRate = 0.08;

const TimelineTypeMin = 0;
const TimelineTypeRoot = 1;
const TimelineTypeDocument = 2;
const TimelineTypeEngine = 3;
const TimelineTypeLoop = 4;
const TimelineTypeFrame = 5;
const TimelineTypeClip = 6;
const TimelineTypeTransport = 7;
const TimelineTypeStep = 8;
const TimelineTypeBar = 9;
const TimelineTypeBeat = 10;
const TimelineTypeMax = 11;

const EventTypeMin = 0;
const EventTypeOnAddTrack = 1;
const EventTypeOnRemoveTrack = 2;
const EventTypeOnChangeBank = 3;
const EventTypeMax = 4;

const MidiEventTypeNone = 0;
const MidiEventTypeNoteOn = 1;
const MidiEventTypeNoteOff = 2;
const MidiEventTypeNotePreload = 3;
const MidiEventTypeCc = 4;
const MetNone = MidiEventTypeNone;
const MetNoteOn = MidiEventTypeNoteOn;
const MetNoteOff = MidiEventTypeNoteOff;
const MetNotePreload = MidiEventTypeNotePreload;
const MetCc = MidiEventTypeCc;

const ClockUnitNone = 0;
const ClockUnitStep = 1;
const ClockUnitFrame = 2;

const ClockChannelIdNone = 0;
const ClockChannelIdFrameNow = 1;
const ClockChannelIdFramePreload = 2;
const ClockChannelIdStepNow = 3;
const ClockChannelIdStepPreload = 4;

const AudioContextStateSuspended = "suspended";
const AudioContextStateRunning = "running";
const AudioContextStateClosed = "closed";

const OscillatorTypeSine = "sine";
const OscillatorTypeSquare = "square";
const OscillatorTypeSawtooth = "sawtooth";
const OscillatorTypeTriangle = "triangle";
const OscillatorTypeCustom = "custom";

const BiquadFilterTypeLowpass = "lowpass";
const BiquadFilterTypeHighpass = "highpass";
const BiquadFilterTypeBandpass = "bandpass";
const BiquadFilterTypeLowshelf = "lowshelf";
const BiquadFilterTypeHighshelf = "highshelf";
const BiquadFilterTypePeaking = "peaking";
const BiquadFilterTypeNotch = "notch";
const BiquadFilterTypeAllpass = "allpass";

const PanningModelTypeEqualPower = "equalpower";
const PanningModelTypeHRTF = "HRTF";
const DistanceModelTypeLinear = "linear";
const DistanceModelTypeInverse = "inverse";
const DistanceModelTypeExponential = "exponential";
const OverSampleTypeNone = "none";
const OverSampleType2x = "2x";
const OverSampleType4x = "4x";

const LogLevel0 = 0;
const LogLevelMin = 1;
const LogLevelTrace = 2;
const LogLevelDebug = 3;
const LogLevelInfo = 4;
const LogLevelWarn = 5;
const LogLevelError = 6;
const LogLevelFatal = 7;
const LogLevelMax = 8;

function innerError(message) {
  return message instanceof Error ? message : new Error(String(message));
}

function innerJoinErrors(older, next) {
  if (older == null) {
    return innerError(next);
  }
  if (next == null) {
    return innerError(older);
  }
  return new Error(`${older.message}\n${innerError(next).message}`);
}

function innerIsNil(value) {
  return value === null || value === undefined;
}

function innerFormat(fmt, ...args) {
  let index = 0;
  return String(fmt).replace(
    /%([+#0\- 0-9.]*)([%svdfqtxXT])/g,
    (match, _flags, kind) => {
      if (kind === "%") {
        return "%";
      }
      const value = args[index++];
      switch (kind) {
        case "s":
          return String(value);
        case "d":
        case "v":
          return String(value);
        case "f":
          return String(value);
        case "q":
          return JSON.stringify(String(value));
        case "t":
          return Boolean(value) ? "true" : "false";
        case "x":
        case "X":
          return Number(value).toString(16);
        case "T":
          if (value === null) return "<nil>";
          if (value === undefined) return "<undefined>";
          return value.constructor && value.constructor.name
            ? value.constructor.name
            : typeof value;
        default:
          return match;
      }
    },
  );
}

function innerStableSort(values, compare) {
  return values
    .map((value, index) => ({ value, index }))
    .sort((a, b) => compare(a.value, b.value) || a.index - b.index)
    .map((item) => item.value);
}

function innerCompareText(left, right) {
  const a = String(left);
  const b = String(right);
  return a < b ? -1 : a > b ? 1 : 0;
}

//////////////////////////////////////////////////////////////////////////////
// common support used by the Go module

class GainPercent extends Number {
  DB() {
    return new GainDB(20 * Math.log10(Number(this) / 100));
  }

  Rate() {
    return new GainRate(Number(this) / 100);
  }
}

class GainDB extends Number {
  Percent() {
    return new GainPercent(100 * Math.pow(10, Number(this) / 20));
  }

  Rate() {
    return new GainRate(Math.pow(10, Number(this) / 20));
  }
}

class GainRate extends Number {
  DB() {
    return new GainDB(20 * Math.log10(Number(this)));
  }

  Percent() {
    return new GainPercent(Number(this) * 100);
  }
}

class PitchInfo {
  constructor() {
    this.Number = 0;
    this.Name = "";
    this.Group = 0;
    this.Tone = 0;
    this.Frequency = 0;
  }

  GetInfo() {
    return innerGetPitchInfo(Number(this.Number), this);
  }
}

class PitchNumber extends Number {
  GetInfo(destination) {
    return innerGetPitchInfo(Number(this), destination);
  }
}

const theToneNames = [
  "C",
  "C#",
  "D",
  "D#",
  "E",
  "F",
  "F#",
  "G",
  "G#",
  "A",
  "A#",
  "B",
];

function innerGetPitchInfo(number, destination) {
  const dst = destination || new PitchInfo();
  const value = Number(number);
  const group = Math.trunc(value / 12) - 1;
  const tone = ((value % 12) + 12) % 12;
  dst.Number = value;
  dst.Name = `${theToneNames[tone]}${group}`;
  dst.Group = group;
  dst.Frequency = 440 * Math.pow(2, (value - 69) / 12);
  dst.Tone = tone;
  return dst;
}

class Logger {
  constructor() {
    this.tag = "step1go";
    this.levelGate = LogLevelInfo;
  }

  SetGate(level) {
    this.levelGate = level;
    return this;
  }

  SetTag(tag) {
    this.tag = tag;
    return this;
  }

  IsLevelEnabled(level) {
    return level >= this.levelGate;
  }

  Fatal(fmt, ...args) {
    return this.innerWrite(LogLevelFatal, fmt, args);
  }

  Error(fmt, ...args) {
    return this.innerWrite(LogLevelError, fmt, args);
  }

  Warn(fmt, ...args) {
    return this.innerWrite(LogLevelWarn, fmt, args);
  }

  Info(fmt, ...args) {
    return this.innerWrite(LogLevelInfo, fmt, args);
  }

  Debug(fmt, ...args) {
    return this.innerWrite(LogLevelDebug, fmt, args);
  }

  Trace(fmt, ...args) {
    return this.innerWrite(LogLevelTrace, fmt, args);
  }

  innerWrite(level, fmt, args) {
    if (!this.IsLevelEnabled(level)) {
      return this;
    }
    const levelName = LogLevelString(level);
    const line = `[${levelName}] ${new Date().toISOString()} (${this.tag}) ${innerFormat(
      fmt,
      ...args,
    )}`;
    const target = level >= LogLevelError ? console.error : console.log;
    target.call(console, line);
    return this;
  }
}

function LogLevelString(level) {
  switch (level) {
    case LogLevelInfo:
      return "INFO_";
    case LogLevelDebug:
      return "DEBUG";
    case LogLevelTrace:
      return "TRACE";
    case LogLevelWarn:
      return "WARN_";
    case LogLevelError:
      return "ERROR";
    case LogLevelFatal:
      return "FATAL";
    default:
      return `LogLevel(${level})`;
  }
}

let theLogger = null;

function Log() {
  if (theLogger === null) {
    theLogger = new Logger();
  }
  return theLogger;
}

//////////////////////////////////////////////////////////////////////////////
// core

class Module {
  constructor() {
    this.Name = "";
    this.Version = "";
    this.Revision = 0;
  }

  String() {
    return `[lite2.module name:'${this.Name}' version:'${this.Version}' rev:${this.Revision} ]`;
  }
}

class Properties {
  constructor(initial) {
    this.values = new Map();
    if (initial instanceof Properties) {
      for (const [name, value] of initial.values) {
        this.values.set(name, value);
      }
    } else if (initial instanceof Map) {
      for (const [name, value] of initial) {
        this.values.set(String(name), String(value));
      }
    } else if (initial && typeof initial === "object") {
      for (const [name, value] of Object.entries(initial)) {
        if (value !== undefined && value !== null) {
          this.values.set(name, String(value));
        }
      }
    }
  }

  Init() {
    return this;
  }

  GetValue(name) {
    const value = this.values.get(String(name));
    return value === undefined ? "" : value;
  }

  SetValue(name, value) {
    this.values.set(String(name), String(value));
    return this;
  }

  GetValueOptional(name, defaultValue) {
    const value = this.GetValue(name);
    return value === "" ? defaultValue : value;
  }

  GetValueRequired(name) {
    const value = this.GetValue(name);
    if (value === "") {
      throw new Error(`no property with name '${name}'`);
    }
    return value;
  }

  Getter() {
    return new innerPropertyGetter().init(this);
  }

  Keys() {
    return Array.from(this.values.keys());
  }

  [Symbol.iterator]() {
    return this.values[Symbol.iterator]();
  }
}

function innerParseIntStrict(text, unsigned, bits) {
  const str = String(text);
  if (!/^[+-]?\d+$/.test(str) || (unsigned && str[0] === "-")) {
    throw new Error(`invalid integer '${str}'`);
  }
  const value = BigInt(str);
  let min = null;
  let max = null;
  if (bits === 8) {
    min = unsigned ? 0n : -128n;
    max = unsigned ? 255n : 127n;
  } else if (bits === 32) {
    min = unsigned ? 0n : -2147483648n;
    max = unsigned ? 4294967295n : 2147483647n;
  }
  if ((min !== null && value < min) || (max !== null && value > max)) {
    throw new Error(`integer '${str}' out of range`);
  }
  return Number(value);
}

function innerParseFloatStrict(text) {
  const str = String(text).trim();
  if (
    str === "" ||
    !/^[+-]?(?:Infinity|NaN|(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?)$/.test(
      str,
    )
  ) {
    throw new Error(`invalid float '${text}'`);
  }
  return Number(str);
}

function innerParseBoolStrict(text) {
  switch (String(text)) {
    case "1":
    case "t":
    case "T":
    case "TRUE":
    case "true":
    case "True":
      return true;
    case "0":
    case "f":
    case "F":
    case "FALSE":
    case "false":
    case "False":
      return false;
    default:
      throw new Error(`invalid boolean '${text}'`);
  }
}

class innerPropertyGetter {
  constructor() {
    this.err = null;
    this.required = true;
    this.table = new Properties();
  }

  GetFloat32(name, ...defaultValues) {
    const found = this.innerGetValue(name);
    if (found.ok) {
      try {
        return Math.fround(innerParseFloatStrict(found.value));
      } catch (err) {
        this.innerAddParseError(name, err);
      }
    }
    return defaultValues.length > 0 ? Math.fround(defaultValues[0]) : 0;
  }

  GetFloat64(name, ...defaultValues) {
    const found = this.innerGetValue(name);
    if (found.ok) {
      try {
        return innerParseFloatStrict(found.value);
      } catch (err) {
        this.innerAddParseError(name, err);
      }
    }
    return defaultValues.length > 0 ? defaultValues[0] : 0;
  }

  GetBool(name, ...defaultValues) {
    const found = this.innerGetValue(name);
    if (found.ok) {
      try {
        return innerParseBoolStrict(found.value);
      } catch (err) {
        this.innerAddParseError(name, err);
      }
    }
    return defaultValues.length > 0 ? defaultValues[0] : false;
  }

  GetByte(name, ...defaultValues) {
    const found = this.innerGetValue(name);
    if (found.ok) {
      try {
        return innerParseIntStrict(found.value, false, 8) & 0xff;
      } catch (err) {
        this.innerAddParseError(name, err);
      }
    }
    return defaultValues.length > 0 ? defaultValues[0] : 0;
  }

  GetInt(name, ...defaultValues) {
    const found = this.innerGetValue(name);
    if (found.ok) {
      try {
        return innerParseIntStrict(found.value, false, 0);
      } catch (err) {
        this.innerAddParseError(name, err);
      }
    }
    return defaultValues.length > 0 ? defaultValues[0] : 0;
  }

  GetString(name, ...defaultValues) {
    const found = this.innerGetValue(name);
    if (found.ok) {
      return found.value;
    }
    return defaultValues.length > 0 ? defaultValues[0] : "";
  }

  GetUint(name, ...defaultValues) {
    const found = this.innerGetValue(name);
    if (found.ok) {
      try {
        return innerParseIntStrict(found.value, true, 0);
      } catch (err) {
        this.innerAddParseError(name, err);
      }
    }
    return defaultValues.length > 0 ? defaultValues[0] : 0;
  }

  Properties() {
    return this.table;
  }

  Error() {
    return this.err;
  }

  Optional() {
    this.required = false;
    return this;
  }

  Required() {
    this.required = true;
    return this;
  }

  init(table) {
    this.table = table instanceof Properties ? table : new Properties(table);
    this.err = null;
    this.required = true;
    return this;
  }

  innerGetValue(name) {
    const value = this.table.GetValue(name);
    if (value === "") {
      if (this.required) {
        this.innerAddError(new Error(`no property with name '${name}'`));
      }
      return { value, ok: false };
    }
    return { value, ok: true };
  }

  innerAddParseError(name, err) {
    if (err == null) {
      return;
    }
    this.innerAddError(
      new Error(`parse property error, name:${name} error:${innerError(err).message}`),
    );
  }

  innerAddError(err) {
    if (err == null) {
      return;
    }
    this.err = innerJoinErrors(this.err, err);
  }
}

class theErrorHandlerType {
  constructor() {
    this.logger = null;
  }

  innerHandle(err) {
    if (err == null) {
      return;
    }
    this.innerGetLogger().Error("Error: %s", innerError(err).message);
  }

  innerGetLogger() {
    if (this.logger === null) {
      this.logger = Log();
    }
    return this.logger;
  }
}

const theErrorHandler = new theErrorHandlerType();

function handleError(err) {
  theErrorHandler.innerHandle(err);
}

function HandleError(err) {
  theErrorHandler.innerHandle(err);
}

class Timer {
  constructor() {
    this.Delay = 0;
    this.Interval = 0;
    this.Handler = null;
    this.workerId = 0;
    this.timerId = null;
  }

  Start() {
    this.workerId++;
    this.innerWork(this.workerId, this.Handler, this.Delay);
  }

  Stop() {
    this.workerId = -1;
    if (this.timerId !== null) {
      clearTimeout(this.timerId);
      this.timerId = null;
    }
  }

  innerWork(worker, handler, delay) {
    if (handler == null) {
      return;
    }
    this.timerId = setTimeout(() => {
      this.timerId = null;
      if (worker !== this.workerId) {
        return;
      }
      try {
        const result = handler(this);
        if (result && typeof result.catch === "function") {
          result.catch(handleError);
        } else if (result instanceof Error) {
          handleError(result);
        }
      } catch (err) {
        handleError(err);
      }
      this.innerWork(worker, handler, this.Interval);
    }, this.secToDu(delay));
  }

  secToDu(seconds) {
    return Math.max(Number(seconds) * 1000, 1);
  }
}

class TimePoint extends Number {
  Add(length) {
    return new TimePoint(Number(this) + Number(length));
  }

  Sub(point) {
    return new TimeLength(Number(this) - Number(point));
  }
}

class TimeLength extends Number {
  Absolute() {
    return new TimeLength(Math.abs(Number(this)));
  }
}

class FrameIndex extends Number {}

class StepPosition extends Number {
  Remainder(count) {
    const divisor = Math.max(Number(count), 1);
    return Number(this) % divisor;
  }
}

class Timeline {
  constructor() {
    this.Name = "";
    this.Type = TimelineTypeMin;
    this.Parent = null;
    this.Offset = 0;
    this.Length = 0;
    this.Loop = false;
  }

  GetTotalOffset() {
    let point = this;
    let total = 0;
    for (let count = 32; count > 0; count--) {
      if (point == null) {
        break;
      }
      total += Number(point.Offset);
      point = point.Parent;
    }
    return total;
  }
}

class AbsolutePosition extends Number {
  Relative(base, destination) {
    const dst = destination || new RelativePosition();
    const timeline = base || new Timeline();
    dst.Ref = timeline;
    dst.Pos = Number(this) - timeline.GetTotalOffset();
    return dst;
  }
}

class RelativePosition {
  constructor() {
    this.Ref = null;
    this.Pos = 0;
  }

  Absolute() {
    const timeline = this.Ref || new Timeline();
    return new AbsolutePosition(timeline.GetTotalOffset() + Number(this.Pos));
  }

  Clone() {
    const dst = new RelativePosition();
    dst.Ref = this.Ref;
    dst.Pos = this.Pos;
    return dst;
  }
}

function innerAsAbsolute(value) {
  return value instanceof AbsolutePosition
    ? value
    : new AbsolutePosition(Number(value));
}

//////////////////////////////////////////////////////////////////////////////
// webaudioapi constants and native context factory

class BaseAudioContext {}
class AudioContext {}
class AudioParam {}
class AudioNode {}
class AudioScheduledSourceNode extends AudioNode {}
class OscillatorNodeDecl extends AudioScheduledSourceNode {}
class GainNodeDecl extends AudioNode {}
class AudioDestinationNode extends AudioNode {}
class AudioBuffer {}
class AudioBufferSourceNode extends AudioScheduledSourceNode {}
class BiquadFilterNodeDecl extends AudioNode {}
class IirFilterNode extends AudioNode {}
class DelayNodeDecl extends AudioNode {}
class DynamicsCompressorNodeDecl extends AudioNode {}
class AnalyserNodeDecl extends AudioNode {}
class PannerNodeDecl extends AudioNode {}
class ChannelSplitterNodeDecl extends AudioNode {}
class ChannelMergerNodeDecl extends AudioNode {}
class ConstantSourceNodeDecl extends AudioScheduledSourceNode {}
class WaveShaperNodeDecl extends AudioNode {}
class PeriodicWave {}
class AudioProcessingEvent {}
class ScriptProcessorNodeDecl extends AudioNode {}
class Driver {}
class AudioContextFactory {}

class NativeAudioContextFactory extends AudioContextFactory {
  constructor(contextConstructor) {
    super();
    this.contextConstructor = contextConstructor || null;
  }

  CreateAudioContext(options) {
    const ContextConstructor =
      this.contextConstructor ||
      (typeof globalThis !== "undefined" &&
        (globalThis.AudioContext || globalThis.webkitAudioContext));
    if (typeof ContextConstructor !== "function") {
      throw new Error("native Web Audio API AudioContext is not available");
    }
    return options === undefined
      ? new ContextConstructor()
      : new ContextConstructor(options);
  }
}

class NativeAudioDriver extends Driver {
  constructor(contextConstructor) {
    super();
    this.factory = new NativeAudioContextFactory(contextConstructor);
  }

  GetFactory() {
    return this.factory;
  }
}

function NewNativeAudioDriver(contextConstructor) {
  return new NativeAudioDriver(contextConstructor);
}

//////////////////////////////////////////////////////////////////////////////
// lib: configuration and application context

class Configuration {
  constructor() {
    this.Properties = new Properties();
    this.WebServer = null;
    this.Configurators = [];
    this.Parts = [];
    this.ApplicationContextFactory = null;
    this.Driver = null;
  }

  SetProperty(name, value) {
    if (name === "" || value === "") {
      return;
    }
    if (this.Properties == null) {
      this.Properties = new Properties();
    }
    this.Properties.SetValue(name, value);
  }

  GetProperty(name) {
    return this.Properties == null ? "" : this.Properties.GetValue(name);
  }
}

class ConfiguratorRegistration {
  constructor() {
    this.Name = "";
    this.Description = "";
    this.Order = ConfiguratorOrderNone;
    this.Configurator = null;
  }
}

class WebServerConfig {
  constructor() {
    this.Enabled = false;
    this.Host = "";
    this.Port = 0;
  }
}

class LifeCycle {
  constructor() {
    this.OnInit = null;
    this.OnLoop = null;
    this.OnCreate = null;
    this.OnStart = null;
    this.OnResume = null;
    this.OnPause = null;
    this.OnStop = null;
    this.OnDestroy = null;
    this.Order = 0;
  }
}

class innerLifeManager {
  constructor() {
    this.cycles = [];
    this.cache = null;
    this.main = null;
    this.context = null;
    this.onInitDone = false;
    this.onCreateDone = false;
    this.onStartDone = false;
    this.paused = false;
  }

  AddCycle(lifeCycle) {
    if (lifeCycle == null) {
      throw new Error("life cycle is nil");
    }
    this.cycles.push(lifeCycle);
    this.cache = null;
    const state = { ...this };
    return this.innerReplay(lifeCycle, state);
  }

  AddLife(life) {
    if (innerIsNil(life) || typeof life.GetLifeCycle !== "function") {
      throw new Error("life is nil");
    }
    const lifeCycle = life.GetLifeCycle();
    if (lifeCycle == null) {
      throw new Error("life cycle is nil");
    }
    return this.AddCycle(lifeCycle);
  }

  GetMain() {
    if (this.main === null) {
      this.main = new innerMainLife(this);
    }
    return this.main;
  }

  innerReplay(lifeCycle, state) {
    if (state.onInitDone && state.context != null && lifeCycle.OnInit != null) {
      this.innerThrowIfError(lifeCycle.OnInit(state.context));
    }
    if (state.onCreateDone && lifeCycle.OnCreate != null) {
      this.innerThrowIfError(lifeCycle.OnCreate());
    }
    if (state.onStartDone) {
      if (lifeCycle.OnStart != null) {
        this.innerThrowIfError(lifeCycle.OnStart());
      }
      if (!state.paused && lifeCycle.OnResume != null) {
        this.innerThrowIfError(lifeCycle.OnResume());
      }
    }
    return undefined;
  }

  innerThrowIfError(value) {
    if (value instanceof Error) {
      throw value;
    }
    return value;
  }

  innerOnInit(context) {
    if (context == null) {
      return Promise.reject(new Error("application context is nil"));
    }
    this.context = context;
    this.onInitDone = true;
    const cycles = this.innerSortedCyclesLocked();
    for (const lifeCycle of cycles) {
      if (lifeCycle.OnInit != null) {
        const result = lifeCycle.OnInit(context);
        if (result instanceof Error) {
          throw result;
        }
      }
    }
    return undefined;
  }

  innerRunCreate() {
    this.onCreateDone = true;
    return this.innerRunStage(this.innerSortedCyclesLocked(), false, "OnCreate");
  }

  innerRunStart() {
    this.onStartDone = true;
    return this.innerRunStage(this.innerSortedCyclesLocked(), false, "OnStart");
  }

  innerRunResume() {
    this.paused = false;
    return this.innerRunStage(this.innerSortedCyclesLocked(), false, "OnResume");
  }

  innerRunPause() {
    this.paused = true;
    return this.innerRunStage(this.innerSortedCyclesLocked(), true, "OnPause");
  }

  innerRunLoop() {
    return this.innerRunStage(this.innerSortedCyclesLocked(), false, "OnLoop");
  }

  innerRunStop() {
    return this.innerRunStage(this.innerSortedCyclesLocked(), true, "OnStop");
  }

  innerRunDestroy() {
    return this.innerRunStage(this.innerSortedCyclesLocked(), true, "OnDestroy");
  }

  innerRunStage(cycles, reverse, callbackName) {
    for (let index = 0; index < cycles.length; index++) {
      const position = reverse ? cycles.length - 1 - index : index;
      const callback = cycles[position][callbackName];
      if (callback == null) {
        continue;
      }
      const result = callback();
      if (result instanceof Error) {
        throw result;
      }
    }
    return undefined;
  }

  innerSortedCyclesLocked() {
    if (this.cache === null) {
      this.cache = innerStableSort(
        this.cycles.filter((item) => item != null),
        (a, b) => Number(a.Order) - Number(b.Order),
      );
    }
    return this.cache.slice();
  }
}

class innerMainLife {
  constructor(manager) {
    this.manager = manager;
  }

  GetLifeCycle() {
    if (this.manager == null) {
      return null;
    }
    const manager = this.manager;
    const lifeCycle = new LifeCycle();
    lifeCycle.OnInit = (context) => manager.innerOnInit(context);
    lifeCycle.OnCreate = () => manager.innerRunCreate();
    lifeCycle.OnStart = () => manager.innerRunStart();
    lifeCycle.OnResume = () => manager.innerRunResume();
    lifeCycle.OnLoop = () => manager.innerRunLoop();
    lifeCycle.OnPause = () => manager.innerRunPause();
    lifeCycle.OnStop = () => manager.innerRunStop();
    lifeCycle.OnDestroy = () => manager.innerRunDestroy();
    return lifeCycle;
  }
}

function NewLifeManager() {
  return new innerLifeManager();
}

class ApplicationContext {
  constructor() {
    this.Configuration = null;
    this.Properties = new Properties();
    this.Factory = null;
    this.Runner = null;
    this.EngineContext = null;
    this.SequencerContext = null;
    this.SessionContext = null;
    this.TransportContext = null;
    this.Module = null;
    this.Logger = null;
    this.Parts = null;
    this.LifeManager = null;
    this.Session = null;
    this.Engine = null;
    this.Sequencer = null;
    this.EventDispatcher = null;
    this.Transport = null;
    this.Clock = null;
    this.InstrumentManager = null;
    this.Mixer = null;
    this.Stopper = null;
    this.Controller = null;
    this.View = null;
  }
}

class innerApplicationContextFactory {
  CreateApplicationContext(configuration) {
    const context = new ApplicationContext();
    context.Configuration = configuration;
    context.Factory = this;
    context.EngineContext = new EngineContext();
    context.SessionContext = new SessionContext();
    context.SequencerContext = new SequencerContext();
    context.TransportContext = new TransportContext();
    context.Parts = NewPartManager();
    context.LifeManager = NewLifeManager();
    context.Logger = Log();
    context.EngineContext.AC = context;
    context.SessionContext.AC = context;
    context.SequencerContext.AC = context;
    context.TransportContext.AC = context;
    this.innerApplyAll(configuration, context);
    return context;
  }

  innerApplyAll(configuration, context) {
    const procedures = [
      this.innerApplyProperties1,
      this.innerApplyConfigurators,
      this.innerApplyProperties2,
      this.innerApplyParts,
      this.innerInitLifeCycle,
    ];
    for (const procedure of procedures) {
      procedure.call(this, context, configuration);
    }
  }

  innerApplyProperties1(context, configuration) {
    const original = configuration.Properties || new Properties();
    context.Properties = original;
    configuration.Properties = new Properties();
  }

  innerApplyConfigurators(context, configuration) {
    const registrations = configuration.Configurators.filter(
      (item) => item != null && item.Configurator != null,
    );
    const sorted = innerStableSort(
      registrations,
      (a, b) => Number(a.Order) - Number(b.Order),
    );
    for (const registration of sorted) {
      registration.Configurator.Configure(configuration);
    }
  }

  innerApplyProperties2(context, configuration) {
    const merged = new Properties(configuration.Properties);
    for (const [name, value] of context.Properties) {
      merged.SetValue(name, value);
    }
    context.Properties = merged;
    configuration.Properties = merged;
  }

  innerApplyParts(context, configuration) {
    const registry = context.Parts.GetRegistry();
    for (const item of configuration.Parts) {
      registry.RegisterAny(item);
    }
  }

  innerInitLifeCycle(context, _configuration) {
    for (const name of context.Parts.ListNames()) {
      const info = context.Parts.GetInfoByName(name);
      const life = info.Part;
      if (life != null && typeof life.GetLifeCycle === "function") {
        context.LifeManager.AddLife(life);
      }
    }
    const mainLife = context.LifeManager.GetMain();
    const mainCycle = mainLife.GetLifeCycle();
    const result = mainCycle.OnInit(context);
    if (result instanceof Error) {
      throw result;
    }
  }
}

function NewApplicationContextFactory() {
  return new innerApplicationContextFactory();
}

//////////////////////////////////////////////////////////////////////////////
// lib: parts, lifecycle runners, and actions

class PartInfo {
  constructor() {
    this.Class = "";
    this.Name = "";
    this.ID = 0;
    this.Label = "";
    this.Part = null;
  }
}

const firstAutoPartId = 0x123456789;

class innerPartManager {
  constructor() {
    this.nextId = 0;
    this.byId = new Map();
    this.byName = new Map();
  }

  RegisterAny(object) {
    if (object == null) {
      throw new Error("part is nil");
    }
    if (object instanceof PartInfo) {
      return this.Register(object);
    }
    if (typeof object.ListParts === "function") {
      return this.RegisterProvider(object);
    }
    const info = new PartInfo();
    info.Part = object;
    return this.Register(info);
  }

  Register(info) {
    if (info == null) {
      throw new Error("part info is nil");
    }
    if (innerIsNil(info.Part)) {
      throw new Error(`part ${JSON.stringify(info.Name)} has no instance`);
    }
    if (info.ID === 0) {
      info.ID = this.innerMakeNextIdLocked();
      if (info.ID === 0) {
        throw new Error("part id space is exhausted");
      }
    }
    if (info.Name === "") {
      info.Name = `unnamed_part_${info.ID}`;
    }
    const existingById = this.byId.get(info.ID);
    if (existingById != null) {
      throw new Error(
        `part id ${info.ID} is already registered as ${JSON.stringify(
          existingById.Name,
        )}`,
      );
    }
    const existingByName = this.byName.get(info.Name);
    if (existingByName != null) {
      throw new Error(
        `part name ${JSON.stringify(info.Name)} is already registered with id ${
          existingByName.ID
        }`,
      );
    }
    this.byId.set(info.ID, info);
    this.byName.set(info.Name, info);
    return undefined;
  }

  RegisterProvider(provider) {
    if (innerIsNil(provider)) {
      throw new Error("part provider is nil");
    }
    for (const info of provider.ListParts()) {
      this.Register(info);
    }
    return undefined;
  }

  GetInfo(id) {
    const info = this.byId.get(id);
    if (info == null) {
      throw new Error(`part with id ${id} is not registered`);
    }
    return info;
  }

  GetInfoByName(name) {
    const info = this.byName.get(name);
    if (info == null) {
      throw new Error(`part with name ${JSON.stringify(name)} is not registered`);
    }
    return info;
  }

  GetPart(id) {
    const info = this.GetInfo(id);
    if (innerIsNil(info.Part)) {
      throw new Error(`part ${JSON.stringify(info.Name)} has no instance`);
    }
    return info.Part;
  }

  GetRegistry() {
    return this;
  }

  ListNames() {
    return innerStableSort(Array.from(this.byName.keys()), (a, b) =>
      a < b ? -1 : a > b ? 1 : 0,
    );
  }

  innerMakeNextIdLocked() {
    if (this.nextId === 0) {
      this.nextId = firstAutoPartId;
    }
    for (let id = this.nextId; id !== 0; id++) {
      if (!this.byId.has(id)) {
        this.nextId = id + 1;
        return id;
      }
    }
    return 0;
  }
}

function NewPartManager() {
  return new innerPartManager();
}

class DefaultAppRunner {
  Run(context) {
    const life = context.LifeManager.GetMain();
    const lifeCycle = life.GetLifeCycle();
    this.invokeStage(context, "create", lifeCycle.OnCreate);
    try {
      this.invokeStage(context, "start", lifeCycle.OnStart);
      try {
        this.invokeStage(context, "resume", lifeCycle.OnResume);
        try {
          return this.invokeStage(context, "loop", lifeCycle.OnLoop);
        } finally {
          this.invokeStage(context, "pause", lifeCycle.OnPause);
        }
      } finally {
        this.invokeStage(context, "stop", lifeCycle.OnStop);
      }
    } finally {
      this.invokeStage(context, "destroy", lifeCycle.OnDestroy);
    }
  }

  invokeStage(context, stageName, callback) {
    if (context == null || callback == null) {
      return undefined;
    }
    context.Logger.Info("DefaultAppRunner: on stage '%s'", stageName);
    const result = callback();
    if (result instanceof Error) {
      throw result;
    }
    return result;
  }

  GetLifeCycle() {
    const lifeCycle = new LifeCycle();
    lifeCycle.OnInit = (context) => this.onInit(context);
    return lifeCycle;
  }

  onInit(context) {
    context.Runner = this;
    return undefined;
  }
}

//////////////////////////////////////////////////////////////////////////////
// lib: events and MIDI

class Event {
  constructor() {
    this.Name = "";
    this.Type = EventTypeMin;
    this.ID = 0;
    this.Sender = null;
    this.Dispatcher = null;
  }
}

class EventCallback {
  constructor() {
    this.Priority = 0;
    this.ID = 0;
    this.Name = "";
    this.Type = EventTypeMin;
    this.Handler = null;
  }
}

class DefaultEventDispatcher {
  constructor() {
    this.context = null;
  }

  AddListener(_listener) {
    throw new Error("unimplemented");
  }

  Dispatch(_event) {
    throw new Error("unimplemented");
  }

  RemoveListener(_callback) {
    throw new Error("unimplemented");
  }

  GetLifeCycle() {
    const lifeCycle = new LifeCycle();
    lifeCycle.OnInit = (context) => this.onInit(context);
    lifeCycle.OnCreate = () => this.onCreate();
    return lifeCycle;
  }

  onInit(context) {
    context.EventDispatcher = this;
    this.context = context;
    return undefined;
  }

  onCreate() {
    const observer = new ClockObserver();
    observer.Preload = false;
    observer.Unit = ClockUnitFrame;
    observer.Handler = (event) => this.onFrameClock(event);
    this.context.Clock.AddObserver(observer);
    return undefined;
  }

  onFrameClock(event) {
    const logger = this.context.Logger;
    if (logger.IsLevelEnabled(LogLevelTrace)) {
      logger.Trace(
        "DefaultEventDispatcher: on_frame() [event index:%d unit:%d unit_len:%f realtime:%f thistime:%f ]",
        event.Index,
        event.Unit,
        Number(event.UnitLength),
        Number(event.Realtime),
        Number(event.Thistime),
      );
    }
    return undefined;
  }
}

class MidiNote {
  constructor() {
    this.Number = 0;
    this.Velocity = 0;
  }
}

class MidiNotePre extends MidiNote {
  constructor() {
    super();
    this.TimeOn = new AbsolutePosition(0);
    this.TimeOff = new AbsolutePosition(0);
  }
}

class MidiCC {
  constructor() {
    this.Key = 0;
    this.Value = 0;
  }
}

class MidiEvent {
  constructor() {
    this.Type = MidiEventTypeNone;
    this.Channel = 0;
    this.CC = null;
    this.NoteOn = null;
    this.NoteOff = null;
    this.NotePre = null;
  }
}

//////////////////////////////////////////////////////////////////////////////
// lib: actions, sessions, sequencers, and stopper

class ActionContext {
  constructor() {
    this.AC = null;
    this.EC = null;
  }
}

class Action {
  constructor() {
    this.Context = null;
    this.Name = "";
  }
}

class ActionEvent {
  constructor() {
    this.Context = null;
    this.Action = null;
    this.Sender = null;
  }
}

class DefaultActionController {
  constructor() {
    this.context = null;
  }

  NewContext() {
    const context = new ActionContext();
    context.AC = this.context;
    context.EC = this.context.EngineContext;
    return context;
  }

  Pause(_context) {
    return this.context.Transport.Pause();
  }

  Play(_context) {
    return this.context.Transport.Play();
  }

  Record(_context) {
    return this.context.Transport.Record();
  }

  RestartEngine(context) {
    try {
      this.StopEngine(context);
    } catch (_ignored) {
      // Go ignores the StopEngine return value before restarting.
    }
    return this.StartEngine(context);
  }

  Resume(_context) {
    return this.context.Transport.Resume();
  }

  Seek(_context, _position) {
    throw new Error("unimplemented");
  }

  StartEngine(context) {
    return context.EC.Engine.Start();
  }

  Stop(_context) {
    return this.context.Transport.Stop();
  }

  StopEngine(context) {
    return context.EC.Engine.Stop();
  }

  GetLifeCycle() {
    const lifeCycle = new LifeCycle();
    lifeCycle.OnInit = (context) => this.innerOnInit(context);
    lifeCycle.OnCreate = () => this.innerOnCreate();
    return lifeCycle;
  }

  innerOnInit(context) {
    this.context = context;
    return undefined;
  }

  innerOnCreate() {
    return undefined;
  }
}

class SessionContext {
  constructor() {
    this.AC = null;
    this.Session = null;
    this.SPB = 0;
    this.BPM = 0;
    this.FPS = 0;
  }
}

class DefaultSession {
  constructor() {
    this.context = null;
  }

  GetSessionContext() {
    return this.context;
  }

  GetLifeCycle() {
    const lifeCycle = new LifeCycle();
    lifeCycle.OnInit = (context) => this.onInit(context);
    return lifeCycle;
  }

  onInit(context) {
    const sessionContext = context.SessionContext;
    sessionContext.Session = this;
    context.Session = this;
    this.context = sessionContext;
    return undefined;
  }
}

class SequencerContext {
  constructor() {
    this.AC = null;
    this.Sequencer = null;
    this.Cube = new Cube();
  }
}

class DefaultSequencer {
  constructor() {
    this.context = null;
  }

  GetSequencerContext() {
    return this.context;
  }

  GetLifeCycle() {
    const lifeCycle = new LifeCycle();
    lifeCycle.OnInit = (context) => this.onInit(context);
    return lifeCycle;
  }

  onInit(context) {
    const sequencerContext = context.SequencerContext;
    sequencerContext.Sequencer = this;
    context.Sequencer = this;
    this.context = sequencerContext;
    this.innerInitCube(context);
    return undefined;
  }

  innerInitCube(context) {
    const configuration = new CubeConfig();
    const cube = this.context.Cube;
    const getter = context.Properties.Getter();
    configuration.BankListCapacity = getter.GetUint("cube.banks.capacity");
    configuration.StepListCapacity = getter.GetUint("cube.steps.capacity");
    configuration.TrackListCapacity = getter.GetUint("cube.tracks.capacity");
    configuration.BankListLength = getter.GetUint("cube.banks.length");
    configuration.StepListLength = getter.GetUint("cube.steps.length");
    configuration.TrackListLength = getter.GetUint("cube.tracks.length");
    if (getter.Error() != null) {
      throw getter.Error();
    }
    cube.Init(configuration);
    return undefined;
  }
}

class innerStopper {
  constructor() {
    this.context = null;
    this.enableWaitLoop = false;
  }

  Stop() {
    this.context.EngineContext.Stopping = true;
    return undefined;
  }

  GetLifeCycle() {
    const lifeCycle = new LifeCycle();
    lifeCycle.Order = 9999;
    lifeCycle.OnInit = (context) => this.innerOnInit(context);
    lifeCycle.OnCreate = () => this.innerOnCreate();
    lifeCycle.OnStart = () => this.innerOnStart();
    lifeCycle.OnLoop = () => this.innerOnRunLoop();
    lifeCycle.OnStop = () => this.innerOnStop();
    lifeCycle.OnDestroy = () => this.innerOnDestroy();
    return lifeCycle;
  }

  innerOnInit(context) {
    const getter = context.Properties.Getter().Required();
    context.Stopper = this;
    this.context = context;
    this.enableWaitLoop = getter.GetBool("stopper.wait-loop.enabled");
    if (getter.Error() != null) {
      throw getter.Error();
    }
    return undefined;
  }

  innerOnCreate() {
    return undefined;
  }

  innerOnStart() {
    return undefined;
  }

  innerOnRunLoop() {
    if (this.enableWaitLoop) {
      return this.innerWaitForStopping();
    }
    return undefined;
  }

  innerOnStop() {
    this.context.EngineContext.Stopped = true;
    return undefined;
  }

  innerOnDestroy() {
    return undefined;
  }

  innerWaitForStopping() {
    const engineContext = this.context.EngineContext;
    while (!engineContext.Stopping && !engineContext.Stopped) {
      Atomics.wait(new Int32Array(new SharedArrayBuffer(4)), 0, 0, 1000);
    }
    return undefined;
  }
}

function NewStopper() {
  return new innerStopper();
}

//////////////////////////////////////////////////////////////////////////////
// lib: MVC

class MVC {
  GetLifeCycle() {
    const lifeCycle = new LifeCycle();
    lifeCycle.OnInit = (context) => this.innerOnInit(context);
    return lifeCycle;
  }

  innerOnInit(context) {
    const view = new innerView(context);
    const controller = new innerController(context, view);
    context.View = view;
    context.Controller = controller;
    return undefined;
  }
}

function NewMVC() {
  return new MVC();
}

class innerView {
  constructor(context) {
    this.context = context;
  }

  GetSPB() {
    return this.context.SessionContext.SPB;
  }

  GetBPM() {
    return this.context.SessionContext.BPM;
  }

  GetFPS() {
    return this.context.SessionContext.FPS;
  }

  ListTracks() {
    return this.context.SequencerContext.Cube.Tracks;
  }

  GetTrackByIndex(index) {
    return this.context.SequencerContext.Cube.Buffers.TrackBuffer.GetTrack(
      Number(index),
    );
  }

  GetTrackByName(name) {
    if (String(name) === "") {
      throw new Error("param: 'name' of track is empty");
    }
    for (const track of this.context.SequencerContext.Cube.Tracks) {
      if (track != null && track.Name === name) {
        return track;
      }
    }
    throw new Error(`no track with name '${name}'`);
  }

  ListInstruments() {
    return this.context.InstrumentManager.ListInstruments();
  }

  IsEngineRunning() {
    const engine = this.context.EngineContext;
    return engine.Started && !engine.Stopped && !engine.Stopping;
  }
}

class innerController {
  constructor(context, view) {
    this.context = context;
    this.view = view;
  }

  innerUpdateStepTimeline(bpm, spb) {
    const timeline = this.context.EngineContext.Timelines.Step;
    let value = Number(bpm) * Number(spb);
    value = Math.min(Math.max(value, 10), 100000);
    timeline.Length = 60 / value;
    return undefined;
  }

  SetSPB(spb) {
    const value = Math.min(Math.max(Number(spb), 1), 100);
    const session = this.context.SessionContext;
    session.SPB = value;
    return this.innerUpdateStepTimeline(session.BPM, session.SPB);
  }

  SetBPM(bpm) {
    const value = Math.min(Math.max(Number(bpm), 10), 1024);
    const session = this.context.SessionContext;
    session.BPM = value;
    return this.innerUpdateStepTimeline(session.BPM, session.SPB);
  }

  SetFPS(fps) {
    const value = Math.max(Number(fps), 1);
    const session = this.context.SessionContext;
    session.FPS = value;
    this.context.EngineContext.Timelines.Frame.Length = 1 / value;
    return undefined;
  }

  SelectInstrumentForTrack(trackName, selector) {
    if (selector == null) {
      throw new Error("param: 'selector' (InstrumentSelector) is nil");
    }
    const track = this.view.GetTrackByName(trackName);
    if (track == null) {
      throw new Error("var 'track' is nil");
    }

    const current = track.InstrumentHolder;
    const candidate = new InstrumentHolder();
    candidate.Selector = selector;
    candidate.Context = current.Context;
    candidate.Loader = current.Loader;
    candidate.Channel = current.Channel;
    candidate.Load();
    try {
      current.Unload();
    } catch (err) {
      try {
        candidate.Unload();
      } catch (_ignored) {
        // The original error is the one returned to the caller.
      }
      throw err;
    }

    Object.assign(current, candidate);
    return undefined;
  }

  Pause() {
    return this.context.Transport.Pause();
  }

  Play() {
    return this.context.Transport.Play();
  }

  Record() {
    return this.context.Transport.Record();
  }

  Resume() {
    return this.context.Transport.Resume();
  }

  RestartEngine() {
    return this.context.Engine.Restart();
  }

  Seek(position) {
    return this.context.Transport.Seek(position);
  }

  StartEngine() {
    return this.context.Engine.Start();
  }

  Stop() {
    return this.context.Transport.Stop();
  }

  StopEngine() {
    return this.context.Engine.Stop();
  }
}

//////////////////////////////////////////////////////////////////////////////
// lib: engine and transport

class Timelines {
  constructor() {
    this.Frame = null;
    this.Loop = null;
    this.Engine = null;
    this.Document = null;
    this.Step = null;
    this.Root = null;
    this.Transport = null;
  }
}

class Positions {
  constructor() {
    this.Playback = new AbsolutePosition(0);
    this.Preload = new AbsolutePosition(0);
    this.SelectionBegin = new AbsolutePosition(0);
    this.SelectionEnd = new AbsolutePosition(0);
    this.Raw = null;
    this.StopAt = null;
    this.Frame = 0;
    this.StepIndex = 0;
    this.StepPosition = 0;
  }
}

class EngineContext {
  constructor() {
    this.AC = null;
    this.Engine = null;
    this.Driver = null;
    this.AudioContext = null;
    this.Instrument = null;
    this.Positions = new Positions();
    this.Timelines = new Timelines();
    this.Starting = false;
    this.Started = false;
    this.Stopping = false;
    this.Stopped = false;
  }
}

class DefaultEngine {
  constructor() {
    this.context = null;
  }

  ToRawSeconds(position) {
    const relative = innerAsAbsolute(position).Relative(
      this.context.Timelines.Engine,
    );
    return relative.Pos;
  }

  GetRawPosition(destination) {
    if (destination == null) {
      return undefined;
    }
    const engineContext = this.context;
    destination.Pos = engineContext.AudioContext.currentTime;
    destination.Ref = engineContext.Timelines.Engine;
    return undefined;
  }

  Restart() {
    try {
      this.Stop();
    } catch (_ignored) {
      // Go ignores the Stop return value before restarting.
    }
    const context = this.context;
    context.Starting = false;
    context.Started = false;
    context.Stopping = false;
    context.Stopped = false;
    return this.Start();
  }

  innerStart() {
    const engineContext = this.context;
    engineContext.Starting = true;
    const promise = engineContext.AudioContext.resume();
    if (promise && typeof promise.catch === "function") {
      promise.catch(handleError);
    }
    return undefined;
  }

  innerStop() {
    return this.context.AC.Stopper.Stop();
  }

  Start() {
    return this.innerStart();
  }

  Stop() {
    return this.innerStop();
  }

  GetEngineContext() {
    return this.context;
  }

  GetLifeCycle() {
    const lifeCycle = new LifeCycle();
    lifeCycle.OnInit = (context) => this.innerOnInit(context);
    lifeCycle.OnCreate = () => this.innerOnCreate();
    lifeCycle.OnStart = () => this.innerOnStart();
    lifeCycle.OnResume = () => this.innerOnResume();
    lifeCycle.OnLoop = () => this.innerOnLoop();
    lifeCycle.OnStop = () => this.innerOnStop();
    return lifeCycle;
  }

  innerOnInit(context) {
    const engineContext = context.EngineContext;
    engineContext.Engine = this;
    context.Engine = this;
    this.context = engineContext;
    this.innerInitTimelines();
    return undefined;
  }

  innerOnCreate() {
    return this.innerLoadDriver();
  }

  innerOnStart() {
    return this.innerStart();
  }

  innerOnStop() {
    this.context.Stopped = true;
    return this.innerStop();
  }

  innerOnResume() {
    this.context.AC.EngineContext.Started = true;
    return undefined;
  }

  innerOnLoop() {
    return undefined;
  }

  innerLoadDriver() {
    const engineContext = this.context;
    const driver = engineContext.AC.Configuration.Driver;
    if (driver == null) {
      throw new Error("no audio driver been configured");
    }
    const factory = driver.GetFactory();
    const audioContext = factory.CreateAudioContext();
    engineContext.Driver = driver;
    engineContext.AudioContext = audioContext;
    return undefined;
  }

  innerInitTimelines() {
    const timelines = this.context.Timelines;
    const make = (type, name, loop, length) => {
      const timeline = new Timeline();
      timeline.Type = type;
      timeline.Name = name;
      timeline.Loop = loop;
      timeline.Length = length;
      return timeline;
    };

    timelines.Engine = make(TimelineTypeEngine, "@engine", false, 0);
    timelines.Document = make(TimelineTypeDocument, "@document", false, 0);
    timelines.Root = make(TimelineTypeRoot, "@root", false, 0);
    timelines.Loop = make(TimelineTypeLoop, "@loop", true, 1);
    timelines.Frame = make(TimelineTypeFrame, "@frame", true, 1);
    timelines.Transport = make(TimelineTypeTransport, "@transport", false, 0);
    timelines.Step = make(TimelineTypeStep, "@step", true, 1);

    timelines.Engine.Parent = timelines.Transport;
    timelines.Document.Parent = timelines.Root;
    timelines.Transport.Parent = timelines.Root;
    timelines.Loop.Parent = timelines.Document;
    timelines.Frame.Parent = timelines.Document;
    timelines.Step.Parent = timelines.Document;
    timelines.Root.Parent = null;
  }
}

class TransportContext {
  constructor() {
    this.AC = null;
    this.Transport = null;
    this.Playing = false;
    this.Recording = false;
    this.Paused = false;
  }
}

class innerTransport {
  constructor() {
    this.context = null;
  }

  innerGetRawEnginePosition(context) {
    const engineContext = context.EngineContext;
    const relative = new RelativePosition();
    relative.Ref = engineContext.Timelines.Engine;
    relative.Pos = engineContext.AudioContext.currentTime;
    return relative.Absolute();
  }

  innerRebaseTo(position) {
    if (position == null) {
      return undefined;
    }
    const transportContext = this.context;
    const engineContext = transportContext.AC.EngineContext;
    const want = Number(position.Absolute());
    const have = Number(this.innerGetRawEnginePosition(engineContext.AC));
    const timeline = engineContext.Timelines.Transport;
    timeline.Offset = Number(timeline.Offset) + (want - have);
    return undefined;
  }

  GetCurrentPosition() {
    const transportContext = this.context;
    const engineContext = transportContext.AC.EngineContext;
    const stopAt = engineContext.Positions.StopAt;
    const absolute =
      stopAt != null
        ? stopAt.Absolute()
        : this.innerGetRawEnginePosition(engineContext.AC);
    return absolute.Relative(engineContext.Timelines.Document);
  }

  Pause() {
    const context = this.context;
    const engineContext = context.AC.EngineContext;
    if (engineContext.Positions.StopAt != null) {
      return undefined;
    }
    const raw = this.innerGetRawEnginePosition(context.AC);
    engineContext.Positions.StopAt = raw.Relative(
      engineContext.Timelines.Document,
    );
    context.Paused = true;
    return undefined;
  }

  Play() {
    const context = this.context;
    const engineContext = context.AC.EngineContext;
    context.Playing = true;
    context.Paused = false;
    context.Recording = false;
    const stopAt = engineContext.Positions.StopAt;
    engineContext.Positions.StopAt = null;
    this.innerRebaseTo(stopAt);
    return undefined;
  }

  Record() {
    const context = this.context;
    const engineContext = context.AC.EngineContext;
    context.Playing = true;
    context.Paused = false;
    context.Recording = true;
    const stopAt = engineContext.Positions.StopAt;
    engineContext.Positions.StopAt = null;
    this.innerRebaseTo(stopAt);
    return undefined;
  }

  Resume() {
    const context = this.context;
    const engineContext = context.AC.EngineContext;
    const stopAt = engineContext.Positions.StopAt;
    engineContext.Positions.StopAt = null;
    this.innerRebaseTo(stopAt);
    context.Paused = false;
    return undefined;
  }

  Seek(position) {
    return this.innerRebaseTo(position);
  }

  Stop() {
    const context = this.context;
    const engineContext = context.AC.EngineContext;
    context.Playing = false;
    context.Paused = false;
    context.Recording = false;
    engineContext.Positions.StopAt =
      innerAsAbsolute(engineContext.Positions.SelectionBegin).Relative(
        engineContext.Timelines.Document,
      );
    return undefined;
  }

  GetLifeCycle() {
    const lifeCycle = new LifeCycle();
    lifeCycle.OnInit = (context) => this.innerOnInit(context);
    return lifeCycle;
  }

  innerOnInit(context) {
    context.TransportContext.Transport = this;
    context.Transport = this;
    this.context = context.TransportContext;
    return undefined;
  }
}

function NewTransport() {
  return new innerTransport();
}

class StepTimeline extends Timeline {
  Init(timeline) {
    if (timeline == null) {
      throw new Error("param: timeline is nil");
    }
    if (timeline.Type !== TimelineTypeStep) {
      throw new Error("the timeline-type is not 'step'");
    }
    Object.assign(this, timeline);
    return undefined;
  }

  ToStep(position) {
    const relative = innerAsAbsolute(position).Relative(this);
    let one = Number(this.Length);
    if (one < 0.001) {
      one = 0.001;
    }
    return Math.trunc(relative.Pos / one);
  }
}

class FrameTimeline extends Timeline {
  Init(timeline) {
    if (timeline == null) {
      throw new Error("param: timeline is nil");
    }
    if (timeline.Type !== TimelineTypeFrame) {
      throw new Error("the timeline-type is not 'frame'");
    }
    Object.assign(this, timeline);
    return undefined;
  }

  ToFrame(position) {
    const relative = innerAsAbsolute(position).Relative(this);
    let one = Number(this.Length);
    if (one < 0.001) {
      one = 0.001;
    }
    return Math.trunc(relative.Pos / one);
  }
}

//////////////////////////////////////////////////////////////////////////////
// lib: sequencer trigger

class innerSequencerTrigger {
  constructor() {
    this.context = null;
    this.logger = null;
  }

  GetLifeCycle() {
    const lifeCycle = new LifeCycle();
    lifeCycle.OnInit = (context) => this.innerOnInit(context);
    lifeCycle.OnCreate = () => this.innerOnCreate();
    lifeCycle.OnStart = () => this.innerOnStart();
    return lifeCycle;
  }

  innerOnInit(context) {
    this.context = context.SequencerContext;
    return undefined;
  }

  innerOnCreate() {
    const clock = this.context.AC.Clock;
    const observer = new ClockObserver();
    observer.ID = 0;
    observer.Clock = clock;
    observer.Priority = 0;
    observer.Preload = true;
    observer.Unit = ClockUnitStep;
    observer.Handler = (event) => this.innerOnStepClock(event);
    this.logger = this.context.AC.Logger;
    clock.AddObserver(observer);
    return undefined;
  }

  innerOnStart() {
    return undefined;
  }

  innerOnStepClock(event) {
    const context = this.context;
    const cube = context.Cube;
    const stepPosition = Number(event.Index);
    const stepIndex = stepPosition % Math.max(Number(cube.Steps.Length()), 1);
    const stepLength = context.AC.EngineContext.Timelines.Step.Length;
    const step = cube.Steps.GetStep(stepIndex);
    const bank = cube.GetCurrentBank();
    if (bank == null || step == null) {
      return undefined;
    }
    const traceEnabled = this.logger.IsLevelEnabled(LogLevelTrace);

    for (const track of cube.Tracks) {
      if (track == null) {
        continue;
      }
      const coordinate = new CellCoordinate();
      coordinate.BankIndex = bank.Index;
      coordinate.StepIndex = step.Index;
      coordinate.TrackIndex = track.Index;
      let cell;
      try {
        cell = cube.Cells.GetCell(coordinate);
      } catch (_ignored) {
        continue;
      }
      if (traceEnabled) {
        this.logger.Trace(
          "[on_cube_cell  bank:%d  step:%d  track:%d ]",
          cell.BankIndex,
          cell.StepIndex,
          cell.TrackIndex,
        );
      }
      this.innerOnCell(
        cell,
        stepLength,
        track,
        event.Realtime,
        event.Thistime,
      );
    }
    return undefined;
  }

  innerOnCell(cell, stepLength, track, realPosition, thisPosition) {
    const note = cell.Note;
    const holder = track.InstrumentHolder;
    let instrument = holder.Instrument;
    if (instrument == null) {
      try {
        holder.Load();
      } catch (_ignored) {
        // The original callback deliberately ignores this error.
      }
      instrument = holder.Instrument;
    }
    if (instrument == null || note == null) {
      return undefined;
    }

    const preload = new MidiNotePre();
    preload.Number = note.Number;
    preload.Velocity = note.Velocity;
    preload.TimeOn = thisPosition;
    preload.TimeOff = new AbsolutePosition(Number(thisPosition) + Number(stepLength));

    const event = new MidiEvent();
    event.Type = MidiEventTypeNotePreload;
    event.Channel = track.MidiChannel;
    event.NotePre = preload;
    instrument.Dispatch(event);
    return undefined;
  }
}

function NewSequencerTrigger() {
  return new innerSequencerTrigger();
}

//////////////////////////////////////////////////////////////////////////////
// lib: cube, banks, steps, tracks, and cells

class Bank {
  constructor() {
    this.Cube = null;
    this.Index = 0;
    this.Label = "";
    this.Description = "";
  }
}

class BankArray extends Array {
  Init(capacity) {
    if (this.Capacity() < 1) {
      for (let index = 0; index < Number(capacity); index++) {
        const bank = new Bank();
        bank.Index = index;
        bank.Label = `bank_${index}`;
        this.push(bank);
      }
    }
    return this;
  }

  GetBank(index) {
    if (0 <= index && index < this.Capacity() && this[index] != null) {
      return this[index];
    }
    throw new Error(`array: bank is nil with index(${index})`);
  }

  Slice(length) {
    const value = Number(length);
    return BankSlice.from(
      value <= this.Capacity() ? this.slice(0, value) : this.slice(),
    );
  }

  Capacity() {
    return this.length;
  }
}

class BankSlice extends Array {
  Length() {
    return this.length;
  }
}

class Step {
  constructor() {
    this.Cube = null;
    this.Index = 0;
  }
}

class StepArray extends Array {
  Init(capacity) {
    if (this.Capacity() < 1) {
      for (let index = 0; index < Number(capacity); index++) {
        const step = new Step();
        step.Index = index;
        this.push(step);
      }
    }
    return this;
  }

  Slice(length) {
    const value = Number(length);
    return StepSlice.from(
      value <= this.Capacity() ? this.slice(0, value) : this.slice(),
    );
  }

  Capacity() {
    return this.length;
  }
}

class StepSlice extends Array {
  Length() {
    return this.length;
  }

  GetStep(index) {
    return 0 <= index && index < this.length ? this[index] : null;
  }
}

class Track {
  constructor() {
    this.Cube = null;
    this.Enabled = false;
    this.Index = 0;
    this.Name = "";
    this.Label = "";
    this.Description = "";
    this.Order = 0;
    this.MidiChannel = 0;
    this.InstrumentHolder = new InstrumentHolder();
    this.MixerChannel = null;
  }
}

class TrackArray extends Array {
  Init(capacity) {
    if (this.Capacity() < 1) {
      for (let index = 0; index < Number(capacity); index++) {
        const name = `track_${index}`;
        const track = new Track();
        track.Index = index;
        track.Label = name;
        track.Name = name;
        track.Order = index;
        this.push(track);
      }
    }
    return this;
  }

  Slice(length) {
    const value = Number(length);
    return TrackSlice.from(
      value <= this.Capacity() ? this.slice(0, value) : this.slice(),
    );
  }

  Capacity() {
    return this.length;
  }

  GetTrack(index) {
    if (0 <= index && index < this.Capacity() && this[index] != null) {
      return this[index];
    }
    throw new Error(`array: track is nil with index(${index})`);
  }
}

class TrackSlice extends Array {
  Length() {
    return this.length;
  }
}

class CellCoordinate {
  constructor() {
    this.BankIndex = 0;
    this.StepIndex = 0;
    this.TrackIndex = 0;
  }
}

class ComplexCell extends CellCoordinate {}

class SimpleCell {
  constructor() {
    this.BankIndex = 0;
    this.StepIndex = 0;
    this.TrackIndex = 0;
    this.Name = "";
    this.OwnerCube = null;
    this.OwnerBank = null;
    this.OwnerStep = null;
    this.OwnerTrack = null;
    this.Complex = null;
    this.Note = null;
  }
}

class innerCellManager {
  constructor() {
    this.table = new Map();
  }

  GetCell(coordinate) {
    return this.GetCellByName(this.innerComputeCellName(coordinate));
  }

  GetCellByName(name) {
    const cell = this.table.get(name);
    if (cell == null) {
      throw new Error(`no cell with name '${name}'`);
    }
    return cell;
  }

  init(cube, configuration) {
    if (cube == null || configuration == null) {
      throw new Error("param(s) is nil");
    }
    for (let bank = 0; bank < Number(configuration.BankListCapacity); bank++) {
      for (let step = 0; step < Number(configuration.StepListCapacity); step++) {
        for (
          let track = 0;
          track < Number(configuration.TrackListCapacity);
          track++
        ) {
          const coordinate = new CellCoordinate();
          coordinate.BankIndex = bank;
          coordinate.StepIndex = step;
          coordinate.TrackIndex = track;
          const name = this.innerComputeCellName(coordinate);
          const cell = new SimpleCell();
          cell.Name = name;
          cell.OwnerCube = cube;
          cell.BankIndex = coordinate.BankIndex;
          cell.StepIndex = coordinate.StepIndex;
          cell.TrackIndex = coordinate.TrackIndex;
          this.table.set(name, cell);
        }
      }
    }
    return undefined;
  }

  ListAllCells() {
    return innerStableSort(Array.from(this.table.values()), (left, right) => {
      let difference = left.BankIndex - right.BankIndex;
      if (difference !== 0) return difference;
      difference = left.StepIndex - right.StepIndex;
      if (difference !== 0) return difference;
      return left.TrackIndex - right.TrackIndex;
    });
  }

  innerComputeCellName(coordinate) {
    return `b${coordinate.BankIndex}_s${coordinate.StepIndex}_t${coordinate.TrackIndex}`;
  }
}

function NewCellManager(cube, configuration) {
  const manager = new innerCellManager();
  manager.init(cube, configuration);
  return manager;
}

class CubeConfig {
  constructor() {
    this.BankListCapacity = 0;
    this.BankListLength = 0;
    this.StepListCapacity = 0;
    this.StepListLength = 0;
    this.TrackListCapacity = 0;
    this.TrackListLength = 0;
  }
}

class CubeBuffers {
  constructor() {
    this.BankBuffer = new BankArray();
    this.StepBuffer = new StepArray();
    this.TrackBuffer = new TrackArray();
  }
}

class Cube {
  constructor() {
    this.CurrentBank = null;
    this.CurrentBankIndex = 0;
    this.CurrentTrack = null;
    this.CurrentTrackIndex = 0;
    this.Cells = null;
    this.Buffers = new CubeBuffers();
    this.Banks = new BankSlice();
    this.Steps = new StepSlice();
    this.Tracks = new TrackSlice();
  }

  Init(configuration) {
    const buffers = this.Buffers;
    const banks = buffers.BankBuffer.Init(configuration.BankListCapacity);
    const steps = buffers.StepBuffer.Init(configuration.StepListCapacity);
    const tracks = buffers.TrackBuffer.Init(configuration.TrackListCapacity);
    const cells = NewCellManager(this, configuration);
    this.innerBindCells(cells, banks, steps, tracks);
    buffers.BankBuffer = banks;
    buffers.StepBuffer = steps;
    buffers.TrackBuffer = tracks;
    this.Cells = cells;
    this.Banks = banks.Slice(configuration.BankListLength);
    this.Steps = steps.Slice(configuration.StepListLength);
    this.Tracks = tracks.Slice(configuration.TrackListLength);
    return undefined;
  }

  innerBindCells(cells, banks, steps, tracks) {
    for (let bankIndex = 0; bankIndex < banks.Capacity(); bankIndex++) {
      const bank = banks[bankIndex];
      bank.Cube = this;
      for (let stepIndex = 0; stepIndex < steps.Capacity(); stepIndex++) {
        const step = steps[stepIndex];
        step.Cube = this;
        for (let trackIndex = 0; trackIndex < tracks.Capacity(); trackIndex++) {
          const track = tracks[trackIndex];
          track.Cube = this;
          const coordinate = new CellCoordinate();
          coordinate.BankIndex = bankIndex;
          coordinate.StepIndex = stepIndex;
          coordinate.TrackIndex = trackIndex;
          const cell = cells.GetCell(coordinate);
          cell.OwnerBank = bank;
          cell.OwnerStep = step;
          cell.OwnerTrack = track;
        }
      }
    }
    return undefined;
  }

  GetCurrentBank() {
    const index = this.CurrentBankIndex;
    if (this.CurrentBank != null && this.CurrentBank.Index === index) {
      return this.CurrentBank;
    }
    const bank = this.Buffers.BankBuffer.GetBank(index);
    this.CurrentBank = bank;
    this.CurrentBankIndex = bank.Index;
    return bank;
  }

  GetCurrentTrack() {
    const index = this.CurrentTrackIndex;
    if (this.CurrentTrack != null && this.CurrentTrack.Index === index) {
      return this.CurrentTrack;
    }
    const track = this.Buffers.TrackBuffer.GetTrack(index);
    this.CurrentTrack = track;
    this.CurrentTrackIndex = track.Index;
    return track;
  }
}

//////////////////////////////////////////////////////////////////////////////
// lib: instruments

class InstrumentSelector {
  constructor() {
    this.Name = "";
    this.Label = "";
    this.Preset = "";
  }
}

class InstrumentContext {
  constructor() {
    this.Engine = null;
  }
}

class InstrumentParams {
  constructor() {
    this.Selector = new InstrumentSelector();
    this.Context = null;
    this.Channel = null;
  }
}

class InstrumentRegistration {
  constructor() {
    this.Selector = new InstrumentSelector();
    this.Factory = null;
    this.Provider = null;
  }
}

class DefaultInstrumentLoader {
  LoadInstrument(holder) {
    if (holder == null) {
      throw new Error("param(s) is nil");
    }
    if (holder.Instrument != null) {
      return holder;
    }
    if (holder.Factory != null) {
      this.innerLoadWithFactory(holder, holder.Factory);
    }
    if (holder.Instrument == null && holder.Provider != null) {
      this.innerLoadWithProvider(holder, holder.Provider);
    }
    if (holder.Instrument == null && holder.Context != null) {
      this.innerLoadWithContext(holder, holder.Context);
    }
    if (holder.Instrument == null) {
      throw new Error("no required params to load Instrument");
    }
    return this.innerInvokeOnLoad(holder);
  }

  innerLoadWithFactory(holder, factory) {
    const params = new InstrumentParams();
    params.Selector = holder.Selector;
    params.Channel = holder.Channel;
    params.Context = holder.Context;
    const loaded = factory.CreateInstrument(params);
    if (loaded != null) {
      Object.assign(holder, loaded);
    }
    return undefined;
  }

  innerLoadWithProvider(holder, provider) {
    for (const registration of provider.ListRegistrations()) {
      if (registration == null || registration.Factory == null) {
        continue;
      }
      holder.Provider = provider;
      holder.Factory = registration.Factory;
      return this.innerLoadWithFactory(holder, holder.Factory);
    }
    throw new Error("no factory in the InstrumentProvider");
  }

  innerLoadWithContext(holder, instrumentContext) {
    if (holder == null || instrumentContext == null) {
      throw new Error(
        "DefaultInstrumentLoader.innerLoadWithContext() : params is nil",
      );
    }
    const engineContext = instrumentContext.Engine.GetEngineContext();
    const manager = engineContext.AC.InstrumentManager;
    const registration = manager.FindRegistration(holder.Selector, true);
    holder.Selector = registration.Selector;
    holder.Provider = registration.Provider;
    holder.Factory = registration.Factory;
    return this.innerLoadWithFactory(holder, holder.Factory);
  }

  innerInvokeOnLoad(holder) {
    const instrument = holder.Instrument;
    const onLoad = holder.OnLoad;
    if (instrument == null || onLoad == null) {
      return holder;
    }
    onLoad(holder);
    return holder;
  }
}

class InstrumentHolder {
  constructor() {
    this.Selector = new InstrumentSelector();
    this.Context = null;
    this.Instrument = null;
    this.Factory = null;
    this.Provider = null;
    this.Loader = null;
    this.Channel = null;
    this.OnLoad = null;
    this.OnUnload = null;
  }

  Load() {
    if (this.Instrument != null) {
      return undefined;
    }
    if (this.Loader == null) {
      this.Loader = new DefaultInstrumentLoader();
    }
    const loaded = this.Loader.LoadInstrument(this);
    if (loaded !== this && loaded != null) {
      Object.assign(this, loaded);
    }
    return undefined;
  }

  Unload() {
    const instrument = this.Instrument;
    const onUnload = this.OnUnload;
    try {
      if (instrument != null && onUnload != null) {
        onUnload(this);
      }
    } finally {
      this.Instrument = null;
      this.OnUnload = null;
      this.OnLoad = null;
    }
    return undefined;
  }
}

class innerInstrumentRegCache {
  constructor() {
    this.table = new Map();
  }

  find(key) {
    const item = this.table.get(key);
    if (item == null) {
      throw new Error(`no InstrumentRegistration with key '${key}'`);
    }
    return item;
  }

  getKey(selector) {
    if (selector == null) {
      return "";
    }
    return `${selector.Name}#${selector.Preset}`;
  }

  load(context) {
    for (const name of context.ac.Parts.ListNames()) {
      const info = context.ac.Parts.GetInfoByName(name);
      this.innerTryLoadItem(info.Part);
    }
    return undefined;
  }

  innerTryLoadItem(item) {
    if (item != null && typeof item.ListRegistrations === "function") {
      return this.addProvider(item);
    }
    return undefined;
  }

  addProvider(provider) {
    for (const registration of provider.ListRegistrations()) {
      this.addRegistration(registration);
    }
    return undefined;
  }

  addRegistration(registration) {
    if (registration == null) {
      throw new Error("param(s) is nil");
    }
    this.table.set(this.getKey(registration.Selector), registration);
    return undefined;
  }
}

class innerInstrumentRegContext {
  constructor() {
    this.ac = null;
    this.manager = null;
    this.registry = null;
    this.cache = null;
    this.theDefault = null;
  }

  getCache() {
    if (this.cache === null) {
      this.cache = new innerInstrumentRegCache();
      this.cache.load(this);
    }
    return this.cache;
  }
}

class innerInstrumentRegistry {
  constructor(context) {
    this.context = context;
  }

  GetLifeCycle() {
    const lifeCycle = new LifeCycle();
    lifeCycle.OnInit = (context) => this.innerOnInit(context);
    lifeCycle.OnCreate = () => this.innerOnCreate();
    return lifeCycle;
  }

  Register(provider) {
    return this.context.getCache().addProvider(provider);
  }

  innerOnInit(context) {
    this.context.ac = context;
    context.InstrumentManager = this.context.manager;
    return undefined;
  }

  innerOnCreate() {
    const info = this.innerLoadDefaultInfo();
    this.context.getCache();
    this.context.theDefault = info;
    return undefined;
  }

  innerLoadDefaultInfo() {
    const getter = this.context.ac.Properties.Getter().Required();
    const info = new InstrumentSelector();
    info.Name = getter.GetString("instrument.default.name");
    info.Label = getter.GetString("instrument.default.label");
    info.Preset = getter.GetString("instrument.default.preset");
    if (getter.Error() != null) {
      throw getter.Error();
    }
    return info;
  }
}

class innerInstrumentManager {
  constructor(context) {
    this.context = context;
  }

  GetDefault() {
    const selector = new InstrumentSelector();
    if (this.context.theDefault != null) {
      Object.assign(selector, this.context.theDefault);
    }
    return selector;
  }

  FindRegistration(info, useDefault) {
    const cache = this.context.getCache();
    let selector = info || this.GetDefault();
    let registration;
    try {
      registration = cache.find(cache.getKey(selector));
    } catch (err) {
      if (!useDefault) {
        throw err;
      }
      selector = this.GetDefault();
      registration = cache.find(cache.getKey(selector));
    }
    return registration;
  }

  ListInstruments() {
    const result = [];
    try {
      for (const registration of this.context.getCache().table.values()) {
        if (registration == null) {
          continue;
        }
        const selector = new InstrumentSelector();
        Object.assign(selector, registration.Selector);
        result.push(selector);
      }
    } catch (_err) {
      return result;
    }
    return innerStableSort(result, (left, right) =>
      left.Label < right.Label ? -1 : left.Label > right.Label ? 1 : 0,
    );
  }
}

function NewInstrumentRegistry() {
  const registry = new innerInstrumentRegistry(null);
  const manager = new innerInstrumentManager(null);
  const context = new innerInstrumentRegContext();
  context.manager = manager;
  context.registry = registry;
  manager.context = context;
  registry.context = context;
  return registry;
}

//////////////////////////////////////////////////////////////////////////////
// lib: mixer

class MixerChannelInfo {
  constructor() {
    this.Name = "";
    this.Label = "";
    this.Enabled = false;
    this.Solo = false;
    this.Mute = false;
    this.Gain = 0;
    this.Index = 0;
    this.LevelHF = innerMixerLevelSilence;
    this.LevelLF = innerMixerLevelSilence;
    this.LevelMax = innerMixerLevelSilence;
  }
}

function innerMixerNameIsBlank(name) {
  return String(name).trim() === "";
}

class innerMixerChannel {
  constructor(mixer, name, index) {
    this.mixer = mixer;
    this.info = new MixerChannelInfo();
    this.info.Name = name;
    this.info.Label = String(name);
    this.info.Enabled = true;
    this.info.Gain = 0;
    this.info.Index = index;
    this.node = null;
    this.analyser = null;
    this.closed = false;
    this.levelReady = false;
    this.levelHF = innerMixerLevelSilence;
    this.levelLF = innerMixerLevelSilence;
    this.levelMax = innerMixerLevelSilence;
    this.levelSamples = new Float32Array(0);
  }

  SetLabel(label) {
    this.info.Label = label;
  }

  Close() {
    if (this.mixer == null) {
      throw new Error("mixer channel is nil");
    }
    return this.mixer.CloseChannel(this);
  }

  GetInfo(destination) {
    const dst = destination || new MixerChannelInfo();
    Object.assign(dst, this.info);
    return dst;
  }

  GetInput() {
    return this.node;
  }

  GetOutput() {
    return this.analyser || this.node;
  }

  ResetLevelMax() {
    this.innerAdvanceLevelLocked(false);
    this.levelMax = this.levelHF;
  }

  GetLevelHF() {
    this.innerAdvanceLevelLocked(false);
    return this.levelHF;
  }

  GetLevelLF() {
    this.innerAdvanceLevelLocked(true);
    return this.levelLF;
  }

  GetLevelMax() {
    this.innerAdvanceLevelLocked(false);
    return this.levelMax;
  }

  SetIndex(index) {
    this.info.Index = index;
  }

  SetGain(gain) {
    if (this.mixer == null) {
      return;
    }
    if (!this.closed) {
      this.info.Gain = gain;
    }
    this.mixer.innerRefreshGainsLocked();
  }

  SetSolo(solo) {
    if (this.mixer == null) {
      return;
    }
    if (!this.closed) {
      this.info.Solo = Boolean(solo);
    }
    this.mixer.innerRefreshGainsLocked();
  }

  SetMute(mute) {
    if (this.mixer == null) {
      return;
    }
    if (!this.closed) {
      this.info.Mute = Boolean(mute);
    }
    this.mixer.innerRefreshGainsLocked();
  }

  Enable(enabled) {
    if (this.mixer == null) {
      return;
    }
    if (!this.closed) {
      this.info.Enabled = Boolean(enabled);
    }
    this.mixer.innerRefreshGainsLocked();
  }

  innerDisconnectLocked() {
    if (this.node != null && typeof this.node.disconnect === "function") {
      this.node.disconnect();
    }
    if (this.analyser != null && typeof this.analyser.disconnect === "function") {
      this.analyser.disconnect();
    }
    this.node = null;
    this.analyser = null;
    this.innerResetLevelLocked();
  }

  innerCloseLocked() {
    if (this.closed) {
      return;
    }
    this.closed = true;
    this.innerDisconnectLocked();
  }

  innerAdvanceLevelLocked(smoothLf) {
    const level = this.innerReadLevelLocked();
    if (!this.levelReady) {
      this.levelReady = true;
      this.levelHF = level;
      this.levelLF = level;
      this.levelMax = level;
      return;
    }
    this.levelHF = level;
    if (smoothLf) {
      const rate =
        level > this.levelLF
          ? innerMixerLevelLfAttackRate
          : innerMixerLevelLfReleaseRate;
      this.levelLF += (level - this.levelLF) * rate;
    }
    if (level > this.levelMax) {
      this.levelMax = level;
    }
  }

  innerReadLevelLocked() {
    const analyser = this.analyser;
    if (analyser == null) {
      return innerMixerLevelSilence;
    }
    const count = Number(
      analyser.fftSize !== undefined
        ? analyser.fftSize
        : typeof analyser.GetFFTSize === "function"
          ? analyser.GetFFTSize()
          : 0,
    );
    if (count <= 0) {
      return innerMixerLevelSilence;
    }
    if (this.levelSamples.length !== count) {
      this.levelSamples = new Float32Array(count);
    } else {
      this.levelSamples.fill(0);
    }
    if (typeof analyser.getFloatTimeDomainData === "function") {
      analyser.getFloatTimeDomainData(this.levelSamples);
    } else if (typeof analyser.GetFloatTimeDomainData === "function") {
      analyser.GetFloatTimeDomainData(this.levelSamples);
    } else {
      return innerMixerLevelSilence;
    }
    let peak = 0;
    for (const value of this.levelSamples) {
      const sample = Math.abs(value);
      if (Number.isNaN(sample) || !Number.isFinite(sample)) {
        continue;
      }
      peak = Math.max(peak, sample);
    }
    if (peak <= 0) {
      return innerMixerLevelSilence;
    }
    return Math.max(20 * Math.log10(peak), innerMixerLevelSilence);
  }

  innerResetLevelLocked() {
    this.levelReady = false;
    this.levelHF = innerMixerLevelSilence;
    this.levelLF = innerMixerLevelSilence;
    this.levelMax = innerMixerLevelSilence;
    this.levelSamples = new Float32Array(0);
  }
}

class innerMixer {
  constructor() {
    this.context = null;
    this.audio = null;
    this.channels = new Map();
    this.order = [];
    this.master = null;
    this.init();
  }

  init() {
    this.channels.clear();
    this.order = [];
    this.master = new innerMixerChannel(this, MixerChannelNameMaster, 0);
    this.channels.set(MixerChannelNameMaster, this.master);
    this.order.push(this.master);
  }

  ListChannelNames() {
    const names = [];
    for (const channel of this.order) {
      if (channel != null && channel.info.Name !== "") {
        names.push(channel.info.Name);
      }
    }
    return names;
  }

  CloseChannel(channel) {
    if (channel == null) {
      throw new Error("mixer channel is nil");
    }
    if (!(channel instanceof innerMixerChannel)) {
      throw new Error(`unsupported mixer channel type ${typeof channel}`);
    }
    if (channel.mixer !== this) {
      throw new Error(
        `mixer channel ${JSON.stringify(channel.info.Name)} belongs to another mixer`,
      );
    }
    if (channel === this.master) {
      throw new Error("master mixer channel cannot be closed");
    }
    const current = this.channels.get(channel.info.Name);
    if (current == null || current !== channel) {
      return undefined;
    }
    this.channels.delete(channel.info.Name);
    const index = this.order.indexOf(channel);
    if (index >= 0) {
      this.order.splice(index, 1);
    }
    channel.innerCloseLocked();
    this.innerRefreshGainsLocked();
    return undefined;
  }

  CountChannels() {
    return this.order.length;
  }

  GetChannel(name) {
    if (innerMixerNameIsBlank(name)) {
      throw new Error("mixer channel name is empty");
    }
    const channel = this.channels.get(name);
    if (channel == null) {
      throw new Error(`mixer channel ${JSON.stringify(name)} not found`);
    }
    return channel;
  }

  GetMasterChannel() {
    return this.master;
  }

  OpenChannel(name) {
    if (innerMixerNameIsBlank(name)) {
      throw new Error("mixer channel name is empty");
    }
    const existing = this.channels.get(name);
    if (existing != null) {
      return existing;
    }
    const channel = new innerMixerChannel(
      this,
      name,
      this.innerNextChannelIndexLocked(),
    );
    this.channels.set(name, channel);
    this.order.push(channel);
    this.innerBindChannelLocked(channel);
    this.innerRefreshGainsLocked();
    return channel;
  }

  Update(context) {
    let audio = null;
    if (context != null && context.EngineContext != null) {
      audio = context.EngineContext.AudioContext;
    }
    if (context != null) {
      this.context = context;
      context.Mixer = this;
    }
    if (audio == null) {
      return undefined;
    }
    if (this.master == null) {
      this.master = new innerMixerChannel(this, MixerChannelNameMaster, 0);
      this.channels.set(MixerChannelNameMaster, this.master);
      this.order.push(this.master);
    }
    if (
      this.audio == null ||
      this.master.node == null ||
      this.audio !== audio
    ) {
      for (const channel of this.order) {
        channel.innerDisconnectLocked();
      }
      this.audio = audio;
    }
    this.innerBindChannelLocked(this.master);
    for (const channel of this.order) {
      if (channel !== this.master) {
        this.innerBindChannelLocked(channel);
      }
    }
    this.innerRefreshGainsLocked();
    return undefined;
  }

  GetLifeCycle() {
    const lifeCycle = new LifeCycle();
    lifeCycle.OnInit = (context) => this.innerOnInit(context);
    lifeCycle.OnCreate = () => this.innerOnCreate();
    lifeCycle.OnStart = () => this.innerOnStart();
    return lifeCycle;
  }

  innerOnInit(context) {
    if (context == null) {
      throw new Error("application context is nil");
    }
    this.Update(context);
    return undefined;
  }

  innerOnCreate() {
    return this.innerUpdateFromContext();
  }

  innerOnStart() {
    return this.innerUpdateFromContext();
  }

  innerUpdateFromContext() {
    this.Update(this.context);
    return undefined;
  }

  innerNextChannelIndexLocked() {
    const used = new Set(this.order.map((channel) => channel.info.Index));
    for (let index = 1; ; index++) {
      if (!used.has(index)) {
        return index;
      }
    }
  }

  innerBindChannelLocked(channel) {
    if (channel == null || this.audio == null) {
      return;
    }
    if (channel.closed || channel.node != null) {
      return;
    }
    const node = this.audio.createGain();
    channel.node = node;
    if (typeof this.audio.createAnalyser === "function") {
      const analyser = this.audio.createAnalyser();
      channel.analyser = analyser;
      analyser.smoothingTimeConstant = 0;
      node.connect(analyser);
    }
    let target = null;
    if (channel === this.master) {
      target = this.audio.destination;
    } else if (this.master != null && this.master.node != null) {
      target = this.master.node;
    }
    if (channel.analyser != null) {
      if (target != null) {
        channel.analyser.connect(target);
      }
    } else if (target != null) {
      node.connect(target);
    }
  }

  innerRefreshGainsLocked() {
    const hasSolo = this.order.some(
      (channel) =>
        channel !== this.master &&
        !channel.closed &&
        Boolean(channel.info.Solo),
    );
    for (const channel of this.order) {
      if (channel.node == null || channel.node.gain == null) {
        continue;
      }
      let audible = channel.info.Enabled && !channel.info.Mute;
      if (channel !== this.master && hasSolo && !channel.info.Solo) {
        audible = false;
      }
      let value = 0;
      if (audible) {
        const gain = channel.info.Gain;
        value =
          gain && typeof gain.Rate === "function"
            ? Number(gain.Rate())
            : Math.pow(10, Number(gain) / 20);
      }
      channel.node.gain.value = value;
    }
  }
}

function NewMixer() {
  return new innerMixer();
}

//////////////////////////////////////////////////////////////////////////////
// lib: main clock

class ClockEvent {
  constructor() {
    this.Clock = null;
    this.Index = 0;
    this.Unit = ClockUnitNone;
    this.UnitLength = 0;
    this.Timeline = null;
    this.Realtime = new AbsolutePosition(0);
    this.Thistime = new AbsolutePosition(0);
    this.Preload = false;
  }
}

class ClockObserver {
  constructor() {
    this.ID = 0;
    this.Clock = null;
    this.Priority = 0;
    this.Preload = false;
    this.Unit = ClockUnitNone;
    this.Handler = null;
  }
}

class ClockObserverHolder {
  constructor() {
    this.ccid = ClockChannelIdNone;
    this.observer = null;
    this.channel = null;
  }
}

class ClockChannelHolder {
  constructor() {
    this.ccid = ClockChannelIdNone;
    this.channel = null;
    this.obs = [];
  }
}

class innerClockObserverCache {
  constructor() {
    this.channels = [];
  }

  findByUnitPre(unit, preload) {
    for (const holder of this.channels) {
      if (
        holder != null &&
        holder.channel != null &&
        holder.channel.unit === unit &&
        holder.channel.preload === preload
      ) {
        return holder;
      }
    }
    return null;
  }
}

class ClockChannel {
  constructor() {
    this.ccid = ClockChannelIdNone;
    this.interval = 0;
    this.unit = ClockUnitNone;
    this.preload = false;
    this.priority = 0;
    this.index1 = 0;
    this.index2 = 0;
    this.timeline = null;
    this.observers = [];
  }

  checkXrun(context, position) {
    const value = Number(position);
    if (Number(context.notBefore) <= value && value <= Number(context.notAfter)) {
      return undefined;
    }
    context.countXrun++;
    throw new Error("xrun");
  }

  innerTryUpdateInterval() {
    if (this.timeline == null) {
      return;
    }
    if (
      this.timeline.Type === TimelineTypeStep ||
      this.timeline.Type === TimelineTypeFrame
    ) {
      this.setInterval(this.timeline.Length);
    }
  }

  setInterval(interval) {
    const value = Math.min(Math.max(Number(interval), 0.001), 60);
    this.interval = value;
    return value;
  }

  runFastForward(context, destination) {
    if (context == null) {
      throw new Error("param(s) is nil");
    }
    const interval = Number(this.interval);
    const from = this.index1;
    const timeline = this.timeline;
    if (interval < 0.001) {
      throw new Error(`interval is too small, value=${interval}`);
    }

    const point = innerAsAbsolute(destination).Relative(timeline);
    const to = Math.trunc(point.Pos / interval);
    try {
      point.Pos = from * interval;
      point.Ref = timeline;
      this.checkXrun(context, point.Absolute());
      for (let index = from; index < to; index++) {
        point.Pos = interval * index;
        const event = new ClockEvent();
        event.Index = index;
        event.Clock = context.clock;
        event.Unit = this.unit;
        event.UnitLength = interval;
        event.Preload = this.preload;
        event.Timeline = timeline;
        event.Realtime = context.now;
        event.Thistime = point.Absolute();
        this.dispatch(event);
      }
    } finally {
      this.index1 = to;
      this.index2 = to;
    }
    return undefined;
  }

  dispatchWithHolder(event, holder) {
    if (event == null || holder == null || holder.observer == null) {
      return undefined;
    }
    const handler = holder.observer.Handler;
    if (handler == null) {
      return undefined;
    }
    return handler(event);
  }

  dispatch(event) {
    for (const holder of this.observers) {
      try {
        const result = this.dispatchWithHolder(event, holder);
        if (result instanceof Error) {
          HandleError(result);
        }
      } catch (err) {
        HandleError(err);
      }
    }
    return undefined;
  }
}

class innerClockObserverCacheLoader {
  load(context) {
    if (context == null) {
      throw new Error("innerClockContext is nil");
    }
    context.context.Logger.Debug("load (reload) clock-obs-cache");
    const cache = new innerClockObserverCache();
    this.innerLoadChannels(context, cache);
    this.innerLoadObservers(context, cache);
    this.innerSortChannels(cache);
    this.innerSortObservers(cache);
    this.innerUpdateChannels(cache);
    return cache;
  }

  innerLoadChannels(context, cache) {
    for (const channel of context.channels.values()) {
      if (channel == null) {
        continue;
      }
      const holder = new ClockChannelHolder();
      holder.ccid = channel.ccid;
      holder.channel = channel;
      holder.obs = [];
      cache.channels.push(holder);
    }
    return undefined;
  }

  innerLoadObservers(context, cache) {
    for (const observer of context.observers.values()) {
      if (observer == null) {
        continue;
      }
      const channelHolder = cache.findByUnitPre(observer.Unit, observer.Preload);
      if (channelHolder == null) {
        continue;
      }
      const holder = new ClockObserverHolder();
      holder.ccid = channelHolder.ccid;
      holder.observer = observer;
      holder.channel = channelHolder.channel;
      channelHolder.obs.push(holder);
    }
    return undefined;
  }

  innerSortChannels(cache) {
    cache.channels = innerStableSort(
      cache.channels,
      (left, right) => right.channel.priority - left.channel.priority,
    );
  }

  innerSortObservers(cache) {
    for (const holder of cache.channels) {
      holder.obs = innerStableSort(
        holder.obs,
        (left, right) => right.observer.Priority - left.observer.Priority,
      );
    }
  }

  innerUpdateChannels(cache) {
    for (const holder of cache.channels) {
      if (holder != null && holder.channel != null) {
        holder.channel.observers = holder.obs;
      }
    }
    return undefined;
  }
}

class innerClockEventDispatcher {
  constructor() {
    this.procedures = [];
  }

  dispatch(context, now) {
    const procedures = this.innerGetProcedures();
    const preload = new AbsolutePosition(
      Number(now) + Number(context.preloadLength),
    );
    context.now = now;
    context.preload = preload;
    context.notBefore = new AbsolutePosition(
      Number(now) - Number(context.bufferLength),
    );
    context.notAfter = new AbsolutePosition(Number(preload) + 0.1);
    for (const procedure of procedures) {
      const result = procedure(context);
      if (result instanceof Error) {
        throw result;
      }
    }
    return undefined;
  }

  innerDoPrepare(context) {
    context.getCache();
    return undefined;
  }

  innerDoCheck(context) {
    context.getCache();
    return undefined;
  }

  innerDoUpdateContextPositions(context) {
    const positions = context.context.EngineContext.Positions;
    const now = context.now;
    const preload = context.preload;
    const engineTimeline = context.context.EngineContext.Timelines.Engine;
    const raw = innerAsAbsolute(now).Relative(engineTimeline);
    const frameTimeline = this.innerGetFrameTimeline(context);
    const stepTimeline = this.innerGetStepTimeline(context);
    const frameIndex = frameTimeline.ToFrame(now);
    const stepCount = this.innerGetStepCount(context);
    const stepPosition = stepTimeline.ToStep(now);
    const stepIndex = stepPosition % Math.max(stepCount, 1);
    positions.Raw = raw;
    positions.Preload = preload;
    positions.Playback = now;
    positions.StepIndex = stepIndex;
    positions.StepPosition = stepPosition;
    positions.Frame = frameIndex;
    return undefined;
  }

  innerGetFrameTimeline(context) {
    const timeline = new FrameTimeline();
    timeline.Init(context.context.EngineContext.Timelines.Frame);
    return timeline;
  }

  innerGetStepTimeline(context) {
    const timeline = new StepTimeline();
    timeline.Init(context.context.EngineContext.Timelines.Step);
    return timeline;
  }

  innerGetStepCount(context) {
    return context.context.SequencerContext.Cube.Steps.Length();
  }

  innerDoDispatchToAllChannels(context) {
    const cache = context.getCache();
    for (const holder of cache.channels) {
      if (holder == null || holder.channel == null) {
        continue;
      }
      const channel = holder.channel;
      const destination = channel.preload ? context.preload : context.now;
      channel.innerTryUpdateInterval();
      channel.runFastForward(context, destination);
    }
    return undefined;
  }

  innerGetProcedures() {
    if (this.procedures.length === 0) {
      this.procedures = [
        (context) => this.innerDoCheck(context),
        (context) => this.innerDoPrepare(context),
        (context) => this.innerDoUpdateContextPositions(context),
        (context) => this.innerDoDispatchToAllChannels(context),
      ];
    }
    return this.procedures;
  }
}

class innerClockContext {
  constructor() {
    this.context = null;
    this.clock = null;
    this.timer = null;
    this.observerIdGen = 0;
    this.preloadLength = 0;
    this.bufferLength = 0;
    this.timelineForDocument = null;
    this.timelineForEngine = null;
    this.countOnTimer = 0;
    this.countXrun = 0;
    this.now = new AbsolutePosition(0);
    this.preload = new AbsolutePosition(0);
    this.notBefore = new AbsolutePosition(0);
    this.notAfter = new AbsolutePosition(0);
    this.dispatcher = new innerClockEventDispatcher();
    this.cache = null;
    this.observers = new Map();
    this.channels = new Map();
  }

  nextObserverId() {
    this.observerIdGen++;
    return this.observerIdGen;
  }

  getCache() {
    if (this.cache === null) {
      const loader = new innerClockObserverCacheLoader();
      this.cache = loader.load(this);
    }
    return this.cache;
  }
}

class innerMainClock {
  constructor() {
    this.cc = null;
  }

  AddObserver(observer) {
    if (observer == null || observer.Handler == null) {
      return null;
    }
    if (this.cc == null) {
      throw new Error("clock is not initialized");
    }
    if (observer.ID === 0) {
      observer.ID = this.cc.nextObserverId();
    }
    this.cc.observers.set(observer.ID, observer);
    this.cc.cache = null;
    return observer;
  }

  RemoveObserver(id) {
    if (this.cc == null) {
      throw new Error("clock is not initialized");
    }
    if (this.cc.observers.get(id) != null) {
      this.cc.observers.set(id, null);
      this.cc.cache = null;
    }
  }

  init(context) {
    if (context == null || this.cc != null) {
      return;
    }
    const timelines = context.EngineContext.Timelines;
    const clockContext = new innerClockContext();
    clockContext.observerIdGen = 0x123456;
    clockContext.preloadLength = 1;
    clockContext.bufferLength = 3;
    clockContext.context = context;
    clockContext.clock = this;
    clockContext.timelineForEngine = timelines.Engine;
    clockContext.timelineForDocument = timelines.Document;
    this.innerAddChannel(clockContext, ClockUnitStep, true, 4);
    this.innerAddChannel(clockContext, ClockUnitStep, false, 3);
    this.innerAddChannel(clockContext, ClockUnitFrame, true, 2);
    this.innerAddChannel(clockContext, ClockUnitFrame, false, 1);
    this.cc = clockContext;
  }

  innerAddChannel(context, unit, preload, priority) {
    const channel = new ClockChannel();
    channel.unit = unit;
    channel.preload = preload;
    channel.priority = priority;
    channel.interval = 0.5;
    const timelines = context.context.EngineContext.Timelines;
    if (unit === ClockUnitFrame) {
      channel.ccid = preload
        ? ClockChannelIdFramePreload
        : ClockChannelIdFrameNow;
      channel.timeline = timelines.Frame;
    } else if (unit === ClockUnitStep) {
      channel.ccid = preload
        ? ClockChannelIdStepPreload
        : ClockChannelIdStepNow;
      channel.timeline = timelines.Step;
    }
    context.channels.set(channel.ccid, channel);
  }

  AddListener(listener) {
    if (listener == null) {
      return [];
    }
    const result = [];
    for (const observer of listener.Listen(this) || []) {
      const added = this.AddObserver(observer);
      if (added != null) {
        result.push(added);
      }
    }
    return result;
  }

  innerFetchNow() {
    const engineContext = this.cc.context.EngineContext;
    const stopAt = engineContext.Positions.StopAt;
    if (stopAt != null) {
      return stopAt.Absolute();
    }
    const relative = new RelativePosition();
    relative.Pos = engineContext.AudioContext.currentTime;
    relative.Ref = engineContext.Timelines.Engine;
    return relative.Absolute();
  }

  innerOnInit(context) {
    this.init(context);
    context.Clock = this;
    return undefined;
  }

  innerOnTimer(_timer) {
    this.cc.countOnTimer++;
    return this.cc.dispatcher.dispatch(this.cc, this.innerFetchNow());
  }

  innerOnCreate() {
    const timer = new Timer();
    timer.Delay = 0.1;
    timer.Interval = 1 / 20;
    timer.Handler = (source) => this.innerOnTimer(source);
    this.cc.timer = timer;
    return undefined;
  }

  innerOnStart() {
    this.cc.timer.Start();
    return undefined;
  }

  innerOnStop() {
    this.cc.timer.Stop();
    return undefined;
  }

  GetLifeCycle() {
    const lifeCycle = new LifeCycle();
    lifeCycle.OnInit = (context) => this.innerOnInit(context);
    lifeCycle.OnCreate = () => this.innerOnCreate();
    lifeCycle.OnStart = () => this.innerOnStart();
    lifeCycle.OnStop = () => this.innerOnStop();
    return lifeCycle;
  }
}

function NewClock() {
  return new innerMainClock();
}

//////////////////////////////////////////////////////////////////////////////
// etc/parts

class CubeInitializer {
  constructor() {
    this.ac = null;
  }

  GetLifeCycle() {
    const lifeCycle = new LifeCycle();
    lifeCycle.OnInit = (context) => this.innerOnInit(context);
    lifeCycle.OnCreate = () => this.innerOnCreate();
    return lifeCycle;
  }

  innerOnInit(context) {
    this.ac = context;
    return undefined;
  }

  innerOnCreate() {
    const controller = this.ac.Controller;
    controller.SetBPM(90);
    controller.SetSPB(4);
    controller.SetFPS(25);
    return this.innerInitTracks();
  }

  innerInitTracks() {
    const cube = this.ac.SequencerContext.Cube;
    const instrumentManager = this.ac.InstrumentManager;
    const mixer = this.ac.Mixer;
    const selector = instrumentManager.GetDefault();
    const instrumentContext = new InstrumentContext();
    instrumentContext.Engine = this.ac.Engine;
    for (const track of cube.Buffers.TrackBuffer) {
      const holder = track.InstrumentHolder;
      const channel = mixer.OpenChannel(track.Name);
      track.MixerChannel = channel;
      holder.Channel = channel;
      holder.Context = instrumentContext;
      holder.Selector = selector;
    }
    return undefined;
  }
}

class innerModuleHolder {
  constructor() {
    this.info = new Module();
    this.context = null;
  }

  GetModule() {
    const moduleInfo = new Module();
    Object.assign(moduleInfo, this.info);
    return moduleInfo;
  }

  GetLifeCycle() {
    const lifeCycle = new LifeCycle();
    lifeCycle.OnInit = (context) => this.innerOnInit(context);
    lifeCycle.OnCreate = () => this.innerOnCreate();
    return lifeCycle;
  }

  innerOnInit(context) {
    const getter = context.Properties.Getter().Required();
    const info = new Module();
    info.Name = getter.GetString("module.libstep1.name");
    info.Version = getter.GetString("module.libstep1.version");
    info.Revision = getter.GetInt("module.libstep1.revision");
    context.Module = this;
    this.context = context;
    this.info = info;
    if (getter.Error() != null) {
      throw getter.Error();
    }
    return undefined;
  }

  innerOnCreate() {
    this.context.Logger.Info(
      "[module name:'%s' version:'%s' rev:%d]",
      this.info.Name,
      this.info.Version,
      this.info.Revision,
    );
    return undefined;
  }
}

function NewModuleHolder() {
  return new innerModuleHolder();
}

class innerLoggerInitializer {
  constructor() {
    this.context = null;
    this.logProps = false;
  }

  GetLifeCycle() {
    const lifeCycle = new LifeCycle();
    lifeCycle.OnInit = (context) => this.innerOnInit(context);
    lifeCycle.OnCreate = () => this.innerOnCreate();
    return lifeCycle;
  }

  innerOnInit(context) {
    const logger = Log();
    const getter = context.Properties.Getter().Required();
    const tag = getter.GetString("logger.tag");
    const levelString = getter.GetString("logger.level");
    const logProps = getter.GetBool("debug.log.props");
    logger.SetGate(this.innerParseLevel(levelString));
    logger.SetTag(tag);
    context.Logger = logger;
    this.context = context;
    this.logProps = logProps;
    if (getter.Error() != null) {
      throw getter.Error();
    }
    return undefined;
  }

  innerOnCreate() {
    if (this.logProps) {
      this.innerLogProps();
    }
    return undefined;
  }

  innerParseLevel(value) {
    switch (String(value).toLowerCase()) {
      case "info":
        return LogLevelInfo;
      case "debug":
        return LogLevelDebug;
      case "trace":
        return LogLevelTrace;
      case "warn":
        return LogLevelWarn;
      case "error":
        return LogLevelError;
      case "fatal":
        return LogLevelFatal;
      default:
        return LogLevelInfo;
    }
  }

  innerLogProps() {
    const properties = this.context.Properties;
    const logger = this.context.Logger;
    const names = innerStableSort(properties.Keys(), innerCompareText);
    logger.Info("properties:");
    for (const name of names) {
      logger.Info("  %s = %s", name, properties.GetValue(name));
    }
  }
}

function NewLoggerInitializer() {
  return new innerLoggerInitializer();
}

class innerVirtualInstrumentImpl {
  constructor() {
    this.ac = null;
    this.holder = null;
  }

  Dispatch(...events) {
    let holder = this.holder;
    if (this.innerNeedReload(holder)) {
      holder = this.innerReload();
      if (holder.Instrument == null) {
        throw new Error("holder.Instrument is nil");
      }
      this.holder = holder;
    }
    return holder.Instrument.Dispatch(...events);
  }

  GetOutput() {
    throw new Error(
      "unsupported: innerVirtualInstrumentImpl.GetOutput() method",
    );
  }

  init(context) {
    this.ac = context;
    context.EngineContext.Instrument = this;
    return undefined;
  }

  innerOnInit(context) {
    return this.init(context);
  }

  innerGetCurrentTrack() {
    return this.ac.SequencerContext.Cube.GetCurrentTrack();
  }

  innerReload() {
    const track = this.innerGetCurrentTrack();
    const holder = track.InstrumentHolder;
    if (holder.Instrument == null) {
      holder.Load();
    }
    return holder;
  }

  innerNeedReload(holder) {
    return holder == null || holder.Instrument == null;
  }

  GetLifeCycle() {
    const lifeCycle = new LifeCycle();
    lifeCycle.OnInit = (context) => this.innerOnInit(context);
    return lifeCycle;
  }
}

function CreateVirtualInstrument() {
  return new innerVirtualInstrumentImpl();
}

//////////////////////////////////////////////////////////////////////////////
// etc/parts: eight-bit tone instrument

const the8BitsPresetNoise = "noise";
const the8BitsPresetSawtooth = "sawtooth";
const the8BitsPresetSine = "sine";
const the8BitsPresetSquare = "square";
const the8BitsPresetTriangle = "triangle";

class The8BitsInstrumentProvider {
  ListRegistrations() {
    const name = "the8bits";
    const factory = new inner8BitsInstrumentFactory();
    factory.provider = this;
    const make = (preset) => {
      const registration = new InstrumentRegistration();
      registration.Selector.Name = name;
      registration.Selector.Preset = preset;
      registration.Selector.Label = `${name}(${preset})`;
      registration.Factory = factory;
      registration.Provider = this;
      return registration;
    };
    return [
      make(the8BitsPresetNoise),
      make(the8BitsPresetSawtooth),
      make(the8BitsPresetSine),
      make(the8BitsPresetSquare),
      make(the8BitsPresetTriangle),
    ];
  }
}

class inner8BitsInstrumentFactory {
  constructor() {
    this.provider = null;
  }

  CreateInstrument(params) {
    if (params == null) {
      throw new Error("InstrumentParams is nil");
    }
    const instrument = new inner8BitsInstrumentImpl();
    const holder = new InstrumentHolder();
    holder.Instrument = instrument;
    holder.Factory = this;
    holder.Provider = this.provider;
    holder.Selector = params.Selector;
    holder.Context = params.Context;
    holder.Channel = params.Channel;
    holder.OnLoad = (value) => instrument.onload(value);
    holder.OnUnload = (value) => instrument.onunload(value);
    instrument.oscType = this.innerGetOscillatorType(params.Selector.Preset);
    if (params.Context == null || params.Context.Engine == null) {
      throw new Error("instrument context or engine is nil");
    }
    instrument.init(params.Context.Engine.GetEngineContext());
    return holder;
  }

  innerGetOscillatorType(preset) {
    switch (preset) {
      case the8BitsPresetNoise:
        return OscillatorTypeCustom;
      case the8BitsPresetSawtooth:
        return OscillatorTypeSawtooth;
      case the8BitsPresetSine:
        return OscillatorTypeSine;
      case the8BitsPresetSquare:
        return OscillatorTypeSquare;
      case the8BitsPresetTriangle:
        return OscillatorTypeTriangle;
      default:
        return OscillatorTypeSawtooth;
    }
  }
}

class inner8BitsInstrumentNoteHolder {
  constructor() {
    this.gain = null;
    this.osc = null;
    this.audio = null;
  }

  init(instrument, note) {
    const audio = instrument.audio;
    const pitch = innerGetPitchInfo(note.Number);
    const velocity = Number(note.Velocity) / 100;
    const oscillator = audio.createOscillator();
    const gain = audio.createGain();
    if (instrument.oscType === OscillatorTypeCustom) {
      try {
        oscillator.type = OscillatorTypeCustom;
      } catch (_ignored) {
        if (
          typeof audio.createPeriodicWave === "function" &&
          typeof oscillator.setPeriodicWave === "function"
        ) {
          oscillator.setPeriodicWave(
            audio.createPeriodicWave(
              new Float32Array([0, 1]),
              new Float32Array([0, 0]),
            ),
          );
        }
      }
    } else {
      oscillator.type = instrument.oscType;
    }
    oscillator.frequency.value = pitch.Frequency;
    oscillator.detune.value = 0;
    gain.gain.value = velocity;
    oscillator.connect(gain);
    gain.connect(instrument.out);
    this.gain = gain;
    this.osc = oscillator;
    this.audio = audio;
    return undefined;
  }

  start() {
    this.osc.start(this.audio.currentTime);
  }

  stop() {
    try {
      this.osc.stop(this.audio.currentTime);
    } catch (_ignored) {
      // An already stopped native OscillatorNode is harmless to the caller.
    }
  }

  preload(timeOn, timeOff) {
    this.osc.start(timeOn);
    this.osc.stop(timeOff);
  }
}

class inner8BitsInstrumentImpl {
  constructor() {
    this.context = null;
    this.out = null;
    this.audio = null;
    this.oscType = OscillatorTypeSawtooth;
    this.keys = new Array(128).fill(null);
  }

  Dispatch(...events) {
    for (const event of events) {
      this.innerHandleEvent(event);
    }
    return undefined;
  }

  innerHandleEventNoteOnOff(event, on) {
    if (event == null) {
      return undefined;
    }
    const note = on ? event.NoteOn : event.NoteOff;
    if (note == null) {
      return undefined;
    }
    const key = Number(note.Number);
    if (key < 0 || key >= this.keys.length) {
      throw new Error(`bad midi-key-number: ${key}`);
    }
    let holder = null;
    if (on) {
      holder = new inner8BitsInstrumentNoteHolder();
      holder.init(this, note);
    }
    const older = this.keys[key];
    this.keys[key] = holder;
    if (older != null) {
      older.stop();
    }
    if (holder != null) {
      holder.start();
    }
    return undefined;
  }

  innerHandleEventNotePre(event) {
    const note = event.NotePre;
    if (note == null) {
      return undefined;
    }
    const engine = this.context.Engine;
    const timeOn = engine.ToRawSeconds(note.TimeOn);
    const timeOff = engine.ToRawSeconds(note.TimeOff);
    const holder = new inner8BitsInstrumentNoteHolder();
    holder.init(this, note);
    holder.preload(timeOn, timeOff);
    return undefined;
  }

  innerHandleEvent(event) {
    switch (event.Type) {
      case MidiEventTypeNoteOn:
        return this.innerHandleEventNoteOnOff(event, true);
      case MidiEventTypeNoteOff:
        return this.innerHandleEventNoteOnOff(event, false);
      case MidiEventTypeNotePreload:
        return this.innerHandleEventNotePre(event);
      default:
        return undefined;
    }
  }

  GetOutput() {
    return this.out;
  }

  init(engineContext) {
    const audio = engineContext.AudioContext;
    const output = audio.createGain();
    output.gain.value = 0.5;
    this.out = output;
    this.audio = audio;
    this.context = engineContext;
    return undefined;
  }

  onload(holder) {
    const source = this.out;
    const target = holder.Channel == null ? null : holder.Channel.GetInput();
    if (source != null && target != null) {
      source.connect(target);
    }
    return undefined;
  }

  onunload(_holder) {
    if (this.out != null) {
      this.out.disconnect();
    }
    return undefined;
  }
}

//////////////////////////////////////////////////////////////////////////////
// etc/step1lite2 configuration

class innerDefaultConfig {
  Configure(configuration) {
    if (configuration.Driver == null) {
      configuration.Driver = NewNativeAudioDriver();
    }
    const properties = configuration.Properties;
    properties.SetValue("config.default.done", "yes");
    properties.SetValue("cube.banks.capacity", "8");
    properties.SetValue("cube.banks.length", "4");
    properties.SetValue("cube.steps.capacity", "32");
    properties.SetValue("cube.steps.length", "16");
    properties.SetValue("cube.tracks.capacity", "12");
    properties.SetValue("cube.tracks.length", "6");
    properties.SetValue("debug.enabled", "1");
    properties.SetValue("debug.log.props", "1");
    properties.SetValue("instrument.default.name", "the8bits");
    properties.SetValue("instrument.default.preset", "triangle");
    properties.SetValue("instrument.default.label", "the8bits_triangle");
    properties.SetValue("logger.level", "info");
    properties.SetValue("logger.tag", "lite2");
    properties.SetValue("server.web.host", "localhost");
    properties.SetValue("server.web.port", "9853");
    properties.SetValue("server.web.enabled", "1");
    properties.SetValue("stopper.wait-loop.enabled", "0");

    configuration.Parts.push(
      new DefaultAppRunner(),
      new DefaultEngine(),
      new DefaultEventDispatcher(),
      new DefaultSequencer(),
      new DefaultSession(),
      NewMixer(),
      NewClock(),
      NewTransport(),
      NewInstrumentRegistry(),
      NewMVC(),
      NewSequencerTrigger(),
      NewStopper(),
      CreateVirtualInstrument(),
      NewModuleHolder(),
      NewLoggerInitializer(),
      new CubeInitializer(),
      new The8BitsInstrumentProvider(),
    );
  }
}

class innerFinalConfig {
  Configure(configuration) {
    configuration.Properties.SetValue("config.final.done", "yes");
  }
}

function UseDefaultConfig(configuration) {
  const registration = new ConfiguratorRegistration();
  registration.Name = "default_config";
  registration.Description = "";
  registration.Order = ConfiguratorOrderDefault;
  registration.Configurator = new innerDefaultConfig();
  configuration.Configurators.push(registration);
}

function UseCliConfig(_configuration) {}

function UseFinalConfig(configuration) {
  const registration = new ConfiguratorRegistration();
  registration.Name = "final_config";
  registration.Description = "";
  registration.Order = ConfiguratorOrderFinal;
  registration.Configurator = new innerFinalConfig();
  configuration.Configurators.push(registration);
}

//////////////////////////////////////////////////////////////////////////////
// app and lite2 root

class Step1Lite2App {
  constructor() {
    this.config = null;
  }

  Configure() {
    return this.innerGetConfig();
  }

  innerGetConfig() {
    if (this.config == null) {
      this.config = this.innerLoadConfig();
    }
    return this.config;
  }

  innerInitConfig(configuration) {
    configuration.ApplicationContextFactory = NewApplicationContextFactory();
    configuration.Configurators = [];
    configuration.Parts = [];
    configuration.Properties = new Properties();
  }

  innerLoadConfig() {
    const configuration = new Configuration();
    this.innerInitConfig(configuration);
    UseDefaultConfig(configuration);
    UseFinalConfig(configuration);
    UseCliConfig(configuration);
    return configuration;
  }

  Create() {
    const configuration = this.Configure();
    const factory = configuration.ApplicationContextFactory;
    const context = factory.CreateApplicationContext(configuration);
    return new Runtime(context);
  }

  Run() {
    return this.Create().Run();
  }
}

class Runtime {
  constructor(context) {
    this.context = context;
  }

  GetApplicationContext() {
    return this.context;
  }

  Run() {
    return this.context.Runner.Run(this.context);
  }
}

class innerLibConfigurator {
  Configure(configuration) {
    const properties = configuration.Properties || new Properties();
    configuration.Properties = properties;
    const info = GetModule();
    properties.SetValue("module.libstep1.name", info.Name);
    properties.SetValue("module.libstep1.version", info.Version);
    properties.SetValue("module.libstep1.revision", String(info.Revision));
  }
}

class innerLib {
  NewApp() {
    const app = new Step1Lite2App();
    const configuration = app.Configure();
    const registration = new ConfiguratorRegistration();
    registration.Name = "LibConfigurator";
    registration.Description = "Configurator of LibLite2";
    registration.Order = ConfiguratorOrderLib;
    registration.Configurator = new innerLibConfigurator();
    configuration.Configurators.push(registration);
    return app;
  }

  GetModule() {
    return GetModule();
  }
}

function GetLib() {
  return new innerLib();
}

function GetModule() {
  const moduleInfo = new Module();
  moduleInfo.Name = theModuleName;
  moduleInfo.Version = theModuleVersion;
  moduleInfo.Revision = theModuleRevision;
  return moduleInfo;
}

//////////////////////////////////////////////////////////////////////////////
// public contracts and package-style exports

class Life {}
class LifeManager {}
class ActionController {}
class ActionEventHandler {}
class View {}
class Controller {}
class EventDispatcher {}
class EventListener {}
class Instrument {}
class InstrumentLoader {}
class InstrumentFactory {}
class InstrumentProvider {}
class InstrumentManager {}
class InstrumentRegistry {}
class PartProvider {}
class PartRegistry {}
class PartManager {}
class Mixer {}
class MixerChannel {}
class Session {}
class Sequencer {}
class Engine {}
class Transport {}
class Stopper {}
class ApplicationRunner {}
class CellManager {}
class ModuleHolder {}
class MidiEventType {}

const core = Object.freeze({
  Module,
  ModuleHolder,
  Properties,
  PropertyGetter: innerPropertyGetter,
  Timer,
  TimePoint,
  TimeLength,
  FrameIndex,
  StepPosition,
  Timeline,
  AbsolutePosition,
  RelativePosition,
  HandleError,
  TimelineTypeMin,
  TimelineTypeRoot,
  TimelineTypeDocument,
  TimelineTypeEngine,
  TimelineTypeLoop,
  TimelineTypeFrame,
  TimelineTypeClip,
  TimelineTypeTransport,
  TimelineTypeStep,
  TimelineTypeBar,
  TimelineTypeBeat,
  TimelineTypeMax,
  Seconds: Number,
  BPM: Number,
  FPS: Number,
  StepsPerBeat: Number,
  Tempo: Object,
  PitchNumber,
  MidiNoteNumber: PitchNumber,
  MidiNoteVelocity: Number,
  Logger,
  LevelDB: Number,
  GainDB,
  GainPercent,
  GainRate,
  MidiChannelNum: Number,
  LogLevelTrace,
  LogLevelDebug,
  LogLevelInfo,
  LogLevelWarn,
  LogLevelError,
  LogLevelFatal,
});

const webaudioapi = Object.freeze({
  NativeAudioContextFactory,
  NativeAudioDriver,
  NewNativeAudioDriver,
  Seconds: Number,
  SampleRate: Number,
  SampleCount: Number,
  SampleValue: Number,
  AudioContextState: String,
  OscillatorType: String,
  BiquadFilterType: String,
  PanningModelType: String,
  DistanceModelType: String,
  OverSampleType: String,
  AudioProcessHandler: Function,
  BaseAudioContext,
  AudioContext,
  AudioParam,
  AudioNode,
  AudioScheduledSourceNode,
  OscillatorNode: OscillatorNodeDecl,
  GainNode: GainNodeDecl,
  AudioDestinationNode,
  AudioBuffer,
  AudioBufferSourceNode,
  BiquadFilterNode: BiquadFilterNodeDecl,
  IIRFilterNode: IirFilterNode,
  DelayNode: DelayNodeDecl,
  DynamicsCompressorNode: DynamicsCompressorNodeDecl,
  AnalyserNode: AnalyserNodeDecl,
  PannerNode: PannerNodeDecl,
  ChannelSplitterNode: ChannelSplitterNodeDecl,
  ChannelMergerNode: ChannelMergerNodeDecl,
  ConstantSourceNode: ConstantSourceNodeDecl,
  WaveShaperNode: WaveShaperNodeDecl,
  PeriodicWave,
  AudioProcessingEvent,
  ScriptProcessorNode: ScriptProcessorNodeDecl,
  Driver,
  AudioContextFactory,
  AudioContextStateSuspended,
  AudioContextStateRunning,
  AudioContextStateClosed,
  OscillatorTypeSine,
  OscillatorTypeSquare,
  OscillatorTypeSawtooth,
  OscillatorTypeTriangle,
  OscillatorTypeCustom,
  BiquadFilterTypeLowpass,
  BiquadFilterTypeHighpass,
  BiquadFilterTypeBandpass,
  BiquadFilterTypeLowshelf,
  BiquadFilterTypeHighshelf,
  BiquadFilterTypePeaking,
  BiquadFilterTypeNotch,
  BiquadFilterTypeAllpass,
  PanningModelTypeEqualPower,
  PanningModelTypeHRTF,
  DistanceModelTypeLinear,
  DistanceModelTypeInverse,
  DistanceModelTypeExponential,
  OverSampleTypeNone,
  OverSampleType2x,
  OverSampleType4x,
});

const lib = Object.freeze({
  Configuration,
  ConfiguratorRegistration,
  ConfiguratorOrderNone,
  ConfiguratorOrderDefault,
  ConfiguratorOrderLib,
  ConfiguratorOrderCli,
  ConfiguratorOrderFinal,
  WebServerConfig,
  Configurator: Object,
  LifeCycle,
  Life,
  LifeManager,
  Driver,
  AudioContextFactory,
  AudioContext,
  AbsolutePosition,
  RelativePosition,
  Timer,
  Seconds: Number,
  TimeLength,
  TimePoint,
  GainDB,
  GainPercent,
  GainRate,
  LevelDB: Number,
  NewLifeManager,
  ApplicationContext,
  ApplicationContextFactory: innerApplicationContextFactory,
  NewApplicationContextFactory,
  PartInfo,
  PartName: String,
  PartClass: String,
  PartID: Number,
  PartProvider,
  PartRegistry,
  PartManager,
  NewPartManager,
  ApplicationRunner,
  DefaultAppRunner,
  Event,
  EventName: String,
  EventType: Number,
  EventID: Number,
  EventCallbackID: Number,
  EventTypeMin,
  EventTypeOnAddTrack,
  EventTypeOnRemoveTrack,
  EventTypeOnChangeBank,
  EventTypeMax,
  EventCallback,
  EventDispatcher,
  EventListener,
  DefaultEventDispatcher,
  MidiEventType,
  MidiEventTypeNone,
  MidiEventTypeNoteOn,
  MidiEventTypeNoteOff,
  MidiEventTypeNotePreload,
  MidiEventTypeCc,
  MetNone,
  MetNoteOn,
  MetNoteOff,
  MetNotePreload,
  MetCc,
  MidiEvent,
  MidiNote,
  MidiNotePre,
  MidiCC,
  Action,
  ActionEvent,
  ActionContext,
  ActionController,
  ActionEventHandler,
  DefaultActionController,
  View,
  Controller,
  MVC,
  NewMVC,
  SessionContext,
  Session,
  DefaultSession,
  SequencerContext,
  Sequencer,
  DefaultSequencer,
  Stopper,
  NewStopper,
  Timeline,
  Positions,
  Timelines,
  EngineContext,
  Engine,
  DefaultEngine,
  TransportContext,
  Transport,
  NewTransport,
  StepTimeline,
  FrameTimeline,
  CubeConfig,
  Cube,
  CubeBuffers,
  BankIndex: Number,
  Bank,
  BankArray,
  BankSlice,
  StepIndex: Number,
  StepCount: Number,
  Step,
  StepArray,
  StepSlice,
  StepPosition,
  TrackIndex: Number,
  TrackName: String,
  FrameIndex,
  Track,
  TrackArray,
  TrackSlice,
  CellName: String,
  Cell: SimpleCell,
  SimpleCell,
  ComplexCell,
  CellCoordinate,
  CellManager,
  NewCellManager,
  InstrumentSelector,
  InstrumentContext,
  InstrumentParams,
  Instrument,
  InstrumentLoader,
  InstrumentFactory,
  InstrumentProvider,
  InstrumentRegistration,
  InstrumentManager,
  InstrumentRegistry,
  DefaultInstrumentLoader,
  InstrumentHolder,
  NewInstrumentRegistry,
  MixerChannelName: String,
  MixerChannelNameMaster,
  MixerChannelInfo,
  Mixer,
  MixerChannel,
  NewMixer,
  ClockEvent,
  Clock: innerMainClock,
  ClockListener: Object,
  ClockUnit: Number,
  ClockObserverID: Number,
  ClockChannelID: Number,
  ClockEventHandlerFunc: Function,
  ClockObserver,
  ClockObserverHolder,
  ClockChannelHolder,
  ClockChannel,
  NewClock,
  ClockUnitNone,
  ClockUnitStep,
  ClockUnitFrame,
  ClockChannelIdNone,
  ClockChannelIdFrameNow,
  ClockChannelIdFramePreload,
  ClockChannelIdStepNow,
  ClockChannelIdStepPreload,
  ActionName: String,
});

const parts = Object.freeze({
  CubeInitializer,
  NewModuleHolder,
  NewLoggerInitializer,
  CreateVirtualInstrument,
  The8BitsInstrumentProvider,
});

const step1lite2 = Object.freeze({
  UseDefaultConfig,
  UseCliConfig,
  UseFinalConfig,
});

const app = Object.freeze({
  Configuration,
  Step1Lite2App,
  Application: Step1Lite2App,
  Runtime,
});

const common = Object.freeze({
  Log,
  Logger,
  LogLevel0,
  LogLevelMin,
  LogLevelTrace,
  LogLevelDebug,
  LogLevelInfo,
  LogLevelWarn,
  LogLevelError,
  LogLevelFatal,
  LogLevelMax,
  GainPercent,
  GainDB,
  GainRate,
  PitchInfo,
  GetPitchInfo: innerGetPitchInfo,
  Seconds: Number,
  BPM: Number,
  Tempo: Object,
  PitchNumber,
  MidiNoteNumber: PitchNumber,
  MidiNoteVelocity: Number,
});

const lite2 = Object.freeze({
  GetLib,
  GetModule,
  App: Step1Lite2App,
  Module,
  Step1Lite2App,
  Runtime,
  Configuration,
  Properties,
  NewNativeAudioDriver,
  core,
  common,
  webaudioapi,
  lib,
  parts,
  step1lite2,
  app,
});

export {
  GetLib,
  GetModule,
  Step1Lite2App as App,
  Module,
  Step1Lite2App,
  Runtime,
  Configuration,
  Properties,
  NewNativeAudioDriver,
  core,
  common,
  webaudioapi,
  lib,
  parts,
  step1lite2,
  app,
};

export default lite2;
