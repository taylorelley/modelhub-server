package errorx

const errAgentPrefix = "AGENT-ERR"

const (
	instanceQuotaExceeded = iota
	instanceNameAlreadyExists
	knowledgeBaseNameAlreadyExists
	mcpServerNameAlreadyExists
	pinLimitExceeded
	invalidShareSessionUUID
	shareSessionUUIDExpired
	schedulerQuotaExceeded
	schedulerInstanceNoCapability
	schedulerStartTimeInPast
	credentialNameAlreadyExists
	runtimeCredentialTokenInvalid
	runtimeCredentialGrantUnavailable
	credentialVerifyURLInvalid
	credentialVerifyTokenInvalid
	credentialVerifyFailed
	instanceProvisioningMetadataImmutable
	csgclawTemplateCreationForbidden
	agentProvisionRequestFieldNull
	agentProvisionRequestFieldType
	agentProvisionRequestFieldEmpty
	agentProvisionRequestModelUnavailable
	csgclawTemplateNotFound
	agentTemplateSensitiveCheckCreateAgentBlocked
	agentTemplateSensitiveCheckMakePublicBlocked
	agentTemplateSensitiveCheckCreateAgentPending
	agentTemplateSensitiveCheckMakePublicPending
	knowledgeBaseContentIDAlreadyExists
	knowledgeBaseContentIDInvalid
	csgclawSubdomainInvalid
	csgclawAgentNameInvalid
	agentAllocationLifecycleConflict
	agentExecutionSessionBusy
	agentExecutionCapacityExceeded
	agentGuestUsageLimitExceeded
	agentTemplateFieldManaged
	agentModelTaskUnsupported
	agentModelFunctionCallUnsupported
	agentDefaultModelUnavailable
	agentAIGatewayURLInvalid
	agentModelLookupFailed
	agentRuntimeTemplatePreparing
	agentRuntimeTemplateUnavailable
	agentRuntimeTemplateFailed
)

var (
	// en-US: Model {{.model}} must support text-generation for {{.instance_type}}
	ErrAgentModelTaskUnsupported error = CustomError{prefix: errAgentPrefix, code: agentModelTaskUnsupported}

	// en-US: Model {{.model}} must support function calling for {{.instance_type}}
	ErrAgentModelFunctionCallUnsupported error = CustomError{prefix: errAgentPrefix, code: agentModelFunctionCallUnsupported}

	// en-US: No eligible default model is available for {{.instance_type}}
	ErrAgentDefaultModelUnavailable error = CustomError{prefix: errAgentPrefix, code: agentDefaultModelUnavailable}

	// en-US: AI Gateway model service configuration is invalid
	ErrAgentAIGatewayURLInvalid error = CustomError{prefix: errAgentPrefix, code: agentAIGatewayURLInvalid}

	// en-US: Failed to retrieve AI Gateway models for {{.instance_type}}
	ErrAgentModelLookupFailed error = CustomError{prefix: errAgentPrefix, code: agentModelLookupFailed}

	// agent runtime template is still being prepared
	//
	// Description: The Agent Substrate base template for the agent's runtime profile is still capturing its golden snapshot. The create succeeds when retried after it is ready; the response carries Retry-After.
	//
	// en-US: The agent runtime {{.template}} is still being prepared, please try again shortly
	ErrAgentRuntimeTemplatePreparing error = CustomError{prefix: errAgentPrefix, code: agentRuntimeTemplatePreparing}

	// agent runtime template is not available
	//
	// Description: The Agent Substrate base template for the agent's runtime profile does not exist on the cluster. A runner that just started may not have created it yet; otherwise the deployment is missing it (for example a profile without image_digest, or an API newer than its runner), and retrying does not help.
	//
	// en-US: The agent runtime {{.template}} is not available on this cluster
	ErrAgentRuntimeTemplateUnavailable error = CustomError{prefix: errAgentPrefix, code: agentRuntimeTemplateUnavailable}

	// agent runtime template failed to build
	//
	// Description: The Agent Substrate base template for the agent's runtime profile failed its golden snapshot capture. An operator has to fix or replace the template; retrying does not help.
	//
	// en-US: The agent runtime {{.template}} failed to build
	ErrAgentRuntimeTemplateFailed error = CustomError{prefix: errAgentPrefix, code: agentRuntimeTemplateFailed}

	// CSGClaw subdomain is invalid. Subdomains must be 1-63 lowercase letters,
	// digits, or hyphens and start/end with a letter or digit.
	ErrCSGClawSubdomainInvalid error = CustomError{prefix: errAgentPrefix, code: csgclawSubdomainInvalid}

	// CSGClaw manifest agent name is invalid. Names may contain only ASCII letters,
	// digits, periods, underscores, and hyphens.
	//
	// Description: The CSGClaw manifest agent name is invalid.
	//
	// en-US: Invalid CSGClaw agent name. Use only letters, digits, periods, underscores, or hyphens.
	ErrCSGClawAgentNameInvalid error = CustomError{prefix: errAgentPrefix, code: csgclawAgentNameInvalid}

	// instance quota exceeded
	//
	// Description: The instance quota exceeded. Includes agent type, instance count, and quota in the error message.
	//
	// en-US: Instance quota exceeded, agent type: {{.agent_type}}, instance count: {{.instance_count}}, quota: {{.quota}}
	ErrInstanceQuotaExceeded error = CustomError{prefix: errAgentPrefix, code: instanceQuotaExceeded}

	// you have a instance with the same name
	//
	// Description: You have an instance with the same name.
	//
	// en-US: You have a instance with the same name: {{.instance_name}}
	ErrInstanceNameAlreadyExists error = CustomError{prefix: errAgentPrefix, code: instanceNameAlreadyExists}

	// you have a knowledge base with the same name
	//
	// Description: You have a knowledge base with the same name.
	//
	// en-US: You have a knowledge base with the same name: {{.knowledge_base_name}}
	ErrKnowledgeBaseNameAlreadyExists error = CustomError{prefix: errAgentPrefix, code: knowledgeBaseNameAlreadyExists}

	// you have a mcp server with the same name
	//
	// Description: You have an MCP server with the same name.
	//
	// en-US: You have an MCP server with the same name: {{.server_name}}
	ErrMCPServerNameAlreadyExists error = CustomError{prefix: errAgentPrefix, code: mcpServerNameAlreadyExists}

	// pin limit exceeded
	//
	// Description: The pin limit exceeded. Maximum 5 items can be pinned per entity type.
	//
	// en-US: Pin limit exceeded. Maximum 5 items can be pinned per entity type.
	ErrPinLimitExceeded error = CustomError{prefix: errAgentPrefix, code: pinLimitExceeded}

	// invalid share session uuid
	//
	// Description: The share session uuid is invalid.
	//
	// en-US: Invalid share session uuid
	ErrInvalidShareSessionUUID error = CustomError{prefix: errAgentPrefix, code: invalidShareSessionUUID}

	// share session uuid expired
	//
	// Description: The share session uuid expired.
	//
	// en-US: Share session UUID expired
	ErrShareSessionUUIDExpired error = CustomError{prefix: errAgentPrefix, code: shareSessionUUIDExpired}

	// scheduler quota exceeded
	//
	// Description: The scheduled task creation quota exceeded. User has reached the limit of schedulers they can create.
	//
	// en-US: You have created {{.scheduler_count}} scheduled tasks, which has reached the limit. Please delete unused scheduled tasks to free up slots before creating new ones.
	ErrSchedulerQuotaExceeded error = CustomError{prefix: errAgentPrefix, code: schedulerQuotaExceeded}

	// agent instance does not have the scheduler capability
	//
	// Description: The agent instance does not support scheduling. The "scheduler" capability must be added to the instance metadata.
	//
	// en-US: Agent instance does not support scheduling
	ErrSchedulerInstanceNoCapability error = CustomError{prefix: errAgentPrefix, code: schedulerInstanceNoCapability}

	// scheduler start time is in the past
	//
	// Description: The specified start time is in the past. One-time schedules must use a future date/time.
	//
	// en-US: Scheduler start time is in the past; use a future date/time for one-time schedules
	ErrSchedulerStartTimeInPast error = CustomError{prefix: errAgentPrefix, code: schedulerStartTimeInPast}

	// you have a credential with the same name
	//
	// Description: You have a credential with the same name.
	//
	// en-US: You have a credential with the same name: {{.credential_name}}
	ErrCredentialNameAlreadyExists error = CustomError{prefix: errAgentPrefix, code: credentialNameAlreadyExists}

	// runtime credential token is invalid
	//
	// Description: The runtime credential token is missing, invalid, or expired.
	//
	// en-US: Runtime credential token is invalid or expired
	ErrRuntimeCredentialTokenInvalid error = CustomError{prefix: errAgentPrefix, code: runtimeCredentialTokenInvalid}

	// runtime credential grant is unavailable
	//
	// Description: The runtime credential token is valid, but the requested credential is not granted, revoked, expired, or unavailable.
	//
	// en-US: Runtime credential grant is unavailable
	ErrRuntimeCredentialGrantUnavailable error = CustomError{prefix: errAgentPrefix, code: runtimeCredentialGrantUnavailable}

	// credential verification URL is invalid
	//
	// Description: The credential verification URL or API endpoint is invalid.
	//
	// en-US: Credential verification URL is invalid
	ErrCredentialVerifyURLInvalid error = CustomError{prefix: errAgentPrefix, code: credentialVerifyURLInvalid}

	// credential token is invalid
	//
	// Description: The credential token is invalid, expired, or missing required permissions.
	//
	// en-US: Credential token is invalid
	ErrCredentialVerifyTokenInvalid error = CustomError{prefix: errAgentPrefix, code: credentialVerifyTokenInvalid}

	// credential verification failed
	//
	// Description: Credential verification failed.
	//
	// en-US: Credential verification failed
	ErrCredentialVerifyFailed error = CustomError{prefix: errAgentPrefix, code: credentialVerifyFailed}

	// instance provisioning metadata is immutable after creation
	//
	// Description: Agent instance provisioning metadata cannot be updated after creation. Sandbox provisioning is fixed at instance creation and there is no live sandbox update path. The error message includes the agent instance type.
	//
	// en-US: {{.instance_type}} instance provisioning metadata cannot be updated after creation
	ErrInstanceProvisioningMetadataImmutable error = CustomError{prefix: errAgentPrefix, code: instanceProvisioningMetadataImmutable}

	// csgclaw agent template creation is forbidden via the API
	//
	// Description: csgclaw agent templates are managed by the code repository and cannot be created via the API. The error message includes the template type.
	//
	// en-US: {{.template_type}} agent templates are managed by the code repository and cannot be created via the API
	ErrCSGClawTemplateCreationForbidden error = CustomError{prefix: errAgentPrefix, code: csgclawTemplateCreationForbidden}

	// a repository-managed agent template field cannot be modified via the API
	//
	// Description: A field on a repository-managed agent template is controlled by the code repository and cannot be modified via the API. The error message includes the field name.
	//
	// en-US: field {{.field}} is managed by the code repository and cannot be modified
	ErrAgentTemplateFieldManaged error = CustomError{prefix: errAgentPrefix, code: agentTemplateFieldManaged}

	// an agent provision request field is null but must not be
	//
	// Description: A field in the agent instance provision request metadata is null. The error message includes the agent instance type and the offending field.
	//
	// en-US: {{.instance_type}} provision request field {{.field}} must not be null
	ErrAgentProvisionRequestFieldNull error = CustomError{prefix: errAgentPrefix, code: agentProvisionRequestFieldNull}

	// an agent provision request field has an invalid type
	//
	// Description: A field in the agent instance provision request metadata has an invalid type. The error message includes the agent instance type and the offending field.
	//
	// en-US: {{.instance_type}} provision request field {{.field}} has an invalid type
	ErrAgentProvisionRequestFieldType error = CustomError{prefix: errAgentPrefix, code: agentProvisionRequestFieldType}

	// an agent provision request field is empty but must not be
	//
	// Description: A field in the agent instance provision request metadata is empty. The error message includes the agent instance type and the offending field.
	//
	// en-US: {{.instance_type}} provision request field {{.field}} must not be empty
	ErrAgentProvisionRequestFieldEmpty error = CustomError{prefix: errAgentPrefix, code: agentProvisionRequestFieldEmpty}

	// a pinned llm model is not available for the agent provision request
	//
	// Description: The model pinned in the agent instance provision request is not in the available text-generation model catalog. The error message includes the model name.
	//
	// en-US: Available text-generation model {{.model}} was not found
	ErrAgentProvisionRequestModelUnavailable error = CustomError{prefix: errAgentPrefix, code: agentProvisionRequestModelUnavailable}

	// csgclaw agent template not found for the repository path
	//
	// Description: No csgclaw agent template matches the repository path in the instance provision request.
	//
	// en-US: csgclaw template not found for repository path {{.repo_path}}
	ErrCSGClawTemplateNotFound error = CustomError{prefix: errAgentPrefix, code: csgclawTemplateNotFound}

	// agent template sensitive check blocks creating an agent
	//
	// en-US: Cannot create an agent from this agent template because it has not passed the sensitive-content check.
	ErrAgentTemplateSensitiveCheckCreateAgentBlocked error = CustomError{prefix: errAgentPrefix, code: agentTemplateSensitiveCheckCreateAgentBlocked}

	// agent template sensitive check blocks making a template public
	//
	// en-US: Cannot make this agent template public because it has not passed the sensitive-content check.
	ErrAgentTemplateSensitiveCheckMakePublicBlocked error = CustomError{prefix: errAgentPrefix, code: agentTemplateSensitiveCheckMakePublicBlocked}

	// agent template sensitive check is pending - blocks creating an agent
	//
	// en-US: Cannot create an agent from this agent template because the sensitive-content check is still in progress.
	ErrAgentTemplateSensitiveCheckCreateAgentPending error = CustomError{prefix: errAgentPrefix, code: agentTemplateSensitiveCheckCreateAgentPending}

	// agent template sensitive check is pending - blocks making a template public
	//
	// en-US: Cannot make this agent template public because the sensitive-content check is still in progress.
	ErrAgentTemplateSensitiveCheckMakePublicPending error = CustomError{prefix: errAgentPrefix, code: agentTemplateSensitiveCheckMakePublicPending}

	// a knowledge base with the same content ID already exists
	//
	// Description: A knowledge base with the same content ID already exists. Content IDs are globally unique across knowledge bases.
	//
	// en-US: A knowledge base with the same content ID already exists: {{.content_id}}
	ErrKnowledgeBaseContentIDAlreadyExists error = CustomError{prefix: errAgentPrefix, code: knowledgeBaseContentIDAlreadyExists}

	// knowledge base content ID has an invalid format
	//
	// Description: The knowledge base content ID is missing or has an invalid format. It is also used as the knowledge base's MCP server name, so it must start with a letter or digit, contain only letters, digits, underscores, or hyphens, and be at most 32 characters. The error message includes the offending value.
	//
	// en-US: Invalid knowledge base content ID: {{.content_id}}
	ErrKnowledgeBaseContentIDInvalid error = CustomError{prefix: errAgentPrefix, code: knowledgeBaseContentIDInvalid}

	// agent allocation lifecycle conflicts with the requested operation
	//
	// Description: The agent allocation cannot accept the requested operation because it is deleting, released, or otherwise incompatible with the current lifecycle state.
	//
	// en-US: Agent runtime lifecycle conflict
	ErrAgentAllocationLifecycleConflict error = CustomError{prefix: errAgentPrefix, code: agentAllocationLifecycleConflict}

	// the session already has an active execution
	//
	// Description: The agent session already has an active execution. Overlapping turns within one session are not allowed; wait for the current execution to finish or resolve it.
	//
	// en-US: Agent session already has an active execution
	ErrAgentExecutionSessionBusy error = CustomError{prefix: errAgentPrefix, code: agentExecutionSessionBusy}

	// the runtime reached its concurrent execution capacity
	//
	// Description: The agent runtime reached its concurrent execution capacity across sessions. Retry after a short delay.
	//
	// en-US: Agent runtime execution capacity exhausted
	ErrAgentExecutionCapacityExceeded error = CustomError{prefix: errAgentPrefix, code: agentExecutionCapacityExceeded}

	// the anonymous guest reached the publisher's per-guest question limit
	//
	// Description: This anonymous visitor has used all allowed questions for this agent. Clear local storage or wait for the publisher to raise the limit.
	//
	// en-US: Guest usage limit exceeded
	ErrAgentGuestUsageLimitExceeded error = CustomError{prefix: errAgentPrefix, code: agentGuestUsageLimitExceeded}
)

func InstanceQuotaExceeded(err error, ctx context) error {
	customErr := CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(instanceQuotaExceeded),
	}
	return customErr
}

func InstanceNameAlreadyExists(err error, ctx context) error {
	customErr := CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(instanceNameAlreadyExists),
	}
	return customErr
}

func KnowledgeBaseNameAlreadyExists(err error, ctx context) error {
	customErr := CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(knowledgeBaseNameAlreadyExists),
	}
	return customErr
}

func KnowledgeBaseContentIDAlreadyExists(err error, ctx context) error {
	return CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(knowledgeBaseContentIDAlreadyExists),
	}
}

func KnowledgeBaseContentIDInvalid(err error, ctx context) error {
	return CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(knowledgeBaseContentIDInvalid),
	}
}

func MCPServerNameAlreadyExists(err error, ctx context) error {
	customErr := CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(mcpServerNameAlreadyExists),
	}
	return customErr
}

func SchedulerQuotaExceeded(err error, ctx context) error {
	customErr := CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(schedulerQuotaExceeded),
	}
	return customErr
}

func SchedulerInstanceNoCapability(err error, ctx context) error {
	return CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(schedulerInstanceNoCapability),
	}
}

func SchedulerStartTimeInPast(err error, ctx context) error {
	return CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(schedulerStartTimeInPast),
	}
}

func CredentialNameAlreadyExists(err error, ctx context) error {
	return CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(credentialNameAlreadyExists),
	}
}

func RuntimeCredentialTokenInvalid(err error, ctx context) error {
	return CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(runtimeCredentialTokenInvalid),
	}
}

func RuntimeCredentialGrantUnavailable(err error, ctx context) error {
	return CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(runtimeCredentialGrantUnavailable),
	}
}

func CredentialVerifyURLInvalid(err error, ctx context) error {
	return CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(credentialVerifyURLInvalid),
	}
}

func CredentialVerifyTokenInvalid(err error, ctx context) error {
	return CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(credentialVerifyTokenInvalid),
	}
}

func CredentialVerifyFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(credentialVerifyFailed),
	}
}

func InstanceProvisioningMetadataImmutable(err error, ctx context) error {
	return CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(instanceProvisioningMetadataImmutable),
	}
}

func CSGClawTemplateCreationForbidden(err error, ctx context) error {
	return CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(csgclawTemplateCreationForbidden),
	}
}

func AgentProvisionRequestFieldNull(err error, ctx context) error {
	return CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(agentProvisionRequestFieldNull),
	}
}

func AgentProvisionRequestFieldType(err error, ctx context) error {
	return CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(agentProvisionRequestFieldType),
	}
}

func AgentProvisionRequestFieldEmpty(err error, ctx context) error {
	return CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(agentProvisionRequestFieldEmpty),
	}
}

func AgentProvisionRequestModelUnavailable(err error, ctx context) error {
	return CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(agentProvisionRequestModelUnavailable),
	}
}

func CSGClawTemplateNotFound(err error, ctx context) error {
	return CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(csgclawTemplateNotFound),
	}
}

func AgentTemplateFieldManaged(err error, ctx context) error {
	return CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(agentTemplateFieldManaged),
	}
}

func AgentTemplateSensitiveCheckCreateAgentBlocked(err error, ctx context) error {
	return CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(agentTemplateSensitiveCheckCreateAgentBlocked),
	}
}

func AgentTemplateSensitiveCheckMakePublicBlocked(err error, ctx context) error {
	return CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(agentTemplateSensitiveCheckMakePublicBlocked),
	}
}

func AgentTemplateSensitiveCheckCreateAgentPending(err error, ctx context) error {
	return CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(agentTemplateSensitiveCheckCreateAgentPending),
	}
}

func AgentTemplateSensitiveCheckMakePublicPending(err error, ctx context) error {
	return CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(agentTemplateSensitiveCheckMakePublicPending),
	}
}

func AgentAllocationLifecycleConflict(err error, ctx context) error {
	return CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(agentAllocationLifecycleConflict),
	}
}

func AgentExecutionSessionBusy(err error, ctx context) error {
	return CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(agentExecutionSessionBusy),
	}
}

func AgentExecutionCapacityExceeded(err error, ctx context) error {
	return CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(agentExecutionCapacityExceeded),
	}
}

func AgentGuestUsageLimitExceeded(err error, ctx context) error {
	return CustomError{
		prefix:  errAgentPrefix,
		context: ctx,
		err:     err,
		code:    int(agentGuestUsageLimitExceeded),
	}
}

func AgentModelTaskUnsupported(err error, ctx context) error {
	return CustomError{prefix: errAgentPrefix, code: agentModelTaskUnsupported, err: err, context: ctx}
}

func AgentModelFunctionCallUnsupported(err error, ctx context) error {
	return CustomError{prefix: errAgentPrefix, code: agentModelFunctionCallUnsupported, err: err, context: ctx}
}

func AgentDefaultModelUnavailable(err error, ctx context) error {
	return CustomError{prefix: errAgentPrefix, code: agentDefaultModelUnavailable, err: err, context: ctx}
}

func AgentAIGatewayURLInvalid(err error, ctx context) error {
	return CustomError{prefix: errAgentPrefix, code: agentAIGatewayURLInvalid, err: err, context: ctx}
}

func AgentModelLookupFailed(err error, ctx context) error {
	return CustomError{prefix: errAgentPrefix, code: agentModelLookupFailed, err: err, context: ctx}
}

func AgentRuntimeTemplatePreparing(err error, ctx context) error {
	return CustomError{prefix: errAgentPrefix, code: agentRuntimeTemplatePreparing, err: err, context: ctx}
}

func AgentRuntimeTemplateUnavailable(err error, ctx context) error {
	return CustomError{prefix: errAgentPrefix, code: agentRuntimeTemplateUnavailable, err: err, context: ctx}
}

func AgentRuntimeTemplateFailed(err error, ctx context) error {
	return CustomError{prefix: errAgentPrefix, code: agentRuntimeTemplateFailed, err: err, context: ctx}
}
