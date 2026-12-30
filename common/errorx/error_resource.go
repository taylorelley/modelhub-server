package errorx

const errResourcePrefix = "RESOURCE-ERR"

const (
	codeResourceNotFoundErr = iota
	codeResourceUnavailableErr
)

var (
	// Description: The resource was not found.
	//
	// en-US: The resource was not found.
	ErrResourceNotFound error = CustomError{prefix: errResourcePrefix, code: codeResourceNotFoundErr}

	// Description: The resource is temporarily unavailable.
	//
	// en-US: The resource is temporarily unavailable.
	ErrResourceUnavailable error = CustomError{prefix: errResourcePrefix, code: codeResourceUnavailableErr}
)

func ResourceUnavailable(originErr error, ext context) error {
	return CustomError{
		prefix:  errResourcePrefix,
		code:    codeResourceUnavailableErr,
		err:     originErr,
		context: ext,
	}
}
