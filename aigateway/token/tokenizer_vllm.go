package token

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/taylorelley/modelhub-server/aigateway/httparchive"
	"github.com/taylorelley/modelhub-server/aigateway/types"
	"github.com/taylorelley/modelhub-server/builder/llm"
)

type vllmTokenizerImpl struct {
	endpoint string
	host     string
	model    string
	hc       llm.LLMSvcClient
}

func newVllmTokenizerImpl(endpoint, host, model string) Tokenizer {
	return &vllmTokenizerImpl{
		endpoint: endpoint,
		host:     host,
		model:    model,
		hc:       llm.NewClientWithTransport(httparchive.WrapTransport),
	}
}

func (tk *vllmTokenizerImpl) Encode(message types.Message) (int64, error) {
	switch message.Content.(type) {
	case string:
		const path = "/tokenize"
		ctx := context.Background()
		slog.Debug("call tokenize api for", slog.String("content", message.Content.(string)), slog.String("role", message.Role))
		parsedMessage := parseTextMessage(message)
		if parsedMessage == "" {
			return 0, nil
		}
		req := &llm.VllmGPUTokenizeReq{
			Model:  tk.model,
			Prompt: parsedMessage,
		}
		tokenRespByte, err := tk.hc.Tokenize(ctx, tk.endpoint+path, tk.host, req)
		if err != nil {
			slog.Error("Call inference model", slog.Any("error", err))
			return 0, err
		}
		var resp llm.VllmGPUTokenizeResponse
		err = json.Unmarshal(tokenRespByte, &resp)
		if err != nil {
			return 0, err
		}
		return resp.Count, nil
	default:
		return 0, nil
	}
}

func (tk *vllmTokenizerImpl) EmbeddingEncode(message string) (int64, error) {
	return 0, errUnsupportedTokenizer
}
