package factory

import (
	"opencsg.com/csghub-server/builder/store/database"
	"opencsg.com/csghub-server/common/config"
	"opencsg.com/csghub-server/common/types"
	email "opencsg.com/csghub-server/notification/notifychannel/channel/email"
	emailclient "opencsg.com/csghub-server/notification/notifychannel/channel/email/client"
	internalmsg "opencsg.com/csghub-server/notification/notifychannel/channel/internalmsg"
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
