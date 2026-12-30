package types

import "github.com/taylorelley/modelhub-server/runner/utils"

type Validator func(value string) bool

const (
	// key name configmap and the value is endpoint of hub server runner report event
	KeyHubServerWebhookEndpoint = "MODELHUB_SERVER_RUNNER_WEBHOOK_ENDPOINT"
	// key name of configmap and the value is endpoint runner exposed for hub server invoke
	KeyRunnerExposedEndpont = "MODELHUB_SERVER_RUNNER_PUBLIC_DOMAIN"
	KeyRunnerClusterRegion  = "MODELHUB_SERVER_CLUSTER_REGION"
	// application endpoint of cluster with remote runner
	KeyApplicationEndpoint = "MODELHUB_SERVER_RUNNER_APPLICATION_ENDPOINT"
	// key name of configmap for storage class of PVC
	KeyStorageClass = "MODELHUB_SERVER_RUNNER_STORAGE_CLASS"
	// key name of configmap for network interface, e.g., eth0
	KeyNetworkInterface = "MODELHUB_SERVER_RUNNER_NETWORK_INTERFACE"
)

var SubscribeKeyWithEventPush = map[string]Validator{
	KeyRunnerExposedEndpont: utils.ValidUrl,
}
