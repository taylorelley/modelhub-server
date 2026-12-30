package component

import (
	aitypes "github.com/taylorelley/modelhub-server/aigateway/types"
	commontypes "github.com/taylorelley/modelhub-server/common/types"
)

type LLMLogRecorder interface {
	Completion(aitypes.ChatCompletion)
	AppendCompletionChunk(aitypes.ChatCompletionChunk)
	Record() (*commontypes.LLMLogRecord, error)
	// Messages returns the normalized input and output messages.
	Messages() (input, output []commontypes.LLMLogMessage)
	TraceInfo() commontypes.LLMLogTraceInfo
}
