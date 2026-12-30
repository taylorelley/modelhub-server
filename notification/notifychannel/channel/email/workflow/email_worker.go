package workflow

import (
	"fmt"

	"github.com/taylorelley/modelhub-server/builder/rpc"
	"github.com/taylorelley/modelhub-server/builder/store/database"
	"github.com/taylorelley/modelhub-server/builder/temporal"
	"github.com/taylorelley/modelhub-server/common/config"
	emailclient "github.com/taylorelley/modelhub-server/notification/notifychannel/channel/email/client"
	"github.com/taylorelley/modelhub-server/notification/notifychannel/channel/email/workflow/activity"
	"github.com/taylorelley/modelhub-server/notification/notifychannel/worker"
	temporalActivity "go.temporal.io/sdk/activity"
	temporalWorker "go.temporal.io/sdk/worker"
)

const (
	GetEmailFromNotificationSettingActivity string = "GetEmailFromNotificationSettingActivity"
	GetEmailFromUserActivity                string = "GetEmailFromUserActivity"
	SendEmailBatchActivity                  string = "SendEmailBatchActivity"
	SendExplicitEmailListActivity           string = "SendExplicitEmailListActivity"
)

func init() {
	worker.RegisterWorker("email", createBroadcastEmailWorker)
}

func createBroadcastEmailWorker(config *config.Config, temporalClient temporal.Client) {
	storage := database.NewNotificationStore()
	userSvcAddr := fmt.Sprintf("%s:%d", config.User.Host, config.User.Port)
	userSvcClient := rpc.NewUserSvcHttpClient(userSvcAddr, rpc.AuthWithApiKey(config.APIToken))

	act := activity.NewBroadcastEmailActivity(storage, userSvcClient, emailclient.NewEmailService(config))
	beWorker := temporalClient.NewWorker(WorkflowBroadcastEmailQueueName, temporalWorker.Options{})
	beWorker.RegisterWorkflow(BroadcastEmailWorkflow)
	beWorker.RegisterActivityWithOptions(act.GetEmailFromNotificationSettingActivity, temporalActivity.RegisterOptions{Name: GetEmailFromNotificationSettingActivity})
	beWorker.RegisterActivityWithOptions(act.GetEmailFromUserActivity, temporalActivity.RegisterOptions{Name: GetEmailFromUserActivity})
	beWorker.RegisterActivityWithOptions(act.SendEmailBatchActivity, temporalActivity.RegisterOptions{Name: SendEmailBatchActivity})
	beWorker.RegisterActivityWithOptions(act.SendExplicitEmailListActivity, temporalActivity.RegisterOptions{Name: SendExplicitEmailListActivity})
}
