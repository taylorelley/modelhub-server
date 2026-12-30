package errorx

const errMCPGatewayPrefix = "MCPGW-ERR"

const (
	gatewayMCPServerNameAlreadyExists = iota
	gatewayMCPServerInvalidName
	gatewayMCPServerBackendSourceInvalid
)

var (
	// MCP server with the same name already exists in the gateway
	//
	// Description: An MCP server with this name already exists in the gateway.
	//
	// en-US: MCP server with the same name already exists: {{.server_name}}
	ErrGatewayMCPServerNameAlreadyExists error = CustomError{prefix: errMCPGatewayPrefix, code: gatewayMCPServerNameAlreadyExists}
	// MCP server name is invalid
	//
	// Description: The MCP server name does not meet naming requirements.
	//
	// en-US: invalid MCP server name: must start with a letter or digit, contain only letters, digits, underscores, or hyphens, and be at most 32 characters
	ErrGatewayMCPServerInvalidName error = CustomError{prefix: errMCPGatewayPrefix, code: gatewayMCPServerInvalidName}
	// MCP server backend source is invalid
	//
	// Description: Exactly one MCP server backend source must be provided.
	//
	// en-US: exactly one of url or svc_name must be provided
	ErrGatewayMCPServerBackendSourceInvalid error = CustomError{prefix: errMCPGatewayPrefix, code: gatewayMCPServerBackendSourceInvalid}
)

func GatewayMCPServerNameAlreadyExists(err error, ctx context) error {
	return CustomError{
		prefix:  errMCPGatewayPrefix,
		context: ctx,
		err:     err,
		code:    int(gatewayMCPServerNameAlreadyExists),
	}
}
