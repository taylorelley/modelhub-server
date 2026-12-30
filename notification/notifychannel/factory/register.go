package factory

import (
	"github.com/taylorelley/modelhub-server/builder/store/database"
	"github.com/taylorelley/modelhub-server/common/config"
	"github.com/taylorelley/modelhub-server/common/types"
	email "github.com/taylorelley/modelhub-server/notification/notifychannel/channel/email"
	emailclient "github.com/taylorelley/modelhub-server/notification/notifychannel/channel/email/client"
	internalmsg "github.com/taylorelley/modelhub-server/notification/notifychannel/channel/internalmsg"
)

// Register channels
func registerChannels(config *config.Config, factory Factory) {
	// internal message channel
	internalMessageChannel := internalmsg.NewChannel(config, database.NewNotificationStore())
	factory.RegisterChannel(types.MessageChannelInternalMessage.String(), internalMessageChannel)

	// email channel
	registerEmailChannel(config, factory)

	extendChannels(config, factory)
}

func registerEmailChannel(config *config.Config, factory Factory) {
	emailChannel := email.NewChannel(config, emailclient.NewEmailService(config))
	factory.RegisterChannel(types.MessageChannelEmail.String(), emailChannel)
}
