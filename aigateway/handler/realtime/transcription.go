package realtime

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/taylorelley/modelhub-server/aigateway/types"
)

const (
	// IntentTranscription selects a transcription-only realtime session, the
	// OpenAI Realtime API's ?intent=transcription mode.  The session streams
	// input audio and receives transcript events instead of assistant audio.
	IntentTranscription = "transcription"

	// TaskTranscription is the high-level task type recorded for realtime
	// transcription sessions.  Like Task, it is deliberately absent from the
	// capacity-admission task list: long-lived WebSocket sessions do not fit
	// the per-request TPM reservation model.
	TaskTranscription = "realtime-asr"

	// Client event types used for metering and dialect detection.
	clientEventSessionUpdate    = "session.update"
	clientEventInputAudioAppend = "input_audio_buffer.append"

	// Server event types normalized for the client.
	serverEventTranscriptionDelta  = "conversation.item.input_audio_transcription.delta"
	serverEventTranscriptionDone   = "conversation.item.input_audio_transcription.completed"
	serverEventTranscriptionFailed = "conversation.item.input_audio_transcription.failed"
	serverEventSessionUpdated      = "session.updated"
	serverEventError               = "error"
)

// transcriptionDialect captures the upstream-specific differences the gateway
// normalizes for transcription sessions.  The client always speaks the OpenAI
// Realtime transcription protocol; the dialect describes what the upstream
// expects and emits.
type transcriptionDialect struct {
	name string
	// dropModelQuery removes ?model= from the upstream WebSocket URL.  OpenAI
	// treats ?model= as conversation-session selection and rejects
	// transcription sessions that carry it; the model is injected into
	// session.update instead.
	dropModelQuery bool
	// sendIntent appends ?intent=transcription to the upstream URL.
	sendIntent bool
	// defaultSampleRate is assumed when the client's session.update omits one.
	// It only affects duration metering; audio is forwarded untouched.
	defaultSampleRate int
}

var (
	openAITranscriptionDialect = transcriptionDialect{
		name:              "openai",
		dropModelQuery:    true,
		sendIntent:        true,
		defaultSampleRate: 24000,
	}
	genericTranscriptionDialect = transcriptionDialect{
		name:              "generic",
		sendIntent:        true,
		defaultSampleRate: 24000,
	}
)

// resolveTranscriptionDialect picks the dialect from the resolved upstream.
// Provider is authoritative; the host fallback covers configs that leave
// provider empty.  Unknown upstreams get the generic dialect, which keeps both
// ?model= and ?intent= on the upstream URL and passes server events through.
func resolveTranscriptionDialect(mt *types.ModelTarget) transcriptionDialect {
	provider, host := "", ""
	if mt != nil {
		if mt.Model != nil {
			provider = mt.Model.Provider
		}
		if provider == "" {
			provider = mt.Upstream.Provider
		}
		host = mt.Host
		if host == "" && mt.Target != "" {
			host = hostFromTarget(mt.Target)
		}
	}
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "openai", "azure", "azure-openai":
		return openAITranscriptionDialect
	}
	host = strings.ToLower(host)
	switch {
	case host == "api.openai.com", strings.Contains(host, "openai.azure.com"):
		return openAITranscriptionDialect
	default:
		return genericTranscriptionDialect
	}
}

// hostFromTarget extracts the host from a URL without failing on schemeless
// targets (the reverse proxy accepts them).
func hostFromTarget(target string) string {
	if !strings.Contains(target, "://") {
		target = "//" + target
	}
	rest := target[strings.Index(target, "//")+2:]
	if i := strings.IndexAny(rest, "/?#"); i >= 0 {
		rest = rest[:i]
	}
	return rest
}

// audioFormat is the metering format of the audio the upstream is actually
// decoding.  byteWidth 0 means a compressed format (wall-clock duration).
type audioFormat struct {
	sampleRate int
	byteWidth  int
	wallClock  bool
}

// transcriptionRelay meters one transcription session and normalizes the
// upstream event stream for the client.  It is shared by the client→upstream
// and upstream→client pumps; mutable state is guarded by mu.
type transcriptionRelay struct {
	mu       sync.Mutex
	dialect  transcriptionDialect
	upstream string // upstream model name injected into session.update

	// format is the confirmed (or default) metering format.  pendingFormat
	// holds a client-requested format until the upstream confirms it with
	// session.updated; an error response discards it, so a rejected update
	// never changes how later audio is billed.
	format        audioFormat
	pendingFormat *audioFormat

	// pendingBytes is audio appended since the last format change.
	pendingBytes    int64
	durationSeconds float64
	// wallClockFirst/wallClockLast bracket the appends of the current
	// compressed-format segment.  Idle time after the last append is not
	// billed, and a format switch flushes the segment before changing formats.
	wallClockFirst time.Time
	wallClockLast  time.Time
	// usageDuration is the audio duration reported by the upstream (seconds);
	// it is the authoritative source for compressed formats when present.
	usageDuration float64

	// transcripts collects completed segment transcripts for billing.
	transcripts []string
	// Token usage reported by upstream completed events (OpenAI), if any.
	inputTokens  int64
	outputTokens int64
	cachedTokens int64
	// reported* tracks usage already handed to the session's incremental TPM
	// window, so takeUsageDelta returns only new tokens.
	reportedInput  int64
	reportedOutput int64
	reportedCached int64
}

func newTranscriptionRelay(dialect transcriptionDialect, upstreamModel string) *transcriptionRelay {
	return &transcriptionRelay{
		dialect:  dialect,
		upstream: upstreamModel,
		format: audioFormat{
			sampleRate: dialect.defaultSampleRate,
			byteWidth:  2, // PCM16 mono is the protocol default
		},
	}
}

// observeClient inspects a client→upstream text event and returns the event to
// forward, possibly rewritten for the upstream dialect.  Parsing happens before
// the shared lock so a large audio chunk cannot delay upstream transcript
// forwarding.
func (r *transcriptionRelay) observeClient(data []byte) []byte {
	var envelope struct {
		Type    string          `json:"type"`
		Session json.RawMessage `json:"session"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		return data
	}
	switch envelope.Type {
	case clientEventInputAudioAppend:
		// Only the payload length is needed; scan the original message instead
		// of unmarshalling (and copying) the audio string.
		n := audioPayloadLength(data)
		r.mu.Lock()
		r.addAudioBytes(int64(n))
		r.mu.Unlock()
		return data
	case clientEventSessionUpdate:
		out := r.rewriteSessionModel(data, envelope.Session)
		var forwarded struct {
			Session json.RawMessage `json:"session"`
		}
		if json.Unmarshal(out, &forwarded) == nil {
			if format, ok := parseSessionFormat(forwarded.Session); ok {
				r.mu.Lock()
				r.pendingFormat = &format
				r.mu.Unlock()
			}
		}
		return out
	}
	return data
}

// audioPayloadLength returns the decoded length of the top-level "audio" base64
// field using JSON semantics (escaped member names, escaped string values and
// nested same-name fields are handled correctly) without base64-decoding the
// payload.  It runs before the shared lock; the only allocation is the decoded
// string value.
func audioPayloadLength(data []byte) int {
	decoder := json.NewDecoder(bytes.NewReader(data))
	token, err := decoder.Token()
	if err != nil || token != json.Delim('{') {
		return 0
	}
	for decoder.More() {
		keyToken, err := decoder.Token()
		if err != nil {
			return 0
		}
		key, ok := keyToken.(string)
		if !ok {
			return 0
		}
		if key != "audio" {
			var skip json.RawMessage
			if err := decoder.Decode(&skip); err != nil {
				return 0
			}
			continue
		}
		valueToken, err := decoder.Token()
		if err != nil {
			return 0
		}
		value, ok := valueToken.(string)
		if !ok {
			return 0
		}
		return decodedBase64Len(value)
	}
	return 0
}

// observeUpstream meters one upstream→client text event, which is forwarded unchanged.
func (r *transcriptionRelay) observeUpstream(data []byte) {
	var envelope struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	switch envelope.Type {
	case serverEventTranscriptionDone:
		r.captureCompleted(data)
	case serverEventTranscriptionFailed:
		r.logFailedItem(data)
	case serverEventSessionUpdated:
		r.confirmSessionFormat(data)
	case serverEventError:
		// The upstream rejected the pending session.update (for example an
		// unsupported sample rate); keep metering with the last confirmed
		// format.
		r.pendingFormat = nil
	}
}

// confirmSessionFormat switches metering to the format the upstream confirmed.
// An upstream that does not echo the effective session in session.updated is
// assumed to have accepted the client's pending update.
func (r *transcriptionRelay) confirmSessionFormat(data []byte) {
	var event struct {
		Session json.RawMessage `json:"session"`
	}
	if json.Unmarshal(data, &event) == nil && len(event.Session) > 0 {
		if format, ok := parseSessionFormat(event.Session); ok {
			r.applyFormat(format)
			r.pendingFormat = nil
			return
		}
	}
	if r.pendingFormat != nil {
		r.applyFormat(*r.pendingFormat)
		r.pendingFormat = nil
	}
}

// addAudioBytes accumulates one append event.  PCM/G.711 payloads are measured
// by byte count; compressed formats bracket the append times instead so idle
// time after the last chunk is not billed.
func (r *transcriptionRelay) addAudioBytes(n int64) {
	if n <= 0 {
		return
	}
	if r.format.wallClock {
		now := time.Now()
		if r.wallClockFirst.IsZero() {
			r.wallClockFirst = now
		}
		r.wallClockLast = now
		return
	}
	r.pendingBytes += n
}

// parseSessionFormat extracts the metering format from a session.update payload.
// It accepts both the OpenAI GA shape (audio.input.format.{type,rate}) and the
// flat legacy shape (input_audio_format, sample_rate).
func parseSessionFormat(raw json.RawMessage) (audioFormat, bool) {
	if len(raw) == 0 {
		return audioFormat{}, false
	}
	var cfg struct {
		InputAudioFormat string `json:"input_audio_format"`
		SampleRate       int    `json:"sample_rate"`
		Audio            *struct {
			Input *struct {
				Format *struct {
					Type string `json:"type"`
					Rate int    `json:"rate"`
				} `json:"format"`
			} `json:"input"`
		} `json:"audio"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return audioFormat{}, false
	}
	name := cfg.InputAudioFormat
	rate := cfg.SampleRate
	if cfg.Audio != nil && cfg.Audio.Input != nil && cfg.Audio.Input.Format != nil {
		if cfg.Audio.Input.Format.Type != "" {
			name = cfg.Audio.Input.Format.Type
		}
		if cfg.Audio.Input.Format.Rate > 0 {
			rate = cfg.Audio.Input.Format.Rate
		}
	}
	width := audioBytesPerSample(name)
	if width == 1 && rate == 0 {
		// G.711 is a fixed 8 kHz codec and its GA format carries no rate.
		rate = 8000
	}
	if rate == 0 && width < 0 {
		return audioFormat{}, false
	}
	return audioFormat{sampleRate: rate, byteWidth: width, wallClock: width == 0}, true
}

// applyFormat switches metering to a confirmed audio format, converting the
// audio already appended under the previous format first.
func (r *transcriptionRelay) applyFormat(format audioFormat) {
	r.flushPending()
	if format.sampleRate > 0 {
		r.format.sampleRate = format.sampleRate
	}
	if format.byteWidth >= 0 {
		r.format.byteWidth = format.byteWidth
		r.format.wallClock = format.wallClock
	}
}

// flushPending converts the audio appended under the current format into
// seconds before the sample rate or format changes.  A compressed segment is
// measured from its first to its last append, so trailing idle time is not
// billed.
func (r *transcriptionRelay) flushPending() {
	if r.format.wallClock {
		r.durationSeconds += r.wallClockSeconds()
		r.wallClockFirst = time.Time{}
		r.wallClockLast = time.Time{}
		r.pendingBytes = 0
		return
	}
	if r.pendingBytes > 0 && r.format.byteWidth > 0 && r.format.sampleRate > 0 {
		r.durationSeconds += float64(r.pendingBytes) / float64(r.format.sampleRate*r.format.byteWidth)
	}
	r.pendingBytes = 0
}

// wallClockSeconds returns the span between the first and last append of the
// current compressed-format segment.
func (r *transcriptionRelay) wallClockSeconds() float64 {
	if r.wallClockFirst.IsZero() || r.wallClockLast.Before(r.wallClockFirst) {
		return 0
	}
	return r.wallClockLast.Sub(r.wallClockFirst).Seconds()
}

// rewriteSessionModel maps the client's transcription model to the authorized
// upstream model.  A model the client already named is always replaced, so an
// upstream can never load a model the gateway did not authorize.  When the
// dialect drops ?model= (OpenAI/Azure), the model is injected even if the
// client omitted it, because the session config is then the only selector.  A
// JSON null session is normalized to an empty object, matching the public
// contract that an empty session config is valid.
func (r *transcriptionRelay) rewriteSessionModel(data []byte, sessionRaw json.RawMessage) []byte {
	if len(sessionRaw) == 0 {
		return data
	}
	session := jsonObject(sessionRaw)
	// GA shape: session.audio.input.transcription.model
	if audioRaw, ok := session["audio"]; ok {
		audio := jsonObject(audioRaw)
		if inputRaw, ok := audio["input"]; ok {
			input := jsonObject(inputRaw)
			_, declared := input["transcription"]
			if declared || r.dialect.dropModelQuery {
				if r.upstream != "" {
					input["transcription"] = setModelField(input["transcription"], r.upstream)
				}
				audio["input"] = mustMarshal(input)
				session["audio"] = mustMarshal(audio)
				return marshalSessionUpdate(data, session)
			}
		}
	}
	// Legacy shape: session.input_audio_transcription.model
	if _, declared := session["input_audio_transcription"]; declared || r.dialect.dropModelQuery {
		if r.upstream != "" {
			session["input_audio_transcription"] = setModelField(session["input_audio_transcription"], r.upstream)
		}
		return marshalSessionUpdate(data, session)
	}
	if isJSONNull(sessionRaw) {
		// Normalize a null session even when no model is injected.
		return marshalSessionUpdate(data, session)
	}
	return data
}

// isJSONNull reports whether a raw JSON value is the null literal.
func isJSONNull(raw json.RawMessage) bool {
	return strings.TrimSpace(string(raw)) == "null"
}

// jsonObject decodes a JSON object, treating null or an empty value as an empty
// object.  The public transcription contract defines a null session / config
// block as an empty object.
func jsonObject(raw json.RawMessage) map[string]json.RawMessage {
	fields := map[string]json.RawMessage{}
	if len(raw) == 0 {
		return fields
	}
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		return map[string]json.RawMessage{}
	}
	return fields
}

// setModelField adds/overwrites the model field of a transcription config
// object, preserving every other field.  A JSON null config is treated as an
// empty object: clients commonly disable a transcription block with null, and
// the transcription session still needs the upstream model.
func setModelField(raw json.RawMessage, model string) json.RawMessage {
	fields := map[string]json.RawMessage{}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
			fields = map[string]json.RawMessage{}
		}
	}
	fields["model"] = mustMarshal(model)
	return mustMarshal(fields)
}

// marshalSessionUpdate rebuilds a session.update envelope around the rewritten
// session object, preserving the client's other envelope fields (event_id).
func marshalSessionUpdate(original []byte, session map[string]json.RawMessage) []byte {
	envelope := map[string]json.RawMessage{}
	if err := json.Unmarshal(original, &envelope); err != nil || envelope == nil {
		return original
	}
	envelope["session"] = mustMarshal(session)
	return mustMarshal(envelope)
}

// captureCompleted accumulates the final transcript and any token usage the
// upstream reports on the completed event.
func (r *transcriptionRelay) captureCompleted(data []byte) {
	var event struct {
		Transcript string `json:"transcript"`
		Usage      *struct {
			Duration          float64 `json:"duration"`
			InputTokens       int64   `json:"input_tokens"`
			OutputTokens      int64   `json:"output_tokens"`
			PromptTokens      int64   `json:"prompt_tokens"`
			CompletionTokens  int64   `json:"completion_tokens"`
			InputTokenDetails *struct {
				CachedTokens int64 `json:"cached_tokens"`
			} `json:"input_token_details"`
			PromptTokenDetails *struct {
				CachedTokens int64 `json:"cached_tokens"`
			} `json:"prompt_tokens_details"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(data, &event); err != nil {
		return
	}
	if transcript := strings.TrimSpace(event.Transcript); transcript != "" {
		r.transcripts = append(r.transcripts, transcript)
	}
	if event.Usage == nil {
		return
	}
	input, output := event.Usage.InputTokens, event.Usage.OutputTokens
	if input == 0 && event.Usage.PromptTokens > 0 {
		input = event.Usage.PromptTokens
	}
	if output == 0 && event.Usage.CompletionTokens > 0 {
		output = event.Usage.CompletionTokens
	}
	cached := int64(0)
	if event.Usage.InputTokenDetails != nil {
		cached = event.Usage.InputTokenDetails.CachedTokens
	} else if event.Usage.PromptTokenDetails != nil {
		cached = event.Usage.PromptTokenDetails.CachedTokens
	}
	duration := event.Usage.Duration
	r.inputTokens += input
	r.outputTokens += output
	r.cachedTokens += cached
	r.usageDuration += duration
}

// transcriptionSnapshot is the metering state captured after the session ends.
type transcriptionSnapshot struct {
	DurationSeconds float64
	Transcript      string
	InputTokens     int64
	OutputTokens    int64
	CachedTokens    int64
}

// takeUsageDelta returns the token usage reported by upstream events since the
// previous call, so the session can feed the per-user TPM window while the
// transcript arrives.  Usage is summed per completed event.
func (r *transcriptionRelay) takeUsageDelta() (realtimeUsage, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	input := r.inputTokens - r.reportedInput
	output := r.outputTokens - r.reportedOutput
	cached := r.cachedTokens - r.reportedCached
	if input <= 0 && output <= 0 && cached <= 0 {
		return realtimeUsage{}, false
	}
	r.reportedInput += input
	r.reportedOutput += output
	r.reportedCached += cached
	return realtimeUsage{InputTokens: input, OutputTokens: output, CachedTokens: cached}, true
}

// snapshot freezes the accumulated metering state.  It must be called after
// both pumps have stopped, so no further events can arrive.
func (r *transcriptionRelay) snapshot() transcriptionSnapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	duration := r.durationSeconds
	switch {
	case r.format.wallClock:
		if r.usageDuration > 0 {
			// The upstream-reported audio duration is authoritative for
			// compressed formats and already includes the whole session.
			duration = r.usageDuration
		} else {
			duration += r.wallClockSeconds()
		}
	default:
		if r.pendingBytes > 0 && r.format.byteWidth > 0 && r.format.sampleRate > 0 {
			duration += float64(r.pendingBytes) / float64(r.format.sampleRate*r.format.byteWidth)
		}
	}
	return transcriptionSnapshot{
		DurationSeconds: duration,
		Transcript:      strings.Join(r.transcripts, "\n"),
		InputTokens:     r.inputTokens,
		OutputTokens:    r.outputTokens,
		CachedTokens:    r.cachedTokens,
	}
}

// audioBytesPerSample maps an input audio format to its bytes per sample.
// -1 means "unknown, keep the current width".
func audioBytesPerSample(format string) int {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "":
		return -1
	case "pcm16", "pcm", "pcm_s16le", "audio/pcm", "audio/pcm16":
		return 2
	case "g711_ulaw", "g711_alaw", "pcmu", "pcma", "audio/pcmu", "audio/pcma",
		"audio/g711_ulaw", "audio/g711_alaw":
		return 1
	case "opus", "audio/opus":
		// Compressed audio has no fixed bytes-per-second relation.
		return 0
	default:
		return -1
	}
}

// decodedBase64Len returns the decoded byte length of a base64 string without
// allocating the decoded buffer.  It accepts standard and URL-safe alphabets;
// malformed input still yields a best-effort length, which only affects
// duration metering.
func decodedBase64Len(value string) int {
	n := len(value)
	if n == 0 {
		return 0
	}
	padding := 0
	if value[n-1] == '=' {
		padding++
		if n > 1 && value[n-2] == '=' {
			padding++
		}
	}
	decoded := n / 4 * 3
	if remainder := n % 4; remainder != 0 {
		// Unpadded base64: derive the remainder length.
		decoded += []int{0, 0, 1, 2}[remainder]
	}
	decoded -= padding
	if decoded < 0 {
		return 0
	}
	return decoded
}

func mustMarshal(value any) json.RawMessage {
	data, err := json.Marshal(value)
	if err != nil {
		return json.RawMessage("null")
	}
	return data
}

// logFailedItem records an upstream transcription failure without echoing the
// event body: failed events can carry audio or transcript content and must not
// be copied into service logs.  Only the item identity and error code are
// logged; the human-readable message is intentionally omitted.
func (r *transcriptionRelay) logFailedItem(data []byte) {
	var event struct {
		ItemID string `json:"item_id"`
		Error  *struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(data, &event); err != nil {
		slog.WarnContext(context.Background(), "realtime transcription item failed")
		return
	}
	code := ""
	if event.Error != nil {
		code = event.Error.Code
	}
	slog.WarnContext(context.Background(), "realtime transcription item failed",
		slog.String("item_id", event.ItemID),
		slog.String("code", code))
}
