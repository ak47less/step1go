# STEP1 Lite2 REST API（草案）

本文档定义 Web 前端与 STEP1 Lite2 后端之间的 HTTP/JSON 接口约定，接口范围来自当前
`lib` 中的引擎、走带、状态、Cube（bank/step/track/cell）、调音台（Mixer）和 MIDI
相关能力，以及为轨道选择乐器。

> 实现状态：`ui/restful` 已按本文提供基于标准库 `net/http` 的 HTTP 服务，服务器
> 由 `WebServerConfig` 控制启用、主机和端口。引擎与走带命令最终由
> `Controller` 的后端实现执行；第 7 节的 Mixer 路由由 `ui/restful` 中的
> Mixer 适配器处理。第 6.5 节的轨道乐器选择接口由 `View` 和 `Controller`
> 提供目录查询与运行时替换。

## 1. 通用约定

### 1.1 基础信息

| 项目 | 约定 |
| --- | --- |
| Base URL | `http://localhost:8080/api/v1` |
| 数据格式 | 请求和响应实体均为 JSON 对象，编码为 UTF-8 |
| 请求头 | 写操作使用 `Content-Type: application/json` |
| 资源标识 | bank、step、track 使用从 `0` 开始的整数索引；Mixer 通道使用名称 |
| 乐器标识 | 使用 `name` 和 `preset` 共同定位注册表中的乐器 |
| 时间单位 | 秒，使用 JSON 数字；允许小数 |
| 认证 | 草案暂不定义认证；如需远程访问，应在部署层增加认证和访问控制 |

不带请求体的操作也应发送空对象：

```json
{}
```

### 1.2 路径与状态码

- `GET` 用于读取资源，不应改变引擎状态。
- `POST` 用于执行不可自然映射为资源替换的操作，例如启动引擎或开始播放。
- `PATCH` 用于部分更新资源。
- `PUT` 用于完整设置可替换的状态，例如设置走带位置。
- 成功读取返回 `200 OK`；成功执行命令返回 `200 OK`；成功删除且没有响应体时返回
  `204 No Content`。
- 参数错误返回 `400 Bad Request`；资源不存在返回 `404 Not Found`；当前状态不允许
  该操作返回 `409 Conflict`；音频驱动或引擎不可用返回 `503 Service Unavailable`。

### 1.3 错误响应

所有非 `2xx` 响应使用统一结构：

```json
{
  "error": {
    "code": "INVALID_PARAMETER",
    "message": "position must be greater than or equal to 0",
    "details": {
      "field": "position"
    }
  }
}
```

`code` 是供程序判断的稳定字符串，`message` 供展示或日志使用，`details` 可以省略。

## 2. 接口总览

| 方法 | 路径 | 功能 |
| --- | --- | --- |
| `GET` | `/health` | 检查 HTTP 服务是否可用 |
| `GET` | `/status` | 查询引擎、走带和音频上下文状态 |
| `GET` | `/engine` | 查询引擎状态 |
| `POST` | `/engine/start` | 启动引擎 |
| `POST` | `/engine/stop` | 停止引擎 |
| `POST` | `/engine/restart` | 重启引擎 |
| `GET` | `/transport` | 查询走带状态和当前位置 |
| `GET` | `/transport/positions` | 查询当前各种位置信息 |
| `POST` | `/transport/play` | 开始播放 |
| `POST` | `/transport/record` | 开始录制 |
| `POST` | `/transport/pause` | 暂停 |
| `POST` | `/transport/resume` | 从暂停状态恢复 |
| `POST` | `/transport/stop` | 停止播放或录制 |
| `PUT` | `/transport/position` | 设置播放位置 |
| `GET` | `/cube` | 查询 Cube 的规模和当前时间线信息 |
| `GET` | `/banks` | 列出 bank |
| `GET` | `/banks/{bankIndex}` | 查询单个 bank |
| `PATCH` | `/banks/{bankIndex}` | 更新 bank 的显示信息 |
| `GET` | `/steps` | 列出 step |
| `GET` | `/steps/{stepIndex}` | 查询单个 step |
| `GET` | `/tracks` | 列出 track |
| `GET` | `/tracks/{trackIndex}` | 查询单个 track |
| `PATCH` | `/tracks/{trackIndex}` | 更新 track 的混音和显示参数 |
| `GET` | `/instruments` | 列出可选择的乐器 |
| `GET` | `/tracks/{trackIndex}/instrument` | 查询指定轨道当前选择的乐器 |
| `PUT` | `/tracks/{trackIndex}/instrument` | 为指定轨道选择或替换乐器 |
| `GET` | `/cells` | 列出或筛选 cell |
| `GET` | `/cells/{cellName}` | 按名称查询 cell |
| `PATCH` | `/cells/{cellName}` | 设置或清除 cell 的 MIDI note |
| `GET` | `/mixer` | 查询调音台及所有通道的当前状态和电平 |
| `GET` | `/mixer/channels` | 列出调音台通道 |
| `POST` | `/mixer/channels` | 打开或获取命名通道 |
| `GET` | `/mixer/channels/{channelName}` | 查询单个调音台通道 |
| `PATCH` | `/mixer/channels/{channelName}` | 更新通道的启用、独奏、静音和增益 |
| `DELETE` | `/mixer/channels/{channelName}` | 关闭非主通道 |
| `GET` | `/mixer/channels/{channelName}/levels` | 查询单通道实时电平 |
| `POST` | `/mixer/channels/{channelName}/levels/reset-max` | 重置单通道峰值保持 |
| `POST` | `/midi/events` | 批量发送 MIDI 事件到后端 |
| `POST` | `/actions` | 批量执行兼容 action |

## 3. 服务状态

### 3.1 健康检查

`GET /health`

```json
{
  "ok": true,
  "version": "0.0.6"
}
```

### 3.2 状态查询

`GET /status`

可选查询参数：

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| `keys` | string | 逗号分隔的状态键；省略或为空时返回全部状态 |

示例：

```http
GET /api/v1/status?keys=engine.started,transport.playing
```

```json
{
  "status": {
    "engine.started": 1,
    "transport.playing": 0
  }
}
```

可用状态键：

| 状态键 | 值 | 说明 |
| --- | --- | --- |
| `engine.starting` | `0/1` | 是否正在启动 |
| `engine.started` | `0/1` | 是否已经启动 |
| `engine.stopping` | `0/1` | 是否正在停止 |
| `engine.stopped` | `0/1` | 是否已经停止 |
| `audio.state` | string | 音频上下文状态，例如 `running`、`suspended` |
| `transport.playing` | `0/1` | 是否正在播放 |
| `transport.paused` | `0/1` | 是否处于暂停状态 |
| `transport.recording` | `0/1` | 是否正在录制 |
| `transport.position` | number | 当前播放位置，单位为秒 |

客户端应按 JSON 数字解析 `0/1`。只请求部分键时，响应只包含实际存在的键；未知键
不返回，调用方应根据缺失项或接口返回的错误决定是否降级。

## 4. 引擎控制

### 4.1 查询引擎

`GET /engine`

```json
{
  "state": "started",
  "starting": false,
  "started": true,
  "stopping": false,
  "stopped": false,
  "audio": {
    "state": "running"
  }
}
```

`state` 的取值为 `stopped`、`starting`、`started`、`stopping` 之一。

### 4.2 启动引擎

`POST /engine/start`

请求体可以为空对象。重复启动已启动的引擎返回 `409 Conflict`。

```json
{}
```

响应返回新的引擎对象，结构同 `GET /engine`。

### 4.3 停止引擎

`POST /engine/stop`

请求体可以为空对象。该操作会先停止走带，再释放音频资源。

```json
{}
```

### 4.4 重启引擎

`POST /engine/restart`

请求体可以为空对象。服务按“停止（如正在运行）→ 启动”的顺序执行；走带位置恢复
到 `0`，播放、暂停和录制状态清零。

```json
{}
```

## 5. 走带控制

### 5.1 查询走带

`GET /transport`

```json
{
  "state": "playing",
  "playing": true,
  "paused": false,
  "recording": false,
  "position": 12.5,
  "timeline": "@document"
}
```

`state` 的取值为 `stopped`、`playing`、`recording`、`paused` 之一。

### 5.2 查询各种位置信息

`GET /transport/positions`

查询引擎当前维护的各类位置信息。该接口只读取状态，不改变播放位置或走带状态。
与 `GET /transport` 使用面向走带控制的相对位置不同，本接口同时返回绝对位置、
相对位置、选择范围以及 frame/step 等派生位置信息。

```json
{
  "playback": 12.5,
  "preload": 13.5,
  "selectionBegin": 4,
  "selectionEnd": 8,
  "raw": {
    "position": 2.5,
    "timeline": "@engine"
  },
  "stopAt": {
    "position": 12.5,
    "timeline": "@document"
  },
  "frame": 250,
  "stepIndex": 4,
  "stepPosition": 20
}
```

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `playback` | number | 当前实时播放位置，绝对时间，单位为秒 |
| `preload` | number | 当前预加载位置，绝对时间，单位为秒 |
| `selectionBegin` | number | 当前选择范围的起始位置，绝对时间，单位为秒 |
| `selectionEnd` | number | 当前选择范围的结束位置，绝对时间，单位为秒 |
| `raw` | object \| null | 引擎原始相对位置；不可用时为 `null` |
| `raw.position` | number | 相对于 `raw.timeline` 的位置，单位为秒 |
| `raw.timeline` | string | 原始位置所属时间线，通常为 `@engine` |
| `stopAt` | object \| null | 暂停或停止时保留的目标位置；未设置时为 `null` |
| `stopAt.position` | number | 相对于 `stopAt.timeline` 的位置，单位为秒 |
| `stopAt.timeline` | string | 目标位置所属时间线，通常为 `@document` |
| `frame` | integer | 当前所在 frame 的索引 |
| `stepIndex` | integer | 当前所在 step 的索引 |
| `stepPosition` | integer | 当前在整个 step 时间线上的累计位置 |

响应是一次位置状态查询，其中各字段可能随播放推进而变化。调用方不应假设不同字段
分别来自不同时间点；需要严格一致的位置快照时，应在后端同一采样周期内生成响应。
引擎或位置上下文尚未初始化时返回 `503 Service Unavailable`。

### 5.3 播放

`POST /transport/play`

从当前位置开始播放。引擎未启动时返回 `409 Conflict`。请求体可以为空对象。

### 5.4 录制

`POST /transport/record`

从当前位置开始录制。录制状态同时包含走带推进；引擎未启动时返回 `409 Conflict`。
请求体可以为空对象。

### 5.5 暂停

`POST /transport/pause`

仅在播放或录制时有效，保留当前位置。其他状态返回 `409 Conflict`。请求体可以为空
对象。

### 5.6 恢复

`POST /transport/resume`

从暂停状态继续原来的播放或录制。非暂停状态返回 `409 Conflict`。请求体可以为空
对象。

### 5.7 停止

`POST /transport/stop`

停止播放和录制，走带位置保持不变。请求体可以为空对象。

### 5.8 设置播放位置

`PUT /transport/position`

```json
{
  "position": 12.5,
  "timeline": "@document"
}
```

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `position` | number | 是 | 相对于 `timeline` 的位置，单位为秒，必须大于等于 `0` |
| `timeline` | string | 否 | 时间线名称，默认 `@document` |

成功响应返回新的走带对象，结构同 `GET /transport`。位置超出文档长度或时间线不存在
时返回 `422 Unprocessable Entity`。

## 6. Cube 与轨道

Cube 由 `bank × step × track` 组成。当前配置中的可用长度为 4 个 bank、16 个 step
和 6 个 track；容量分别为 8、32 和 12。容量在启动时固定，本版 API 不提供创建或
删除 bank、step、track 的接口。

### 6.1 查询 Cube

`GET /cube`

```json
{
  "banks": {
    "length": 4,
    "capacity": 8
  },
  "steps": {
    "length": 16,
    "capacity": 32
  },
  "tracks": {
    "length": 6,
    "capacity": 12
  },
  "timelines": {
    "document": "@document",
    "transport": "@transport",
    "step": "@step",
    "frame": "@frame"
  }
}
```

### 6.2 Bank

`GET /banks`

```json
{
  "items": [
    {
      "index": 0,
      "label": "bank_0",
      "description": ""
    }
  ]
}
```

`GET /banks/{bankIndex}` 返回单个 bank 对象。

`PATCH /banks/{bankIndex}` 更新显示信息：

```json
{
  "label": "Verse",
  "description": "First verse"
}
```

至少提供一个字段。成功响应返回更新后的 bank 对象。

### 6.3 Step

`GET /steps` 返回当前可用的 step：

```json
{
  "items": [
    {
      "index": 0
    },
    {
      "index": 1
    }
  ]
}
```

`GET /steps/{stepIndex}` 返回单个 step。当前模型没有可修改的 step 字段。

### 6.4 Track

`GET /tracks`

```json
{
  "items": [
    {
      "index": 0,
      "name": "",
      "label": "track_0",
      "description": "",
      "order": 0,
      "enabled": false,
      "solo": false,
      "mute": false,
      "gainDb": 0,
      "channel": 0
    }
  ]
}
```

`GET /tracks/{trackIndex}` 返回单个 track 对象。

`PATCH /tracks/{trackIndex}` 支持以下字段的部分更新：

| 字段 | 类型 | 约束 |
| --- | --- | --- |
| `name` | string | 内部名称 |
| `label` | string | 界面显示名称 |
| `description` | string | 描述 |
| `order` | integer | 显示顺序 |
| `enabled` | boolean | 是否参与处理 |
| `solo` | boolean | 是否独奏 |
| `mute` | boolean | 是否静音 |
| `gainDb` | number | 增益，单位为 dB |
| `channel` | integer | MIDI 通道；`-1` 表示 omni |

示例：

```json
{
  "label": "Bass",
  "enabled": true,
  "gainDb": -6
}
```

成功响应返回更新后的完整 track 对象。字段类型错误返回 `400 Bad Request`，track
索引越界返回 `404 Not Found`。

### 6.5 轨道乐器

轨道乐器通过独立子资源管理。乐器目录是全局的，每个 track 引用其中的一个注册项；
不同名称或预设的注册项视为不同乐器。客户端应使用 `name` 和 `preset` 共同定位乐器，
响应中的 `label` 是服务端提供的展示名称。

#### 6.5.1 查询可用乐器

`GET /instruments`

```json
{
  "items": [
    {
      "name": "the8bits",
      "label": "the8bits(noise)",
      "preset": "noise"
    },
    {
      "name": "the8bits",
      "label": "the8bits(sawtooth)",
      "preset": "sawtooth"
    },
    {
      "name": "the8bits",
      "label": "the8bits(sine)",
      "preset": "sine"
    },
    {
      "name": "the8bits",
      "label": "the8bits(square)",
      "preset": "square"
    },
    {
      "name": "the8bits",
      "label": "the8bits(triangle)",
      "preset": "triangle"
    }
  ]
}
```

乐器对象字段：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `name` | string | 乐器名称，例如 `the8bits` |
| `preset` | string | 同一乐器下的预设或变体，例如 `triangle` |
| `label` | string | 展示名称，只用于界面显示 |

响应按 `label` 排序。客户端不应根据数组位置识别乐器，也不应依赖 `name` 或 `preset`
的大小写归一化规则。

#### 6.5.2 查询轨道当前乐器

`GET /tracks/{trackIndex}/instrument`

```json
{
  "name": "the8bits",
  "label": "the8bits(triangle)",
  "preset": "triangle"
}
```

返回指定轨道当前选择的标准乐器对象。`trackIndex` 不存在时返回 `404 Not Found`。
轨道尚未设置乐器时，服务端使用配置项 `instrument.default.name` 和
`instrument.default.preset` 指定的默认乐器。

#### 6.5.3 选择轨道乐器

`PUT /tracks/{trackIndex}/instrument`

```json
{
  "name": "the8bits",
  "preset": "triangle"
}
```

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `name` | string | 是 | 从 `GET /instruments` 获取的乐器名称 |
| `preset` | string | 是 | 从 `GET /instruments` 获取的预设 |

成功时返回该轨道更新后的标准乐器对象，结构同
`GET /tracks/{trackIndex}/instrument`，HTTP 状态码为 `200 OK`。该操作只替换
`trackIndex` 对应轨道的乐器，不影响其他轨道、Cube 数据或 Mixer 状态。

错误约定：

| 状态码 | 错误码 | 场景 |
| --- | --- | --- |
| `400 Bad Request` | `INVALID_PARAMETER` | 请求体缺少 `name` 或 `preset`，或字段类型错误 |
| `404 Not Found` | `NOT_FOUND` | `trackIndex` 不存在 |
| `422 Unprocessable Entity` | `INSTRUMENT_NOT_FOUND` | `name` 和 `preset` 未匹配任何注册乐器 |
| `503 Service Unavailable` | `INSTRUMENT_LOAD_FAILED` | 乐器已匹配，但无法创建或加载其运行实例 |

选择成功后应保留轨道的 `name`、Mixer 通道、MIDI 通道及 Cube cell 数据；乐器替换失败
时不得改变该轨道原先选择的乐器。

### 6.6 Cell

cell 的默认名称格式为 `b{bankIndex}_s{stepIndex}_t{trackIndex}`，例如
`b0_s3_t2`。

`GET /cells`

可选筛选参数：

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| `bankIndex` | integer | bank 索引 |
| `stepIndex` | integer | step 索引 |
| `trackIndex` | integer | track 索引 |

```http
GET /api/v1/cells?bankIndex=0&stepIndex=3
```

```json
{
  "items": [
    {
      "name": "b0_s3_t0",
      "bankIndex": 0,
      "stepIndex": 3,
      "trackIndex": 0,
      "note": null
    },
    {
      "name": "b0_s3_t1",
      "bankIndex": 0,
      "stepIndex": 3,
      "trackIndex": 1,
      "note": {
        "number": 60,
        "velocity": 100
      }
    }
  ]
}
```

`GET /cells/{cellName}` 返回单个 cell：

```json
{
  "name": "b0_s3_t2",
  "bankIndex": 0,
  "stepIndex": 3,
  "trackIndex": 2,
  "note": {
    "number": 60,
    "velocity": 100
  }
}
```

`note` 为 `null` 表示该 cell 尚未设置音符；非空时是 MIDI note 对象：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `number` | integer | MIDI 音高编号，范围为 `0..127` |
| `velocity` | integer | MIDI 力度，范围为 `0..127` |

`PATCH /cells/{cellName}` 用于设置或清除 `cell.note`：

```json
{
  "note": {
    "number": 60,
    "velocity": 100
  }
}
```

`note` 字段必须提供；`number` 和 `velocity` 均为必填整数，缺失或超出范围时返回
`400 Bad Request`。提交 note 对象会整体替换当前值。传 `null` 可清除 note：

```json
{
  "note": null
}
```

成功响应返回更新后的完整 cell 对象，结构同 `GET /cells/{cellName}`；cell 名称不存在
时返回 `404 Not Found`。当前接口仅支持编辑 `note`，不接受其他 cell 内容字段。

## 7. 调音台（Mixer）

Mixer 使用名称管理通道。`master` 是固定的主通道名称，始终存在且不能被关闭；其他
通道由客户端通过 `POST /mixer/channels` 打开。通道名称区分大小写，出现在路径中时
必须进行 URL 编码，且当前路径参数不支持包含 `/` 的名称。

通道的电平由音频图在读取时采样，单位为 dB。`hfDb` 是当前快速电平，`lfDb` 是经过
平滑后的慢速电平，`maxDb` 是从上次重置以来保持的最高电平。静音、关闭或未启用的
通道会逐渐回落到静音电平；当前实现使用 `-100` 表示静音。需要连续监看时，客户端
应以固定间隔轮询，建议间隔为 `16..50 ms`。

### 7.1 查询调音台

`GET /mixer`

返回调音台规模和所有通道的当前状态及电平。`channelCount` 包含主通道。

```json
{
  "channelCount": 3,
  "masterChannel": "master",
  "channels": [
    {
      "name": "master",
      "label": "master",
      "index": 0,
      "enabled": true,
      "solo": false,
      "mute": false,
      "gainDb": 0,
      "levels": {
        "hfDb": -12.3,
        "lfDb": -18.1,
        "maxDb": -6.2
      }
    },
    {
      "name": "track-0",
      "label": "track-0",
      "index": 1,
      "enabled": true,
      "solo": false,
      "mute": false,
      "gainDb": -6,
      "levels": {
        "hfDb": -100,
        "lfDb": -100,
        "maxDb": -100
      }
    },
    {
      "name": "track-1",
      "label": "track-1",
      "index": 2,
      "enabled": true,
      "solo": true,
      "mute": false,
      "gainDb": 0,
      "levels": {
        "hfDb": -9.5,
        "lfDb": -14.7,
        "maxDb": -4.8
      }
    }
  ]
}
```

通道对象字段：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `name` | string | 通道的稳定名称，用于所有单项接口 |
| `label` | string | 界面显示名称；当前由通道名称初始化，只读 |
| `index` | integer | 通道索引；主通道为 `0` |
| `enabled` | boolean | 是否启用通道处理 |
| `solo` | boolean | 是否独奏；任一非主通道独奏时，未独奏通道静音 |
| `mute` | boolean | 是否静音 |
| `gainDb` | number | 配置增益，单位为 dB；`0` 表示不衰减 |
| `levels` | object | 当前电平，字段定义见 7.7 |

`solo`、`mute` 和 `enabled` 会叠加形成实际输出增益，但不会修改返回的 `gainDb`。
主通道的 `solo` 字段不会触发其他通道的独奏隔离。

### 7.2 列出通道

`GET /mixer/channels`

```json
{
  "items": [
    {
      "name": "master",
      "label": "master",
      "index": 0,
      "enabled": true,
      "solo": false,
      "mute": false,
      "gainDb": 0,
      "levels": {
        "hfDb": -12.3,
        "lfDb": -18.1,
        "maxDb": -6.2
      }
    }
  ]
}
```

`items` 包含主通道。列表顺序为通道打开顺序，主通道始终位于第一项。

### 7.3 打开或获取通道

`POST /mixer/channels`

```json
{
  "name": "track-0"
}
```

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `name` | string | 是 | 非空通道名称 |

新建的通道默认启用、非独奏、非静音，增益为 `0 dB`，并分配当前最小的可用非负索引。
操作是幂等的：名称已经存在时返回原通道，不会创建重复项。对已存在的主通道执行该
操作同样返回主通道。

成功响应返回完整通道对象，结构同 7.1 中的 `channels[]` 元素。名称为空或请求体
包含未知字段时返回 `400 Bad Request`；Mixer 不可用时返回
`503 Service Unavailable`。

### 7.4 查询单个通道

`GET /mixer/channels/{channelName}`

成功响应返回完整通道对象，结构同 7.1 中的 `channels[]` 元素。通道不存在时返回
`404 Not Found`。

```http
GET /api/v1/mixer/channels/track-0
```

### 7.5 控制通道

`PATCH /mixer/channels/{channelName}`

对通道控制参数进行部分更新，至少提供一个字段：

```json
{
  "enabled": true,
  "solo": false,
  "mute": false,
  "gainDb": -6
}
```

| 字段 | 类型 | 约束 |
| --- | --- | --- |
| `enabled` | boolean | 是否启用通道 |
| `solo` | boolean | 是否独奏 |
| `mute` | boolean | 是否静音 |
| `gainDb` | number | 有限数值，单位为 dB |
| `index` | integer | 非负通道索引 |

省略的字段保持不变。成功响应返回更新后的完整通道对象。请求体为空、没有可更新字段、
字段类型错误或数值非法时返回 `400 Bad Request`；通道不存在时返回 `404 Not Found`。
主通道可以修改 `enabled`、`mute`、`gainDb` 和 `index`。

### 7.6 关闭通道

`DELETE /mixer/channels/{channelName}`

关闭非主通道并断开该通道的音频连接。关闭后该名称可重新打开，新通道使用默认控制值
和新的电平状态。

成功返回 `204 No Content`。通道不存在或已经关闭时同样返回 `204 No Content`；
尝试关闭 `master` 返回 `409 Conflict`。

### 7.7 查询通道电平

`GET /mixer/channels/{channelName}/levels`

```json
{
  "name": "track-0",
  "index": 1,
  "levels": {
    "hfDb": -12.3,
    "lfDb": -18.1,
    "maxDb": -6.2
  }
}
```

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `hfDb` | number | 最新快速电平，单位 dB |
| `lfDb` | number | 指数平滑后的慢速电平，单位 dB |
| `maxDb` | number | 自上次重置以来保持的最高电平，单位 dB |

每次读取会更新快速电平、慢速电平和峰值保持状态。通道没有分析节点或音频尚未初始化
时，各电平返回 `-100`。通道不存在时返回 `404 Not Found`。

### 7.8 重置峰值保持

`POST /mixer/channels/{channelName}/levels/reset-max`

请求体可以为空对象：

```json
{}
```

将 `maxDb` 重置为当前采样电平，随后继续跟踪新的峰值。成功响应返回更新后的电平
对象，结构同 7.7。通道不存在时返回 `404 Not Found`。

## 8. MIDI 事件接口

### 8.1 批量发送 MIDI 事件

`POST /midi/events`

批量发送 MIDI 事件到当前引擎的输入乐器。请求中的事件按数组顺序处理；负的
`time` 表示立即触发，非负 `time` 表示在时间轴上的绝对时刻触发，单位为秒。
建议使用 `-1` 表示立即触发。

```json
{
  "events": [
    {
      "type": "note_on",
      "time": -1,
      "channel": 0,
      "note": {
        "number": 60,
        "velocity": 100
      }
    },
    {
      "type": "note_off",
      "time": 0.5,
      "channel": 0,
      "note": {
        "number": 60,
        "velocity": 0
      }
    },
    {
      "type": "cc",
      "time": -1,
      "channel": 1,
      "cc": {
        "key": 74,
        "value": 127
      }
    }
  ]
}
```

请求字段：

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `events` | array | 是 | 事件数组，至少包含一个事件 |
| `events[].type` | string | 是 | `note_on`、`note_off` 或 `cc` |
| `events[].time` | number | 否 | 触发时刻，单位为秒；省略或为负数时立即触发 |
| `events[].channel` | integer | 是 | MIDI 通道，范围为 `0..15` |
| `events[].note` | object | 条件必填 | `note_on` 和 `note_off` 事件必须提供 |
| `events[].cc` | object | 条件必填 | `cc` 事件必须提供 |

`note` 对象：

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `number` | integer | 是 | MIDI 音高编号，范围为 `0..127` |
| `velocity` | integer | 是 | MIDI 力度，范围为 `0..127` |

`cc` 对象：

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `key` | integer | 是 | MIDI 控制器编号，范围为 `0..127` |
| `value` | integer | 是 | 控制器值，范围为 `0..127` |

每个事件只能提供与其 `type` 对应的数据：`note_on` 和 `note_off` 提供 `note`，
`cc` 提供 `cc`。事件缺少必要数据、字段类型错误、数值越界或包含未知字段时返回
`400 Bad Request`。

服务会先校验整批请求，校验通过后再按顺序交给乐器。引擎未启动或当前状态不允许
接收 MIDI 事件时返回 `409 Conflict`；乐器不可用返回 `503 Service Unavailable`；
乐器拒绝事件返回 `422 Unprocessable Entity`，错误码为 `MIDI_DISPATCH_FAILED`。

成功响应：

```json
{
  "accepted": 3,
  "results": [
    {
      "index": 0,
      "type": "note_on",
      "ok": true
    },
    {
      "index": 1,
      "type": "note_off",
      "ok": true
    },
    {
      "index": 2,
      "type": "cc",
      "ok": true
    }
  ]
}
```

`accepted` 为成功提交给乐器的事件数量；`results` 与请求中的 `events` 一一对应。
调用方可以一次发送成对的 `note_on`/`note_off`，但服务不会自动生成 `note_off`
事件，也不会在批次结束后停止音符。

## 9. 批量 Action 接口（兼容协议）

批量 action 沿用现有的 `actions` 数组和 action 名称，适合前端在一次交互中同时执行
多个操作和状态查询。本草案补充统一的 `results` 字段，并保留顶层 `status` 对象。

### 9.1 请求

`POST /actions`

```json
{
  "actions": [
    {
      "name": "start_engine",
      "params": {}
    },
    {
      "name": "status",
      "params": {
        "all": false,
        "keys": [
          "engine.started",
          "transport.playing"
        ]
      }
    }
  ]
}
```

`actions` 按数组顺序串行执行。遇到第一个失败后不再执行后续 action；已完成 action
不会回滚。批量请求体结构错误返回 `400 Bad Request`。

为兼容旧版文档，`status` action 仍允许把 `all` 和 `keys` 直接放在 action 对象上；
该写法与放在 `params` 中完全等价，新客户端应优先使用 `params`：

```json
{
  "name": "status",
  "all": false,
  "keys": [
    "engine.started"
  ]
}
```

### 9.2 Action 表

| `name` | `params` | 功能 |
| --- | --- | --- |
| `start_engine` | `{}` | 启动引擎 |
| `stop_engine` | `{}` | 停止引擎 |
| `restart_engine` | `{}` | 重启引擎 |
| `play` | `{}` | 开始播放 |
| `record` | `{}` | 开始录制 |
| `pause` | `{}` | 暂停 |
| `resume` | `{}` | 从暂停恢复 |
| `stop` | `{}` | 停止播放或录制 |
| `seek` | `{"position": number, "timeline": string}` | 设置播放位置 |
| `status` | `{"all": boolean, "keys": string[]}` | 查询状态 |

示例 seek action：

```json
{
  "name": "seek",
  "params": {
    "position": 12.5,
    "timeline": "@document"
  }
}
```

### 9.3 响应

```json
{
  "results": [
    {
      "index": 0,
      "name": "start_engine",
      "ok": true
    },
    {
      "index": 1,
      "name": "status",
      "ok": true
    }
  ],
  "status": {
    "engine.started": 1,
    "transport.playing": 0
  }
}
```

`status` 仅在请求中包含 `status` action 时返回。action 执行失败时，响应使用对应的
HTTP 状态码，并在 `results` 末尾包含失败项：

```json
{
  "error": {
    "code": "INVALID_STATE",
    "message": "engine must be started before playing"
  },
  "results": [
    {
      "index": 0,
      "name": "start_engine",
      "ok": true
    },
    {
      "index": 1,
      "name": "play",
      "ok": false,
      "error": {
        "code": "INVALID_STATE",
        "message": "engine must be started before playing"
      }
    }
  ]
}
```

## 10. 请求示例

启动引擎并开始播放：

```bash
curl -X POST http://localhost:8080/api/v1/engine/start \
  -H 'Content-Type: application/json' \
  -d '{}'

curl -X POST http://localhost:8080/api/v1/transport/play \
  -H 'Content-Type: application/json' \
  -d '{}'
```

查询状态：

```bash
curl 'http://localhost:8080/api/v1/status?keys=engine.started,transport.playing'
```

查询各种位置信息：

```bash
curl http://localhost:8080/api/v1/transport/positions
```

更新轨道：

```bash
curl -X PATCH http://localhost:8080/api/v1/tracks/0 \
  -H 'Content-Type: application/json' \
  -d '{"label":"Bass","enabled":true,"gainDb":-6}'
```

查询可用乐器，并为轨道 0 选择三角波预设：

```bash
curl http://localhost:8080/api/v1/instruments

curl -X PUT http://localhost:8080/api/v1/tracks/0/instrument \
  -H 'Content-Type: application/json' \
  -d '{"name":"the8bits","preset":"triangle"}'
```

查询调音台并控制通道：

```bash
curl http://localhost:8080/api/v1/mixer

curl -X POST http://localhost:8080/api/v1/mixer/channels \
  -H 'Content-Type: application/json' \
  -d '{"name":"track-0"}'

curl -X PATCH http://localhost:8080/api/v1/mixer/channels/track-0 \
  -H 'Content-Type: application/json' \
  -d '{"enabled":true,"mute":false,"solo":false,"gainDb":-6}'
```

轮询通道电平并重置峰值：

```bash
curl http://localhost:8080/api/v1/mixer/channels/track-0/levels

curl -X POST \
  http://localhost:8080/api/v1/mixer/channels/track-0/levels/reset-max \
  -H 'Content-Type: application/json' \
  -d '{}'
```

设置 cell 的 MIDI note：

```bash
curl -X PATCH http://localhost:8080/api/v1/cells/b0_s3_t2 \
  -H 'Content-Type: application/json' \
  -d '{"note":{"number":60,"velocity":100}}'
```

批量发送 MIDI 事件：

```bash
curl -X POST http://localhost:8080/api/v1/midi/events \
  -H 'Content-Type: application/json' \
  -d '{
    "events": [
      {
        "type": "note_on",
        "time": -1,
        "channel": 0,
        "note": {"number": 60, "velocity": 100}
      },
      {
        "type": "note_off",
        "time": -1,
        "channel": 0,
        "note": {"number": 60, "velocity": 0}
      }
    ]
  }'
```

## 11. 后续扩展

以下能力已有底层抽象，但当前实现尚未完整提供，建议作为后续 API 版本补充：

- 为 track 卸载乐器，以及细调乐器的运行时参数。
- cell 的 CC 和事件时间读写。
- 工程文件、配置和会话的导入导出。
- 基于 WebSocket 或 Server-Sent Events 的状态及 Mixer 电平推送，避免前端频繁轮询
  `/status` 和 `/mixer`。
