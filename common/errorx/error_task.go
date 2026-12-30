package errorx

const errTaskPrefix = "TASK-ERR"

const (
	noEntryFile = iota
	multiHostInferenceNotSupported
	multiHostInferenceReplicaCount
	multiHostNotebookNotSupported
	notEnoughResource
	clusterUnavailable
	resourceStatusUncertain
)

var (
	// no entry file found for the task
	//
	// Description: The task requires a specific entry file to start execution (e.g., 'main.py' or 'app.js'), but no such file could be found in the specified source directory.
	//
	// en-US: Task entry file not found
	ErrNoEntryFile error = CustomError{prefix: errTaskPrefix, code: noEntryFile}
	// only vllm and sglang support multi-host inference
	//
	// Description: The multi-host inference feature is currently only available for VLLM and SGLang frameworks. Other frameworks do not support this functionality.
	//
	// en-US: Multi-host inference is only supported by VLLM and SGLang
	ErrMultiHostInferenceNotSupported = CustomError{prefix: errTaskPrefix, code: multiHostInferenceNotSupported}
	// multi-host notebooks are not supported
	//
	// Description: The multi-host notebook feature (running notebook tasks across multiple hosts) is not supported.
	// Use single-host notebook execution instead. This limitation applies to distributed notebook sessions which require
	// synchronized kernel/state across hosts and is currently not implemented.
	//
	// en-US: Multi-host notebook is not supported
	ErrMultiHostNotebookNotSupported = CustomError{prefix: errTaskPrefix, code: multiHostNotebookNotSupported}
	// multi-host inference only supports a minimum replica count greater than 0
	//
	// Description: For multi-host inference configuration, the minimum number of replicas must be greater than zero to ensure proper service operation.
	//
	// en-US: Multi-host inference requires minimum replica count to be greater than zero
	ErrMultiHostInferenceReplicaCount = CustomError{prefix: errTaskPrefix, code: multiHostInferenceReplicaCount}
	// not enough resource to run the task
	//
	// Description: The task requires more resources than are available in the cluster. This error occurs when the cluster does not have sufficient capacity to run the task.
	//
	// en-US: Not enough resource to run the task
	ErrNotEnoughResource = CustomError{prefix: errTaskPrefix, code: notEnoughResource}
	// cluster is unavailable to run the task
	//
	// Description: The cluster is currently unavailable, either due to maintenance or other reasons. This error occurs when the cluster is not ready to accept new tasks.
	//
	// en-US: Cluster is unavailable to run the task
	ErrClusterUnavailable = CustomError{prefix: errTaskPrefix, code: clusterUnavailable}
	// resource status is uncertain, cannot verify availability
	//
	// Description: The resource availability could not be determined because the cluster lacks ClusterRole permissions to query node resources and no ResourceQuota is configured in the namespace. This error occurs when the system cannot verify if enough resources are available for the task.
	//
	// en-US: Resource status uncertain, cannot verify availability
	ErrResourceStatusUncertain = CustomError{prefix: errTaskPrefix, code: resourceStatusUncertain}
)

func NoEntryFile(err error, ctx context) error {
	return CustomError{
		prefix:  errTaskPrefix,
		context: ctx,
		err:     err,
		code:    noEntryFile,
	}
}

func NotEnoughResource(err error, ctx context) error {
	return CustomError{
		prefix:  errTaskPrefix,
		context: ctx,
		err:     err,
		code:    notEnoughResource,
	}
}

func ClusterUnavailable(err error, ctx context) error {
	return CustomError{
		prefix:  errTaskPrefix,
		context: ctx,
		err:     err,
		code:    clusterUnavailable,
	}
}

func ResourceStatusUncertain(err error, ctx context) error {
	return CustomError{
		prefix:  errTaskPrefix,
		context: ctx,
		err:     err,
		code:    resourceStatusUncertain,
	}
}
