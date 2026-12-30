package errorx

const errSensitivePrefix = "SENSITIVE-ERR"

const (
	codeSensitiveInfoNotAllowedErr = iota
)

var (
	// Description: The sensitive information is not allowed.
	//
	// en-US: The sensitive information is not allowed.
	ErrSensitiveInfoNotAllowed error = CustomError{prefix: errSensitivePrefix, code: codeSensitiveInfoNotAllowedErr}
)
