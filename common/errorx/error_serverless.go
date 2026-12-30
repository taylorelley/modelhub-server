package errorx

const errServerlessPrefix = "SERVERLESS-ERR"

const (
	codeStrategyTypeErr = iota
	codeDeployNotFoundErr
	codeDeployStatusNotMatchErr
	codeDeployMaxReplicaErr
	codeRevisionNotFoundErr
	codeInvalidPercentErr
	codeCommitIDEmptyErr
	codeTrafficInvalidErr
	codeInvalidCommitIDErr
	codeUpdateFailedErr
)

var (
	// Description: The request parameter does not match the server requirements, and the server cannot process the request.
	//
	// en-US: The strategy type is not supported.
	ErrStrategyTypeErr error = CustomError{prefix: errServerlessPrefix, code: codeStrategyTypeErr}

	// Description: The deploy not found.
	//
	// en-US: The deploy not found.
	ErrDeployNotFoundErr error = CustomError{prefix: errServerlessPrefix, code: codeDeployNotFoundErr}

	// Description: The deploy status not match.
	//
	// en-US: The deploy status not match.
	ErrDeployStatusNotMatchErr error = CustomError{prefix: errServerlessPrefix, code: codeDeployStatusNotMatchErr}

	// Description: The deploy max replica not match.
	//
	// en-US: The deploy max replica not match.
	ErrDeployMaxReplicaErr error = CustomError{prefix: errServerlessPrefix, code: codeDeployMaxReplicaErr}

	// Description: The revision not found.
	//
	// en-US: The revision not found.
	ErrRevisionNotFound error = CustomError{prefix: errServerlessPrefix, code: codeRevisionNotFoundErr}

	// Description: The percent not match.
	//
	// en-US: The percent not match.
	ErrInvalidPercent error = CustomError{prefix: errServerlessPrefix, code: codeInvalidPercentErr}

	// Description: The commit id is empty.
	//
	// en-US: The commit id is empty.
	ErrCommitIDEmpty error = CustomError{prefix: errServerlessPrefix, code: codeCommitIDEmptyErr}

	// Description: The commit id is invalid.
	//
	// en-US: The commit id is invalid.
	ErrInvalidCommitID error = CustomError{prefix: errServerlessPrefix, code: codeInvalidCommitIDErr}

	// Description: The traffic percent is invalid.
	//
	// en-US: The traffic percent is invalid.
	ErrTrafficInvalid error = CustomError{prefix: errServerlessPrefix, code: codeTrafficInvalidErr}

	//Description: no other valid revision except
	//
	//en-US: no other valid revision except
	ErrNoOtherValidRevision error = CustomError{prefix: errServerlessPrefix, code: codeTrafficInvalidErr}
)

// ServerlessUpdateFailed wraps an error raised while updating a Serverless
// deploy so the API layer returns a stable SERVERLESS-ERR-9 code. The
// original error is kept both in the wrapped error chain (for logging and
// errors.Is) and in the error context (for the response payload).
func ServerlessUpdateFailed(originErr error, ext context) error {
	return CustomError{
		prefix:  errServerlessPrefix,
		code:    codeUpdateFailedErr,
		err:     originErr,
		context: ext,
	}
}
