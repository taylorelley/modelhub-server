package errorx

const errRepoPrefix = "REPO-ERR"

const (
	codeRepoAlreadyExistErr = iota
	codeRepoNameInvalidErr
	codeNamespaceNotFoundErr
	codeRepoNotFoundErr
	codeRepoNoDefaultBranchErr
	codeCodeZipDownloadFailedErr
	codeBatchGetRepoExtraFailedErr
	codeChangePathBlockedErr
	codeSensitiveCheckNotPassedErr
	codeRepoZipDownloadFailedErr
	codeRepoAuthorizationNotFoundErr
)

var (
	// Description: A repository with the same name already exists.
	//
	// en-US: A repository with the same name already exists.
	ErrRepoAlreadyExist error = CustomError{prefix: errRepoPrefix, code: codeRepoAlreadyExistErr}

	// Description: The repository name is invalid.
	//
	// en-US: The repository name is invalid.
	ErrRepoNameInvalid error = CustomError{prefix: errRepoPrefix, code: codeRepoNameInvalidErr}

	// Description: The namespace does not exist.
	//
	// en-US: The namespace does not exist.
	ErrNamespaceNotFound error = CustomError{prefix: errRepoPrefix, code: codeNamespaceNotFoundErr}

	// Description: The repository was not found.
	//
	// en-US: Repository not found
	ErrRepoNotFound error = CustomError{prefix: errRepoPrefix, code: codeRepoNotFoundErr}

	// Description: No revision specified and repository has no default branch. Please specify a revision.
	//
	// en-US: No revision specified. Please specify a revision.
	ErrRepoNoDefaultBranch error = CustomError{prefix: errRepoPrefix, code: codeRepoNoDefaultBranchErr}

	// Description: Failed to download code repository as zip archive.
	//
	// en-US: Failed to download code zip archive
	ErrCodeZipDownloadFailed error = CustomError{prefix: errRepoPrefix, code: codeCodeZipDownloadFailedErr}

	// Description: Failed to download repository as zip archive.
	//
	// en-US: Failed to download repository zip archive
	ErrRepoZipDownloadFailed error = CustomError{prefix: errRepoPrefix, code: codeRepoZipDownloadFailedErr}

	// Description: The repository authorization relationship does not exist.
	//
	// en-US: The repository authorization relationship does not exist.
	ErrRepoAuthorizationNotFound error = CustomError{prefix: errRepoPrefix, code: codeRepoAuthorizationNotFoundErr}

	// Description: Failed to batch get repository extra information.
	//
	// en-US: Failed to batch get repository extra information
	ErrBatchGetRepoExtraFailed error = CustomError{prefix: errRepoPrefix, code: codeBatchGetRepoExtraFailedErr}

	// Description: Cannot change repository path because dependent entities exist. Please remove them first.
	//
	// en-US: Cannot change repository path because the following dependent entities exist: {{.entity}}. Please remove them first.
	ErrChangePathBlocked error = CustomError{prefix: errRepoPrefix, code: codeChangePathBlockedErr}

	// Description: The repository cannot be made public because the compliance scan has not passed.
	//
	// en-US: Compliance scan not passed, cannot make repository public.
	ErrSensitiveCheckNotPassed error = CustomError{prefix: errRepoPrefix, code: codeSensitiveCheckNotPassedErr}
)

// RepoNotFound creates a REPO-ERR-3 error with context.
func RepoNotFound(err error, ctx context) error {
	return CustomError{prefix: errRepoPrefix, code: codeRepoNotFoundErr, err: err, context: ctx}
}

// RepoNoDefaultBranch creates a REPO-ERR-4 error.
func RepoNoDefaultBranch(ctx context) error {
	return CustomError{prefix: errRepoPrefix, code: codeRepoNoDefaultBranchErr, context: ctx}
}

// CodeZipDownloadFailed creates a REPO-ERR-5 error with context.
func CodeZipDownloadFailed(err error, ctx context) error {
	return CustomError{prefix: errRepoPrefix, code: codeCodeZipDownloadFailedErr, err: err, context: ctx}
}

// RepoZipDownloadFailed creates a REPO-ERR-9 error with context.
func RepoZipDownloadFailed(err error, ctx context) error {
	return CustomError{prefix: errRepoPrefix, code: codeRepoZipDownloadFailedErr, err: err, context: ctx}
}

// BatchGetRepoExtraFailed creates a REPO-ERR-6 error.
func BatchGetRepoExtraFailed(err error) error {
	return CustomError{prefix: errRepoPrefix, code: codeBatchGetRepoExtraFailedErr, err: err}
}

// ChangePathBlocked creates a REPO-ERR-7 error with context.
func ChangePathBlocked(err error, ctx context) error {
	return CustomError{prefix: errRepoPrefix, code: codeChangePathBlockedErr, err: err, context: ctx}
}

// SensitiveCheckNotPassed creates a REPO-ERR-7 error with context.
func SensitiveCheckNotPassed(err error, ctx context) error {
	return CustomError{prefix: errRepoPrefix, code: codeSensitiveCheckNotPassedErr, err: err, context: ctx}
}
