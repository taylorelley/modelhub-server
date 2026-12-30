# Realtime sessions (`/v1/realtime`)

The AIGateway exposes two speech-to-text entry points:

| Use case | Endpoint | Transport |
|---|---|---|
| Transcribe a complete audio file | `POST /v1/audio/transcriptions` | HTTP multipart |
| Transcribe while recording (partial + final results) | `GET /v1/realtime?intent=transcription` | WebSocket |
| Speech-to-speech conversation | `GET /v1/realtime` | WebSocket |

Streaming ASR uses a **separate path** because streaming input is a different
transport, not a different flag on the upload endpoint. `stream=true` on
`/v1/audio/transcriptions` only streams the result of an already uploaded file;
it cannot return partial text while the user is still speaking. This split
matches OpenAI (`/v1/realtime?intent=transcription`), Azure OpenAI GA
(`session.type=transcription`), and LiteLLM
(`/v1/realtime?intent=transcription`).

## Connect

```http
GET /v1/realtime?intent=transcription&model=<gateway-model-id>
Upgrade: websocket
Authorization: Bearer <MODELHUB_API_KEY>
```

- `model` is required: the gateway resolves and authorizes the model before the
  WebSocket upgrade. The upstream model name is substituted automatically.
- `intent=transcription` selects a transcription session. Omit it for a
  speech-to-speech session.
- Authentication, balance, quota, rate limits and model scope are enforced by
  the same pipeline as every other inference route. An unauthorized or
  unaffordable request returns a normal HTTP error before the upgrade.

## Session flow

The client speaks the OpenAI Realtime transcription shape; the gateway forwards
it with the upstream model name filled in. Flat fields (`input_audio_format`,
`sample_rate`, `turn_detection`) are also accepted and used for metering.

```jsonc
// 1. client → gateway: configure the session (GA transcription shape)
{"type":"session.update","session":{
  "type":"transcription",
  "audio":{"input":{
    "format":{"type":"audio/pcm","rate":24000},
    "transcription":{"model":"<gateway-model-id>","language":"en"},
    "turn_detection":{"type":"server_vad",            // recommended for live captions
      "threshold":0.2,"silence_duration_ms":800}
  }}
}}

// 2. client → gateway: append base64 PCM chunks continuously while recording
{"type":"input_audio_buffer.append","audio":"<base64-pcm>"}

// 3. gateway → client: partial results arrive while the user is still speaking
{"type":"conversation.item.input_audio_transcription.delta",
 "item_id":"item_1","content_index":0,"delta":"Hello"}

// 4. gateway → client: the upstream VAD commits the segment at silence
{"type":"input_audio_buffer.committed","item_id":"item_1"}

// 5. gateway → client: final result for the segment
{"type":"conversation.item.input_audio_transcription.completed",
 "item_id":"item_1","content_index":0,"transcript":"Hello world"}

// 6. end the session (upstreams that support it)
{"type":"session.finish"}
// → {"type":"session.finished"}
```

`item_id` correlates every partial delta with its final transcript. Clients
should append deltas and replace the segment text with `transcript` when the
completed event arrives; the final per segment is delivered exactly once.

### Trigger modes

- **VAD (recommended for live captions)**: configure `turn_detection` with
  `server_vad`. The upstream emits partial deltas during speech, then
  `input_audio_buffer.speech_started/stopped` and `input_audio_buffer.committed`
  at the segment boundary. Keep sending audio (including trailing silence) so
  the VAD can detect the end of speech; the final `completed` follows the
  commit.
- **Manual (push-to-talk)**: set `turn_detection` to `null` and send
  `input_audio_buffer.commit` at the end of each segment. The
  transcript follows the commit.

The gateway forwards both modes to the upstream unchanged; result timing is the
upstream's behavior. Use VAD when the UI must show interim text while the user
is still speaking.

Events such as `input_audio_buffer.speech_started` / `speech_stopped` /
`committed` and `conversation.item.created` are forwarded unchanged.

## Event contract

| Direction | Event | Meaning |
|---|---|---|
| client → upstream | `session.update` | Audio format, language, VAD / manual mode |
| client → upstream | `input_audio_buffer.append` | Base64 audio chunk |
| client → upstream | `input_audio_buffer.commit` | Close the current segment (manual mode) |
| client → upstream | `session.finish` | Flush and end the session (if supported) |
| upstream → client | `session.created` / `session.updated` | Session accepted / config applied |
| upstream → client | `conversation.item.input_audio_transcription.delta` | Incremental partial text |
| upstream → client | `conversation.item.input_audio_transcription.completed` | Final segment transcript |
| upstream → client | `conversation.item.input_audio_transcription.failed` | Segment failed; the session stays open |
| upstream → client | `input_audio_buffer.*` | VAD and commit notifications |
| upstream → client | `session.finished` | Session ended after `session.finish` |
| upstream → client | `error` | Upstream or gateway error event |

### Upstream dialects

The client always speaks the OpenAI Realtime transcription dialect. The gateway
normalizes upstream differences:

- **OpenAI / Azure OpenAI**: the session model is moved from `?model=` into
  `session.update` (`audio.input.transcription.model` or
  `input_audio_transcription.model`) and `?intent=transcription` is sent.
  OpenAI-native deltas and item IDs pass through untouched.
- **Other realtime upstreams**: `?model=` and `?intent=transcription` are sent
  as-is and events pass through untouched.

## Audio formats

- **Encoding**: PCM 16-bit little-endian (mono). `opus` and G.711 (`pcmu`,
  `pcma`) are accepted for metering purposes but the upstream model decides
  whether it can decode them.
- **Sample rate**: 24000 Hz is the OpenAI default; other models may
  need another rate. Send `session.update` with the rate you actually send;
  the gateway uses it for duration metering.
- **Channels**: mono (1).
- **Languages**: determined by the model. Pass
  `input_audio_transcription.language` (`en`, `fr`, ...) when a hint helps.
- **Chunk size**: 50–200 ms per append (e.g. 3200 bytes of PCM16 at 16 kHz for
  100 ms) keeps latency and per-message overhead low. The
  gateway's WebSocket read limit is 16 MB per event.

The gateway only meters `input_audio_buffer.append` payloads; it never decodes
or re-encodes the audio.

## Metering

A transcription session is billed as multimodal audio usage:

- `Duration` is derived from the appended PCM byte count and the sample rate
  the upstream **confirmed** with `session.updated` (wall-clock duration for
  compressed formats). A rejected `session.update` does not change the rate
  used for later audio. G.711 formats default to their fixed 8 kHz rate.
- `CompletionRC = 1` per session and `CompletionDesc` carries the concatenated
  final transcripts, matching `POST /v1/audio/transcriptions`.
- If the upstream reports token usage on
  `conversation.item.input_audio_transcription.completed`, those token counts
  are used for statistics; per-segment usage is summed.

Usage is recorded once, after both WebSocket directions have stopped.

## Ending, timeouts and errors

- **Normal end (VAD mode)**: send `session.finish` and wait for the final
  `conversation.item.input_audio_transcription.completed` (if a segment is still
  in progress) followed by `session.finished`, then close the connection.
  `input_audio_buffer.commit` is disabled in VAD mode; do not send it. Closing
  without `session.finish` may discard the in-progress
  segment.
- **Normal end (manual mode)**: send `input_audio_buffer.commit` for the last
  segment, wait for `conversation.item.input_audio_transcription.completed`,
  then send `session.finish` (if supported) and wait for `session.finished` before
  closing.
- **Timeouts**: the gateway pings the client every 30 s and the upstream every
  10 s, so idle intermediaries do not drop the session. The upstream's session
  limit applies (OpenAI: 60 minutes).
- **Dial failure**: the gateway sends `{"type":"error","error":{"type":"api_error",...}}`
  and closes the socket. The gateway log keeps the upstream HTTP status and its
  structured error code (for example `status 401, code InvalidApiKey`); the
  upstream response body is never copied into logs.
- **Post-handshake upstream failure**: if the upstream drops before the session
  ends normally, the upgraded connection is reported as 502 in the request log
  and `aigateway_metrics_events` instead of a successful session.
- **Plan rejection** (unknown model, insufficient balance, model scope, etc.)
  is returned as an ordinary HTTP JSON error before the upgrade.
- **No streaming upstream**: a model whose upstream does not declare the
  `realtime` API format is rejected during planning; deploy a realtime ASR
  model (the OpenAI realtime protocol) instead.
