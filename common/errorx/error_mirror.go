package errorx

const errMirrorPrefix = "MIRROR-ERR"

const (
	mirrorSourceConflict = iota
	mirrorRepoSyncing
	mirrorRepoSyncFailed
	mirrorTaskStateInvalid
	mirrorRepoSyncCanceled
	mirrorSourceRepoAuthInvalid
	sourceNamespaceMappingExists
	sourceNamespaceMappingNotFound
	mirrorSourceURLInvalid
	mirrorTargetConflict
)

var (
	// ErrMirrorSourceConflict mirror source conflicts with an existing target repository mirror
	//
	// Description: The target repository already has another mirror source.
	//
	// en-US: The target repository already has another mirror source.
	ErrMirrorSourceConflict error = CustomError{prefix: errMirrorPrefix, code: mirrorSourceConflict}

	// ErrMirrorRepoSyncing indicates repository Git data is not ready because synchronization is active.
	//
	// Description: Repository synchronization is in progress.
	//
	// en-US: Repository synchronization is in progress.
	ErrMirrorRepoSyncing error = CustomError{prefix: errMirrorPrefix, code: mirrorRepoSyncing}

	// ErrMirrorRepoSyncFailed indicates repository synchronization failed and Git data could not be retrieved.
	//
	// Description: Repository synchronization failed and Git data could not be retrieved.
	//
	// en-US: Repository synchronization failed.
	ErrMirrorRepoSyncFailed error = CustomError{prefix: errMirrorPrefix, code: mirrorRepoSyncFailed}

	// ErrMirrorTaskStateInvalid indicates that the current mirror task state is inconsistent with its execution status.
	//
	// Description: The current mirror task state is inconsistent with its execution status and cannot be determined reliably.
	//
	// en-US: The mirror task state is invalid.
	ErrMirrorTaskStateInvalid error = CustomError{prefix: errMirrorPrefix, code: mirrorTaskStateInvalid}

	// ErrMirrorRepoSyncCanceled indicates repository synchronization was canceled before Git data became available.
	//
	// Description: Repository synchronization was canceled before Git data became available.
	//
	// en-US: Repository synchronization was canceled.
	ErrMirrorRepoSyncCanceled error = CustomError{prefix: errMirrorPrefix, code: mirrorRepoSyncCanceled}

	// ErrMirrorSourceRepoAuthInvalid indicates invalid source repository authentication information.
	//
	// Description: Source repository authentication information is invalid.
	//
	// en-US: Source repository authentication information is invalid.
	ErrMirrorSourceRepoAuthInvalid error = CustomError{prefix: errMirrorPrefix, code: mirrorSourceRepoAuthInvalid}

	// ErrSourceNamespaceMappingExists indicates that the source namespace already has a mapping.
	//
	// Description: The source namespace already has a mapping.
	//
	// en-US: The source namespace already has a mapping.
	ErrSourceNamespaceMappingExists error = CustomError{prefix: errMirrorPrefix, code: sourceNamespaceMappingExists}

	// ErrSourceNamespaceMappingNotFound indicates that the source namespace mapping does not exist.
	//
	// Description: The source namespace mapping does not exist.
	//
	// en-US: The source namespace mapping does not exist.
	ErrSourceNamespaceMappingNotFound error = CustomError{prefix: errMirrorPrefix, code: sourceNamespaceMappingNotFound}

	// ErrMirrorSourceURLInvalid indicates that the mirror source URL is invalid or unsupported.
	//
	// Description: The mirror source URL is invalid or unsupported.
	//
	// en-US: The mirror source URL is invalid or unsupported.
	ErrMirrorSourceURLInvalid error = CustomError{prefix: errMirrorPrefix, code: mirrorSourceURLInvalid}

	// ErrMirrorTargetConflict indicates that the target no longer satisfies the mirror import requirements.
	//
	// Description: The mirror target is incompatible with the requested import.
	//
	// en-US: The mirror target is incompatible with the requested import.
	ErrMirrorTargetConflict error = CustomError{prefix: errMirrorPrefix, code: mirrorTargetConflict}
)

// MirrorSourceConflict wraps a mirror source conflict with optional context.
func MirrorSourceConflict(err error, ctx context) error {
	return CustomError{
		prefix:  errMirrorPrefix,
		context: ctx,
		err:     err,
		code:    int(mirrorSourceConflict),
	}
}

// MirrorRepoSyncing wraps an active repository synchronization result with optional context.
func MirrorRepoSyncing(err error, ctx context) error {
	return CustomError{prefix: errMirrorPrefix, context: ctx, err: err, code: int(mirrorRepoSyncing)}
}

// MirrorRepoSyncFailed wraps a terminal repository synchronization result with optional context.
func MirrorRepoSyncFailed(err error, ctx context) error {
	return CustomError{prefix: errMirrorPrefix, context: ctx, err: err, code: int(mirrorRepoSyncFailed)}
}

// MirrorTaskStateInvalid wraps an inconsistent task state with optional context.
func MirrorTaskStateInvalid(err error, ctx context) error {
	return CustomError{prefix: errMirrorPrefix, context: ctx, err: err, code: int(mirrorTaskStateInvalid)}
}

// MirrorRepoSyncCanceled wraps a canceled repository synchronization result with optional context.
func MirrorRepoSyncCanceled(err error, ctx context) error {
	return CustomError{prefix: errMirrorPrefix, context: ctx, err: err, code: int(mirrorRepoSyncCanceled)}
}

// MirrorSourceRepoAuthInvalid wraps invalid source repository authentication information with optional context.
func MirrorSourceRepoAuthInvalid(err error, ctx context) error {
	return CustomError{prefix: errMirrorPrefix, context: ctx, err: err, code: int(mirrorSourceRepoAuthInvalid)}
}

// SourceNamespaceMappingExists wraps an existing source namespace mapping with optional context.
func SourceNamespaceMappingExists(err error, ctx context) error {
	return CustomError{prefix: errMirrorPrefix, context: ctx, err: err, code: int(sourceNamespaceMappingExists)}
}

// SourceNamespaceMappingNotFound wraps a missing source namespace mapping with optional context.
func SourceNamespaceMappingNotFound(err error, ctx context) error {
	return CustomError{prefix: errMirrorPrefix, context: ctx, err: err, code: int(sourceNamespaceMappingNotFound)}
}

// MirrorSourceURLInvalid wraps an invalid or unsupported mirror source URL with optional context.
func MirrorSourceURLInvalid(err error, ctx context) error {
	return CustomError{prefix: errMirrorPrefix, context: ctx, err: err, code: int(mirrorSourceURLInvalid)}
}
