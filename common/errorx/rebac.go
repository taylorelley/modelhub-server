package errorx

const errReBACPrefix = "REBAC-ERR"

const (
	codeReBACNamespacePermissionCreateFailed = iota
	codeReBACNamespacePermissionDeleteFailed
)

var (
	// ErrReBACNamespacePermissionCreateFailed indicates that a namespace permission relationship could not be created.
	//
	// Description: Failed to create the namespace permission relationship.
	//
	// en-US: Failed to create the namespace permission relationship.
	ErrReBACNamespacePermissionCreateFailed error = CustomError{
		prefix: errReBACPrefix,
		code:   codeReBACNamespacePermissionCreateFailed,
	}

	// ErrReBACNamespacePermissionDeleteFailed indicates that a namespace permission relationship could not be deleted.
	//
	// Description: Failed to delete the namespace permission relationship.
	//
	// en-US: Failed to delete the namespace permission relationship.
	ErrReBACNamespacePermissionDeleteFailed error = CustomError{
		prefix: errReBACPrefix,
		code:   codeReBACNamespacePermissionDeleteFailed,
	}
)

// ReBACNamespacePermissionCreateFailed wraps a namespace permission relationship creation failure with optional context.
func ReBACNamespacePermissionCreateFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errReBACPrefix,
		code:    codeReBACNamespacePermissionCreateFailed,
		err:     err,
		context: ctx,
	}
}

// ReBACNamespacePermissionDeleteFailed wraps a namespace permission relationship deletion failure with optional context.
func ReBACNamespacePermissionDeleteFailed(err error, ctx context) error {
	return CustomError{
		prefix:  errReBACPrefix,
		code:    codeReBACNamespacePermissionDeleteFailed,
		err:     err,
		context: ctx,
	}
}
