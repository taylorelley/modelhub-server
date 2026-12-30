package errorx

import (
	"errors"
)

const errAuthPrefix = "AUTH-ERR"

const (
	unauthorized = iota
	userNotFound
	forbidden
	noEmail
	invalidJWT
	invalidAuthHeader
	notAdmin
	userNotMatch
	needUUID
	needAPIKey
	userPhoneNotVerified
	needAccessToken
	quotaExceeded
	//need old token, often reported when user refresh token
	needOldToken
	noSourceTransferPermission
	noTargetTransferPermission
	userEmailNotVerified
	// accountBanned identifies a banned user account.
	accountBanned
	accountClosed
)

var (
	// --- Auth-ERR-xxxx: User and Permission related errors ---

	// not allowed for anoymous user (need to login first)
	//
	// Description: The user is not logged in. Please log in to access this resource.
	//
	// en-US: Unauthorized
	ErrUnauthorized error = CustomError{prefix: errAuthPrefix, code: unauthorized}

	// cannot find corresponding user
	//
	// Description: The user account specified could not be found.
	//
	// en-US: User not found, please login first
	ErrUserNotFound error = CustomError{prefix: errAuthPrefix, code: userNotFound}

	// not enough permission for current user
	//
	// Description: The current user does not have sufficient permissions to perform this action.
	//
	// en-US: Access forbidden, insufficient permissions
	ErrForbidden error = CustomError{prefix: errAuthPrefix, code: forbidden}

	// user account has no email address
	//
	// Description: The user's account does not have an associated email address, which is required for this operation.
	//
	// en-US: Email address is required, please set your email first
	ErrNoEmail error = CustomError{prefix: errAuthPrefix, code: noEmail}

	// provided JWT is invalid or expired
	//
	// Description: The authentication token (JWT) is malformed, invalid, or has expired. Please log in again.
	//
	// en-US: Invalid JWT token
	ErrInvalidJWT error = CustomError{prefix: errAuthPrefix, code: invalidJWT}

	// authorization header is invalid or malformed
	//
	// Description: The Authorization header is missing or incorrectly formatted. It should typically be in the format 'Bearer {token}'.
	//
	// en-US: Invalid authorization header
	ErrInvalidAuthHeader error = CustomError{prefix: errAuthPrefix, code: invalidAuthHeader}

	// user is not an administrator
	//
	// Description: This operation requires administrator privileges, but the current user is not an administrator.
	//
	// en-US: Only admin user can access
	ErrUserNotAdmin error = CustomError{prefix: errAuthPrefix, code: notAdmin}

	// authenticated user does not match the target user
	//
	// Description: You can only perform this action on your own account.
	//
	// en-US: User not match, try to query user account not owned
	ErrUserNotMatch error = CustomError{prefix: errAuthPrefix, code: userNotMatch}

	// request is missing user UUID
	//
	// Description: The request must include the user's UUID in the header or body to identify the target account.
	//
	// en-US: UUID is required to identify user account
	ErrNeedUUID error = CustomError{prefix: errAuthPrefix, code: needUUID} // need uuid in request header or body to identify user account

	// request is missing API Key
	//
	// Description: The request must include an API Key in the header or body for authentication.
	//
	// en-US: Need API key for authentication
	ErrNeedAPIKey error = CustomError{prefix: errAuthPrefix, code: needAPIKey} // need api key in request header or body to identify user account
	// user phone number not verified
	//
	// Description: Your phone number has not been verified yet. Please verify your phone number before making any requests.
	//
	// en-US: Phone number not verified
	ErrUserPhoneNotVerified error = CustomError{prefix: errAuthPrefix, code: userPhoneNotVerified}
	// request must be authenticated with an access token
	//
	// Description: The request must be authenticated with an access token.
	//
	// en-US: Need access token for authentication
	ErrNeedAccessToken error = CustomError{prefix: errAuthPrefix, code: needAccessToken}

	// request quota limit exceeded
	//
	// Description: The request quota limit has been exceeded.
	//
	// en-US: Request quota limit exceeded
	ErrQuotaExceeded error = CustomError{prefix: errAuthPrefix, code: quotaExceeded}

	// refresh request is missing old token
	//
	// Description: Refreshing a token requires the old token.
	//
	// en-US: old token is required to refresh token
	ErrNeedOldToken error = CustomError{prefix: errAuthPrefix, code: needOldToken}
	// users do not have permission to transfer repo from the source namespace
	//
	// Description: The user does not have write permission on the source namespace and cannot transfer the repository away from it.
	//
	// en-US: Users do not have permission to transfer repo from this namespace
	ErrNoSourceTransferPermission = CustomError{prefix: errAuthPrefix, code: noSourceTransferPermission}
	// users do not have permission to transfer repo to the target namespace
	//
	// Description: The user does not have write permission on the target namespace and cannot transfer the repository to it.
	//
	// en-US: Users do not have permission to transfer repo to this namespace
	ErrNoTargetTransferPermission = CustomError{prefix: errAuthPrefix, code: noTargetTransferPermission}
	// user email address is not set
	//
	// Description: The email address is not set. Please set your email address before making this request.
	//
	// en-US: Email address not set
	ErrUserEmailNotVerified error = CustomError{prefix: errAuthPrefix, code: userEmailNotVerified}

	// user account is banned
	//
	// Description: The user account is banned and cannot log in or use its credentials.
	//
	// en-US: Account is banned
	ErrAccountBanned = CustomError{prefix: errAuthPrefix, code: accountBanned}

	// Description: The user account has been closed and cannot sign in.
	//
	// en-US: Account closed
	ErrAccountClosed = CustomError{prefix: errAuthPrefix, code: accountClosed}
)

/*
func ErrUnauthorized() errAuth {
	return errUnauthorized
}

func ErrUserNotFound() errAuth {
	return errUserNotFound
}

func ErrPermissionDenied() errAuth {
	return errPermissionDenied
}

func ErrForbidden() errAuth {
	return errForbidden
}
*/

func InvalidJWT(err error, errCtx context) error {
	customErr := CustomError{
		prefix:  errAuthPrefix,
		code:    invalidJWT,
		err:     err,
		context: errCtx,
	}
	return customErr
}

func InvalidAuthHeader(err error, errCtx context) error {
	return CustomError{
		prefix:  errAuthPrefix,
		code:    invalidAuthHeader,
		err:     err,
		context: errCtx,
	}
}

func UserNotFound(err error, errCtx context) error {
	return CustomError{
		prefix:  errAuthPrefix,
		code:    userNotFound,
		err:     err,
		context: errCtx,
	}
}

func UserNotMatch(err error, errCtx context) error {
	return CustomError{
		prefix:  errAuthPrefix,
		code:    userNotMatch,
		err:     err,
		context: errCtx,
	}
}

func NeedUUID(err error, errCtx context) error {
	return CustomError{
		prefix:  errAuthPrefix,
		code:    needUUID,
		err:     err,
		context: errCtx,
	}
}

func NeedAPIKey(err error, errCtx context) error {
	return CustomError{
		prefix:  errAuthPrefix,
		code:    needAPIKey,
		err:     err,
		context: errCtx,
	}
}

func UserNotAdmin(err error, errCtx context) error {
	return CustomError{
		prefix:  errAuthPrefix,
		code:    notAdmin,
		err:     err,
		context: errCtx,
	}
}

func Forbidden(err error, errCtx context) error {
	return CustomError{
		prefix:  errAuthPrefix,
		code:    forbidden,
		err:     err,
		context: errCtx,
	}
}

func NoEmail(err error, errCtx context) error {
	return CustomError{
		prefix:  errAuthPrefix,
		code:    noEmail,
		err:     err,
		context: errCtx,
	}
}

func Unauthorized(err error, errCtx context) error {
	return CustomError{
		prefix:  errAuthPrefix,
		code:    unauthorized,
		err:     err,
		context: errCtx,
	}
}

// ErrForbiddenMsg returns a new ErrForbidden with extra message
func ErrForbiddenMsg(msg string) error {

	return CustomError{
		prefix:  errAuthPrefix,
		code:    forbidden,
		err:     errors.New(msg),
		context: nil,
	}
}

func NeedOldToken(err error, errCtx context) error {
	return CustomError{
		prefix:  errAuthPrefix,
		code:    needOldToken,
		err:     err,
		context: errCtx,
	}
}
