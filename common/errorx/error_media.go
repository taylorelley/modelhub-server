package errorx

const errMediaPrefix = "MEDIA-ERR"

const (
	codeMediaModerationPending = iota
	codeMediaModerationUnavailable
)

var (
	// Description: The comment is under media moderation and cannot be edited.
	//
	// en-US: The comment is under media moderation and cannot be edited.
	ErrMediaModerationPending error = CustomError{prefix: errMediaPrefix, code: codeMediaModerationPending}

	// Description: The media moderation service is unavailable.
	//
	// en-US: The media moderation service is unavailable.
	ErrMediaModerationUnavailable error = CustomError{prefix: errMediaPrefix, code: codeMediaModerationUnavailable}
)
