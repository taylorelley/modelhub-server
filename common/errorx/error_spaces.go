package errorx

const errSpacePrefix = "SPACE-ERR"

const (
	codeGetSpaceDockerTemplatePathFailedErr = iota
	codeSpaceNameAlreadyExistErr
	codeSpaceInitFailedErr
)

var (
	// Description: Failed to get the space Docker template path.
	//
	// en-US: Failed to get the space Docker template path.
	ErrGetSpaceDockerTemplatePathFailed error = CustomError{prefix: errSpacePrefix, code: codeGetSpaceDockerTemplatePathFailedErr}

	// Description: The space name already exists.
	//
	// en-US: The space name already exists.
	ErrSpaceNameAlreadyExist error = CustomError{prefix: errSpacePrefix, code: codeSpaceNameAlreadyExistErr}

	// Description: Failed to initialize the space.
	//
	// en-US: Failed to initialize the space.
	ErrSpaceInitFailed error = CustomError{prefix: errSpacePrefix, code: codeSpaceInitFailedErr}
)
