package handler

import (
	"net/http"

	"github.com/taylorelley/modelhub-server/aigateway/types"
)

func applyModelAuthHeaders(header http.Header, model *types.Model) error {
	return types.ApplyRequestAuthHeaders(header, model.AuthHead)
}
