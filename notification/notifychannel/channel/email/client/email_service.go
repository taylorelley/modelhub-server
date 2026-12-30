package client

import (
	"github.com/taylorelley/modelhub-server/common/types"
)

type EmailService interface {
	Send(req types.EmailReq) error
}
