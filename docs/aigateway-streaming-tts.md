# AI Gateway: streaming text to speech

The gateway uses the OpenAI Create Speech API (`POST /v1/audio/speech`) as its single entry point and reuses gateway authentication and model IDs.
Streaming and non-streaming requests share the same path. Only the request parameters decide the form of the response.

## 1. Response forms

| Mode | Request | Response | End signal |
|---|---|---|---|
| Non-streaming (default) | No `stream_format` or `stream` | Complete audio body; `Content-Type` is the audio encoding | End of the HTTP body |
| Raw audio stream | `stream_format: "audio"` | Chunked audio bytes, e.g. `audio/wav` or `audio/pcm` | End of the HTTP body |
| SSE event stream | `stream_format: "sse"` or `stream: true` | `text/event-stream` with `speech.audio.*` events | `speech.audio.done` or `speech.audio.error` |

`stream: true` is an alias for older clients and vendors, equivalent to `stream_format: "sse"`.
To play audio while it is being generated, prefer OpenAI's standard `stream_format`.

## 2. Request parameters

| Parameter | Required | Description |
|---|---|---|
| `model` | Yes | Gateway model ID |
| `input` | Yes | Text to synthesise |
| `voice` | No | Name of a preset voice (string), or a reference to a custom voice: `{"id":"<custom-voice-id>"}` |
| `response_format` | No | `mp3`, `opus`, `aac`, `flac`, `wav` or `pcm`; the model decides the default |
| `speed` | No | Speaking speed, from `0.25` to `4.0` |
| `instructions` | No | Emotion or style instruction, such as "read in a calm tone"; whether it has an effect depends on the model |
| `stream_format` | No | `audio` or `sse` |
| `stream` | No | Compatibility alias; `true` is equivalent to `stream_format: "sse"` |

Model-specific parameters (such as `task_type`, `language`, `sample_rate`, `ref_audio` and `ref_text`) are passed to the upstream unchanged.
The gateway only validates parameters with a fixed OpenAI meaning. A `response_format` or `stream_format` not listed above,
a `speed` out of range, or an invalid `voice` returns `400 invalid_request_error` straight away and is not forwarded to the upstream.

The model decides which preset voices exist: `GET /v1/audio/voices?model=<model-id>`.
The business layer creates and manages custom voices through `/v1/audio/voices` (POST/PUT/DELETE). Refer to them in a synthesis request with
`{"id":"<custom-voice-id>"}` or with the voice name returned by the upstream.

## 3. Examples

Non-streaming:

```bash
curl -sS https://<gateway>/v1/audio/speech \
  -H "Authorization: Bearer $MODELHUB_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"model":"<tts-model>","input":"Hello, what would you like to talk about today?","voice":"<preset-voice>","response_format":"mp3"}' \
  -o reply.mp3
```

Raw audio stream (plays while generating):

```bash
curl -sS https://<gateway>/v1/audio/speech \
  -H "Authorization: Bearer $MODELHUB_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"model":"<tts-model>","input":"...","voice":{"id":"<custom-voice-id>"},"response_format":"pcm","stream_format":"audio"}' \
  | ffplay -f s16le -ar 24000 -ac 1 -
```

SSE event stream:

```bash
curl -sS -N https://<gateway>/v1/audio/speech \
  -H "Authorization: Bearer $MODELHUB_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"model":"<tts-model>","input":"...","voice":"<preset-voice>","response_format":"pcm","stream_format":"sse"}'
```

## 4. SSE event contract

```
event: speech.audio.delta
data: {"type":"speech.audio.delta","audio":"<base64>","response_format":"pcm"}

event: speech.audio.done
data: {"type":"speech.audio.done","duration":1.23,"usage":{"input_tokens":8,"output_tokens":42,"total_tokens":50}}

event: speech.audio.error
data: {"type":"speech.audio.error","error":{"message":"...","type":"server_error","code":500}}
```

- Audio chunks are base64-encoded in the `audio` field. Joined in order of arrival, they form the complete audio.
- `speech.audio.done` signals a normal end and may include `duration` (seconds) and `usage`.
- `speech.audio.error` means that generation failed part-way. Chunks received so far may be incomplete and should be discarded.

## 5. Errors and cancellation

- Errors before the response headers are sent (authentication, unknown model, invalid parameters, content safety) return standard OpenAI error JSON and the matching HTTP status code.
- In SSE mode the gateway passes on any `speech.audio.error` sent by the upstream. If the connection closes before a terminating event, the client should treat the synthesis as incomplete.
- When the client disconnects, the gateway cancels the HTTP request to the upstream and ends the response. When the upstream stops generating depends on how it implements cancellation.

## 6. Vendor compatibility

| Capability | OpenAI | vLLM-Omni | ElevenLabs |
|---|---|---|---|
| Non-streaming HTTP | `POST /v1/audio/speech` | Same | Single HTTP request |
| Raw audio stream | `stream_format:"audio"` | `stream_format:"audio"` (needs `pcm` or `wav`) | `/stream`, chunked |
| SSE event stream | `stream_format:"sse"` | `stream_format:"sse"` or `stream:true` | — |
| Incremental text input | Not supported | Not yet supported | Bidirectional WebSocket |
| End signal | `speech.audio.done` | `speech.audio.done` | Body EOF or WebSocket end event |

Incremental text input (speaking before the LLM has finished its reply) is not part of the OpenAI HTTP protocol: `/v1/audio/speech`
accepts only the whole `input` with both OpenAI and vLLM-Omni. If you need it, use the upstream vendor's bidirectional WebSocket session
(such as ElevenLabs `/v1/text-to-speech/{voice_id}/stream-input`). The gateway does not change its message format.

## 7. Billing

- SSE: the gateway takes `usage` and the audio duration from `speech.audio.done`. Without `usage`, it records usage based on the input text.
- Audio responses: the gateway reads `X-Audio-Duration-Seconds` first and also accepts the older `Audio-Duration-Seconds`. The headers of a raw audio stream may not include a duration.
- SKUs billed by the second need a valid positive duration. Input text usage is not converted into audio duration.
