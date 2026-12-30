package emailverifycode

import (
	"context"
	"encoding/json"

	"github.com/taylorelley/modelhub-server/common/config"
	"github.com/taylorelley/modelhub-server/common/types"
	"github.com/taylorelley/modelhub-server/notification/notifychannel"
	"github.com/taylorelley/modelhub-server/notification/scenariomgr"
)

// implement scenariomgr.GetDataFunc to get email data
func GetEmailData(ctx context.Context, conf *config.Config, msg types.ScenarioMessage) (*scenariomgr.NotificationData, error) {
	var req types.EmailVerifyCodeNotificationReq
	if err := json.Unmarshal([]byte(msg.Parameters), &req); err != nil {
		return nil, err
	}

	receiver := &notifychannel.Receiver{
		IsBroadcast: false,
	}
	receiver.AddRecipients(notifychannel.RecipientKeyUserEmails, []string{req.Email})

	return &scenariomgr.NotificationData{
		Payload: map[string]any{
			"code": req.Code,
			"ttl":  req.TTL,
		},
		Receiver: receiver,
	}, nil
}
