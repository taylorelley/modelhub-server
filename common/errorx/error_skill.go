package errorx

const errSkillPrefix = "SKILL-ERR"

const (
	skillNotFound = iota
	skillVersionNotFound
	skillPublishFailed
	skillDownloadFailed
	skillResolveFailed
	skillUserNotFound
	skillVersionCreateFailed
	skillVersionUpdateFailed
	skillPublishFileCountExceeded
	skillPublishFileSizeExceeded
)

var (
	// skill not found
	//
	// Description: The requested skill could not be found.
	//
	// en-US: Skill not found
	ErrSkillNotFound error = CustomError{prefix: errSkillPrefix, code: skillNotFound}

	// skill version not found
	//
	// Description: The requested skill version could not be found.
	//
	// en-US: Skill version not found
	ErrSkillVersionNotFound error = CustomError{prefix: errSkillPrefix, code: skillVersionNotFound}

	// skill publish failed
	//
	// Description: Failed to publish the skill.
	//
	// en-US: Failed to publish skill
	ErrSkillPublishFailed error = CustomError{prefix: errSkillPrefix, code: skillPublishFailed}

	// skill download failed
	//
	// Description: Failed to download the skill archive.
	//
	// en-US: Failed to download skill
	ErrSkillDownloadFailed error = CustomError{prefix: errSkillPrefix, code: skillDownloadFailed}

	// skill resolve failed
	//
	// Description: Failed to resolve the skill.
	//
	// en-US: Failed to resolve skill
	ErrSkillResolveFailed error = CustomError{prefix: errSkillPrefix, code: skillResolveFailed}

	// user not found for skill operation
	//
	// Description: The user associated with the skill operation could not be found.
	//
	// en-US: User not found for skill operation
	ErrSkillUserNotFound error = CustomError{prefix: errSkillPrefix, code: skillUserNotFound}

	// skill version create failed
	//
	// Description: Failed to create skill version record.
	//
	// en-US: Failed to create skill version
	ErrSkillVersionCreateFailed error = CustomError{prefix: errSkillPrefix, code: skillVersionCreateFailed}

	// skill version update failed
	//
	// Description: Failed to update skill version record.
	//
	// en-US: Failed to update skill version
	ErrSkillVersionUpdateFailed error = CustomError{prefix: errSkillPrefix, code: skillVersionUpdateFailed}

	// publish file count exceeds limit
	//
	// Description: The number of files in the skill publish request exceeds the allowed limit.
	//
	// en-US: Too many files in skill publish request
	ErrSkillPublishFileCountExceeded error = CustomError{prefix: errSkillPrefix, code: skillPublishFileCountExceeded}

	// publish file size exceeds limit
	//
	// Description: The total size of files in the skill publish request exceeds the allowed limit.
	//
	// en-US: Total file size too large in skill publish request
	ErrSkillPublishFileSizeExceeded error = CustomError{prefix: errSkillPrefix, code: skillPublishFileSizeExceeded}
)

func SkillNotFound(err error, errCtx context) error {
	return CustomError{
		prefix:  errSkillPrefix,
		code:    skillNotFound,
		err:     err,
		context: errCtx,
	}
}

func SkillVersionNotFound(err error, errCtx context) error {
	return CustomError{
		prefix:  errSkillPrefix,
		code:    skillVersionNotFound,
		err:     err,
		context: errCtx,
	}
}

func SkillPublishFailed(err error, errCtx context) error {
	return CustomError{
		prefix:  errSkillPrefix,
		code:    skillPublishFailed,
		err:     err,
		context: errCtx,
	}
}

func SkillDownloadFailed(err error, errCtx context) error {
	return CustomError{
		prefix:  errSkillPrefix,
		code:    skillDownloadFailed,
		err:     err,
		context: errCtx,
	}
}

func SkillResolveFailed(err error, errCtx context) error {
	return CustomError{
		prefix:  errSkillPrefix,
		code:    skillResolveFailed,
		err:     err,
		context: errCtx,
	}
}

func SkillUserNotFound(err error, errCtx context) error {
	return CustomError{
		prefix:  errSkillPrefix,
		code:    skillUserNotFound,
		err:     err,
		context: errCtx,
	}
}

func SkillVersionCreateFailed(err error, errCtx context) error {
	return CustomError{
		prefix:  errSkillPrefix,
		code:    skillVersionCreateFailed,
		err:     err,
		context: errCtx,
	}
}

func SkillVersionUpdateFailed(err error, errCtx context) error {
	return CustomError{
		prefix:  errSkillPrefix,
		code:    skillVersionUpdateFailed,
		err:     err,
		context: errCtx,
	}
}

func SkillPublishFileCountExceeded(maxCount, actualCount int) error {
	return CustomError{
		prefix: errSkillPrefix,
		code:   skillPublishFileCountExceeded,
		context: context{
			"max_count":    maxCount,
			"actual_count": actualCount,
		},
	}
}

func SkillPublishFileSizeExceeded(maxSize, actualSize int64) error {
	return CustomError{
		prefix: errSkillPrefix,
		code:   skillPublishFileSizeExceeded,
		context: context{
			"max_size":    maxSize,
			"actual_size": actualSize,
		},
	}
}
