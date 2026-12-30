package errorx

import (
	"database/sql"
	"errors"
	"strings"
)

// used to check error type

const errSysPrefix = "SYS-ERR"

const (
	// --- SYS-ERR-xxx: System / Service exceptions ---
	internalServerError = iota
	remoteServiceFail
	// When select in DB, encounter connection failure or other error
	databaseFailure
	// Replace sql.ErrNoRows
	databaseNoRows
	databaseDuplicateKey

	lfsNotFound

	lastOrgAdmin

	cannotPromoteSelfToAdmin
	cannotSetRepoVisibility
	lastAccountAdmin
	adminRoleInUse
	adminRoleSelectionExpired
)

var (
	// --- SYS-ERR-xxx: System / Service exceptions ---
	// a generic, unexpected server-side error occurred
	//
	// Description: An unexpected condition was encountered on the server that prevented it from fulfilling the request. This is a catch-all for unhandled exceptions, such as marshalling errors or type conversion failures.
	//
	// en-US: Internal Server Error
	ErrInternalServerError error = CustomError{prefix: errSysPrefix, code: internalServerError}
	// a call to a remote or downstream service failed
	//
	// Description: A request to a dependent downstream or external service failed. This is a generic error that should be converted to a more specific error in the calling component.
	//
	// en-US: Remote service call failed
	ErrRemoteServiceFail = CustomError{prefix: errSysPrefix, code: remoteServiceFail}
	// a generic database operation failed
	//
	// Description: An unhandled or unexpected error occurred during a database operation, such as a lost connection (`sql.ErrConnDone`).
	//
	// en-US: Database operation failed
	ErrDatabaseFailure = CustomError{prefix: errSysPrefix, code: databaseFailure}
	// a database query returned no results when one was expected
	//
	// Description: A database query that was expected to return at least one row found no matching records. This is a system-level wrapper for `sql.ErrNoRows`.
	//
	// en-US: Record not found in database
	ErrDatabaseNoRows = CustomError{prefix: errSysPrefix, code: databaseNoRows}
	// a database write operation violated a unique key constraint
	//
	// Description: An `INSERT` or `UPDATE` operation failed because it would have created a duplicate value in a column with a unique constraint.
	//
	// en-US: Duplicate entry for key
	ErrDatabaseDuplicateKey = CustomError{prefix: errSysPrefix, code: databaseDuplicateKey}
	// the LFS (Large File Storage) service is not configured or found
	//
	// Description: The system could not find or connect to the configured LFS service. This indicates a system configuration issue.
	//
	// en-US: LFS service not found
	ErrLFSNotFound = CustomError{prefix: errSysPrefix, code: lfsNotFound}
	// cannot remove the last administrator of an organization
	//
	// Description: The requested action to remove a user's admin role is prohibited because they are the sole administrator of an organization. This prevents the organization from being locked.
	//
	// en-US: Cannot remove the last administrator of the organization
	ErrLastOrgAdmin = CustomError{prefix: errSysPrefix, code: lastOrgAdmin}
	// cannot promote yourself to admin
	//
	// Description: The requested action to promote yourself to an administrator is prohibited.
	//
	// en-US: Cannot promote yourself to admin
	ErrCannotPromoteSelfToAdmin = CustomError{prefix: errSysPrefix, code: cannotPromoteSelfToAdmin}
	// Forbid changing repository visibility setting
	//
	// Description: The requested action to change the visibility setting of a repository is prohibited. Because sensitive check not passed.
	//
	// en-US: Forbid changing repository visibility setting
	ErrCannotSetRepoVisibility = CustomError{prefix: errSysPrefix, code: cannotSetRepoVisibility}
	// ErrLastAccountAdmin protects the last administrator who can sign in and manage administrators.
	// en-US: Cannot perform this operation: at least one user must be able to sign in and manage administrators.
	ErrLastAccountAdmin = CustomError{prefix: errSysPrefix, code: lastAccountAdmin}
	// ErrAdminRoleInUse prevents deletion while an administrator still holds the role.
	// en-US: This role is still assigned to administrators. Remove their assignments before deleting it.
	ErrAdminRoleInUse = CustomError{prefix: errSysPrefix, code: adminRoleInUse}
	// ErrAdminRoleSelectionExpired indicates that the selected role definition no longer exists.
	ErrAdminRoleSelectionExpired = CustomError{prefix: errSysPrefix, code: adminRoleSelectionExpired}
)

// Used in DB to convert db error to custom error
//
// Add new error in future
func HandleDBError(err error, ctx map[string]interface{}) error {
	if err == nil {
		return nil
	}
	customErr := CustomError{
		prefix:  errSysPrefix,
		context: ctx,
		err:     err,
	}
	if errors.Is(err, sql.ErrNoRows) {
		customErr.code = int(databaseNoRows)
		return customErr
	} else if strings.Contains(err.Error(), "duplicate key value") {
		customErr.code = int(databaseDuplicateKey)
		return customErr
	} else {
		customErr.code = int(databaseFailure)
		return customErr
	}
}

func DuplicateKey(err error, ctx context) error {
	if err == nil {
		return nil
	}
	customErr := CustomError{
		prefix:  errSysPrefix,
		context: ctx,
		err:     err,
		code:    int(databaseDuplicateKey),
	}
	return customErr
}

func InternalServerError(err error, ctx context) error {
	if err == nil {
		return nil
	}
	customErr := CustomError{
		prefix:  errSysPrefix,
		code:    internalServerError,
		err:     err,
		context: ctx,
	}
	return customErr
}

// Used to convert service error to custom error
func RemoteSvcFail(err error, ctx context) error {
	if err == nil {
		return nil
	}
	customErr := CustomError{
		prefix:  errSysPrefix,
		context: ctx,
		code:    int(remoteServiceFail),
		err:     err,
	}
	return customErr
}

func LFSNotFound(err error, ctx context) error {
	if err == nil {
		return nil
	}
	customErr := CustomError{
		prefix:  errSysPrefix,
		context: ctx,
		code:    int(lfsNotFound),
		err:     err,
	}
	return customErr
}

func LastOrgAdmin(err error, ctx context) error {
	if err == nil {
		return nil
	}
	return CustomError{
		prefix:  errSysPrefix,
		err:     err,
		code:    lastOrgAdmin,
		context: ctx,
	}
}

func CannotPromoteSelfToAdmin(err error, ctx context) error {
	if err == nil {
		return nil
	}
	return CustomError{
		prefix:  errSysPrefix,
		err:     err,
		code:    cannotPromoteSelfToAdmin,
		context: ctx,
	}
}

func CannotSetRepoVisibility(err error, ctx context) error {
	if err == nil {
		return nil
	}
	return CustomError{
		prefix:  errSysPrefix,
		err:     err,
		code:    cannotSetRepoVisibility,
		context: ctx,
	}
}
