package errorx

const errLLMPrefix = "LLM-ERR"

const (
	llmConfigNotFound = iota
	llmConfigModelGrantSubjectNotFound
	llmConfigModelGrantAlreadyExists
)

var (
	// llm config not found
	//
	// Description: The LLM configuration was not found.
	//
	// en-US: LLM configuration not found
	ErrLLMConfigNotFound error = CustomError{prefix: errLLMPrefix, code: llmConfigNotFound}
	// model grant subject not found
	//
	// Description: The user or organization to grant was not found.
	//
	// en-US: Grant user or organization not found
	ErrLLMConfigModelGrantSubjectNotFound error = CustomError{prefix: errLLMPrefix, code: llmConfigModelGrantSubjectNotFound}
	// model grant already exists
	//
	// Description: The user or organization is already granted access to this model.
	//
	// en-US: The user or organization is already granted access to this model
	ErrLLMConfigModelGrantAlreadyExists error = CustomError{prefix: errLLMPrefix, code: llmConfigModelGrantAlreadyExists}
)
