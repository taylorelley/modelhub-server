package errorx

import "fmt"

const errReqPrefix = "REQ-ERR"

const (
	errBadRequest = iota

	errReqBodyFormat
	errReqBodyEmpty
	errReqBodyTooLarge

	errReqParamMissing
	errReqParamDuplicate
	errReqParamInvalid
	errReqParamOutOfRange
	errReqParamTypeError

	errReqContentTypeUnsupported
	errRateLimitExceeded
	errLimitedIPLocation
	errCaptchaIncorrect
	errTargetNamespaceNotFound
	errTransferSameNamespace
	errTransferTargetExists
	errTransferNotSupported
	errUpstreamConnectionCheckNotSupported
	errUpstreamHealthCheckNotSupported
)

var (
	// --- Req-ERR-xxx: Request related errors ---
	// general bad request error, server cannot process the request
	//
	// Description: The server could not understand the request due to malformed syntax or invalid request message framing.
	//
	// en-US: Bad request
	ErrBadRequest error = CustomError{prefix: errReqPrefix, code: errBadRequest}
	// request body format is incorrect, e.g. invalid JSON
	//
	// Description: The format of the request body is invalid or cannot be parsed. For example, the provided JSON is malformed.
	//
	// en-US: Invalid request body format
	ErrReqBodyFormat error = CustomError{prefix: errReqPrefix, code: errReqBodyFormat}
	// request body is empty but it is required
	//
	// Description: The request body is empty, but this endpoint requires a non-empty body to proceed.
	//
	// en-US: Request body cannot be empty
	ErrReqBodyEmpty error = CustomError{prefix: errReqPrefix, code: errReqBodyEmpty}
	// request body is too large and exceeds a server-defined limit
	//
	// Description: The size of the request body exceeds the server's configured limit for this endpoint.
	//
	// en-US: Request body too large
	ErrReqBodyTooLarge error = CustomError{prefix: errReqPrefix, code: errReqBodyTooLarge}
	// a duplicate request parameter was found
	//
	// Description: A parameter was provided more than once in the request, which is not allowed for this endpoint.
	//
	// en-US: Duplicate request parameter
	ErrReqParamDuplicate error = CustomError{prefix: errReqPrefix, code: errReqParamDuplicate}
	// a request parameter is invalid (e.g. wrong type, out of range)
	//
	// Description: A request parameter is invalid. It may be of the wrong type, outside the allowed range, or a value that is not permissible.
	//
	// en-US: Invalid request parameter
	ErrReqParamInvalid error = CustomError{prefix: errReqPrefix, code: errReqParamInvalid}
	// the 'Content-Type' of the request is not supported
	//
	// Description: The 'Content-Type' of the request is not supported by this endpoint. Please check the API documentation for allowed content types.
	//
	// en-US: Unsupported content type
	ErrReqContentTypeUnsupported = CustomError{prefix: errReqPrefix, code: errReqContentTypeUnsupported}

	// request rate limit exceeded, captcha is required
	//
	// Description: The user has sent too many requests in a given amount of time. Further requests will be blocked until the rate limit resets or a valid captcha is provided.
	//
	// en-US: Too many requests, captcha is required
	ErrRateLimitExceeded = CustomError{prefix: errReqPrefix, code: errRateLimitExceeded}

	// requests from this IP location are restricted, captcha is required
	//
	// Description: Requests originating from this IP location are restricted. To proceed, please complete a captcha verification.
	//
	// en-US: Requests from this IP location are restricted, captcha is required
	ErrLimitedIPLocation = CustomError{prefix: errReqPrefix, code: errLimitedIPLocation}

	// captcha verification failed
	//
	// Description: The provided captcha verification failed. Please try again with a valid captcha.
	//
	// en-US: Captcha verification failed
	ErrCaptchaIncorrect = CustomError{prefix: errReqPrefix, code: errCaptchaIncorrect}

	// the target namespace does not exist
	//
	// Description: The specified target namespace was not found in the system. Please verify the namespace exists before creating or updating the mapping.
	//
	// en-US: Target namespace not found
	ErrTargetNamespaceNotFound = CustomError{prefix: errReqPrefix, code: errTargetNamespaceNotFound}
	// the transfer target namespace is the same as the source namespace
	//
	// Description: The target namespace for transfer is the same as the current namespace. Ownership transfer requires a different namespace.
	//
	// en-US: New namespace must be different from current namespace
	ErrTransferSameNamespace = CustomError{prefix: errReqPrefix, code: errTransferSameNamespace}
	// a repository with the same name already exists in the target namespace
	//
	// Description: A repository with the same name already exists in the target namespace. The transfer cannot proceed because of the naming conflict.
	//
	// en-US: A repository with the same name already exists in the target namespace
	ErrTransferTargetExists = CustomError{prefix: errReqPrefix, code: errTransferTargetExists}
	// the repository is not supported for ownership transfer
	//
	// Description: The repository cannot be transferred because it does not have a hashed path. Only repositories with hashed paths support ownership transfer.
	//
	// en-US: Repository not supported to transfer ownership
	ErrTransferNotSupported = CustomError{prefix: errReqPrefix, code: errTransferNotSupported}
	// the upstream endpoint does not support connection testing
	//
	// Description: The configured upstream endpoint does not support connection testing.
	//
	// en-US: The upstream API does not support connection testing
	ErrUpstreamConnectionCheckNotSupported = CustomError{prefix: errReqPrefix, code: errUpstreamConnectionCheckNotSupported}
	// the upstream endpoint does not support health checks
	//
	// Description: The configured upstream endpoint does not support health checks.
	//
	// en-US: The upstream API does not support health checks
	ErrUpstreamHealthCheckNotSupported = CustomError{prefix: errReqPrefix, code: errUpstreamHealthCheckNotSupported}
)

func BadRequest(originErr error, ext context) error {
	return CustomError{
		prefix:  errReqPrefix,
		code:    errBadRequest,
		err:     originErr,
		context: ext,
	}
}

func ReqBodyFormat(err error, ext context) error {
	return CustomError{
		prefix:  errReqPrefix,
		code:    errReqBodyFormat,
		err:     err,
		context: ext,
	}
}

func ReqParamInvalid(err error, ext context) error {
	return CustomError{
		prefix:  errReqPrefix,
		code:    errReqParamInvalid,
		err:     err,
		context: ext,
	}
}

func TargetNamespaceNotFound(namespace string) error {
	return CustomError{
		prefix:  errReqPrefix,
		code:    errTargetNamespaceNotFound,
		err:     fmt.Errorf("target namespace not found: %s", namespace),
		context: Ctx().Set("target_namespace", namespace),
	}
}
