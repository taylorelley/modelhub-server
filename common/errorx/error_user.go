package errorx

import (
	"errors"
	"fmt"
)

const errUserPrefix = "USER-ERR"

const (
	needPhone = iota
	needDifferentPhone
	phoneAlreadyExistsInSSO
	forbidChangePhone
	failedToUpdatePhone
	forbidSendPhoneVerifyCodeFrequently
	failedSendPhoneVerifyCode
	phoneVerifyCodeExpiredOrNotFound
	phoneVerifyCodeInvalid
	verificationCodeRequired
	verificationCodeLengthInvalid
	invalidPhoneNumber
	usernameExists
	emailExists
	adminUserCannotBeDeleted
	userHasOrganizations
	userHasDeployments
	userHasBills
	userEmailEmpty
	uuidConflict
	namespaceAlreadyExists
	tagIDsNotExist
	// Identity codes are appended to preserve the existing user error codes.
	identityInput
	identityNotFound
	identityConflict
	identityThrottled
	identityUnavailable
	identityRejected
	identityInitializationTimeout
	identityResultPending
	identityExpired
	apiKeyLimitReached
	accessTokenLimitReached
	accessTokenNameExists
)

var (
	// phone number is required
	//
	// Description: The request must include a phone number in the header or body to identify the target account.
	//
	// en-US: Phone number is required
	ErrNeedPhone error = CustomError{prefix: errUserPrefix, code: needPhone}
	// new phone number must be different from current phone number
	//
	// Description: The new phone number must be different from the current phone number.
	//
	// en-US: New phone number must be different from current phone number
	ErrNeedDifferentPhone error = CustomError{prefix: errUserPrefix, code: needDifferentPhone}
	// new phone number already exists in sso service
	//
	// Description: The new phone number already exists in sso service.
	//
	// en-US: New phone number already exists in sso service
	ErrPhoneAlreadyExistsInSSO error = CustomError{prefix: errUserPrefix, code: phoneAlreadyExistsInSSO}
	// forbid change phone number
	//
	// Description: The phone number cannot be changed.
	//
	// en-US: Forbid change phone number
	ErrForbidChangePhone error = CustomError{prefix: errUserPrefix, code: forbidChangePhone}
	// failed to update phone number
	//
	// Description: Failed to update phone number.
	//
	// en-US: Failed to update phone number
	ErrFailedToUpdatePhone error = CustomError{prefix: errUserPrefix, code: failedToUpdatePhone}
	// forbid send phone verify code frequently
	//
	// Description: Send phone verify code frequently.
	//
	// en-US: Forbid send phone verify code frequently
	ErrForbidSendPhoneVerifyCodeFrequently error = CustomError{prefix: errUserPrefix, code: forbidSendPhoneVerifyCodeFrequently}
	// failed to send phone verify code
	//
	// Description: Failed to send phone verify code.
	//
	// en-US: Failed to send phone verify code
	ErrFailedSendPhoneVerifyCode error = CustomError{prefix: errUserPrefix, code: failedSendPhoneVerifyCode}
	// phone verify code expired or not found
	//
	// Description: Phone verify code expired or not found.
	//
	// en-US: Phone verify code expired or not found
	ErrPhoneVerifyCodeExpiredOrNotFound error = CustomError{prefix: errUserPrefix, code: phoneVerifyCodeExpiredOrNotFound}
	// phone verify code is invalid
	//
	// Description: Phone verify code is invalid.
	//
	// en-US: Phone verify code is invalid
	ErrPhoneVerifyCodeInvalid error = CustomError{prefix: errUserPrefix, code: phoneVerifyCodeInvalid}

	// verification code can not be empty
	//
	// Description: Verification code can not be empty.
	//
	// en-US: Verification code can not be empty
	ErrVerificationCodeRequired error = CustomError{prefix: errUserPrefix, code: verificationCodeRequired}
	// verification code length must be 6
	//
	// Description: Verification code length must be 6.
	//
	// en-US: Verification code length must be 6
	ErrVerificationCodeLength error = CustomError{prefix: errUserPrefix, code: verificationCodeLengthInvalid}
	// invalid phone number
	//
	// Description: Invalid phone number.
	//
	// en-US: Invalid phone number
	ErrInvalidPhoneNumber error = CustomError{prefix: errUserPrefix, code: invalidPhoneNumber}
	// username already exists
	//
	// Description: The username provided already exists in the system.
	//
	// en-US: Username already exists
	ErrUsernameExists error = CustomError{prefix: errUserPrefix, code: usernameExists}

	// email already exists in the system
	//
	// Description: The email address provided already exists in the system.
	//
	// en-US: Email already exists
	ErrEmailExists error = CustomError{prefix: errUserPrefix, code: emailExists}
	// admin user cannot be deleted
	//
	// Description: The admin user cannot be deleted.
	//
	// en-US: Admin user cannot be deleted
	ErrAdminUserCannotBeDeleted error = CustomError{prefix: errUserPrefix, code: adminUserCannotBeDeleted}
	// user administers organizations and cannot be deleted
	//
	// Description: The user who administers organizations cannot be deleted.
	//
	// en-US: User who administers organizations cannot be deleted
	ErrUserHasOrganizations error = CustomError{prefix: errUserPrefix, code: userHasOrganizations}
	// user has deployments can not be deleted
	//
	// Description: The user who owns deployments cannot be deleted.
	//
	// en-US: User who owns deployments cannot be deleted
	ErrUserHasDeployments error = CustomError{prefix: errUserPrefix, code: userHasDeployments}
	// user has bills can not be deleted
	//
	// Description: The user who owns bills cannot be deleted.
	//
	// en-US: User who owns bills cannot be deleted
	ErrUserHasBills error = CustomError{prefix: errUserPrefix, code: userHasBills}

	// Description: User email is empty.
	//
	// en-US: User email is empty
	ErrUserEmailEmpty error = CustomError{prefix: errUserPrefix, code: userEmailEmpty}

	// uuid conflict with existing user
	//
	// Description: The UUID generated for the organization already exists in the system.
	//
	// en-US: UUID conflict with existing user
	ErrUUIDConflict error = CustomError{prefix: errUserPrefix, code: uuidConflict}

	// namespace already exists
	//
	// Description: The namespace already exists in the system.
	//
	// en-US: Namespace already exists
	ErrNamespaceAlreadyExists error = CustomError{prefix: errUserPrefix, code: namespaceAlreadyExists}
	// some of the provided tag IDs do not exist in the system
	//
	// Description: One or more of the provided tag IDs do not exist in the system. Please verify all tag IDs are valid.
	//
	// en-US: Some tag IDs do not exist
	ErrTagIDsNotExist error = CustomError{prefix: errUserPrefix, code: tagIDsNotExist}
	// ErrIdentityInput identifies invalid name or identity card input.
	ErrIdentityInput error = CustomError{prefix: errUserPrefix, code: identityInput}
	// ErrIdentityNotFound hides identity records not owned by the authenticated user.
	ErrIdentityNotFound error = CustomError{prefix: errUserPrefix, code: identityNotFound}
	// ErrIdentityConflict identifies an approved identity or a stale generation update.
	ErrIdentityConflict error = CustomError{prefix: errUserPrefix, code: identityConflict}
	// ErrIdentityThrottled asks the client to wait before another identity request.
	ErrIdentityThrottled error = CustomError{prefix: errUserPrefix, code: identityThrottled}
	// ErrIdentityUnavailable safely represents internal identity service failures.
	ErrIdentityUnavailable = CustomError{prefix: errUserPrefix, code: identityUnavailable}
	// ErrIdentityRejected identifies rejected initialization data or an invalid initialization flow.
	ErrIdentityRejected = CustomError{prefix: errUserPrefix, code: identityRejected}
	// ErrIdentityInitializationTimeout identifies an initialization retry window that has elapsed.
	ErrIdentityInitializationTimeout = CustomError{prefix: errUserPrefix, code: identityInitializationTimeout}
	// ErrIdentityResultPending supplies a localization code for an unconfirmed, nonterminal result.
	ErrIdentityResultPending = CustomError{prefix: errUserPrefix, code: identityResultPending}
	// ErrIdentityExpired identifies an authenticated provider expiry result.
	ErrIdentityExpired = CustomError{prefix: errUserPrefix, code: identityExpired}

	// ErrAPIKeyLimitReached reports that a namespace cannot create another custom API key.
	//
	// en-US: API key limit reached. Delete an unused key and try again.
	ErrAPIKeyLimitReached error = CustomError{prefix: errUserPrefix, code: apiKeyLimitReached}

	// ErrAPIKeyNameConflict reports that another custom key already reserves the name.
	ErrAPIKeyNameConflict = errors.New("an organization API key already uses this name")
	// ErrAPIKeyEditConflict reports that an edit could not be applied to the current key state.
	ErrAPIKeyEditConflict = errors.New("API key was changed, disabled, or revoked before the edit could be applied")

	// ErrAccessTokenLimitReached reports that the personal access token limit has been reached.
	//
	// en-US: Access token limit reached. Delete an unused token and try again.
	ErrAccessTokenLimitReached error = CustomError{prefix: errUserPrefix, code: accessTokenLimitReached}

	// ErrAccessTokenNameExists reports a name already in use by a personal access token.
	//
	// en-US: An access token with this name already exists.
	ErrAccessTokenNameExists error = CustomError{prefix: errUserPrefix, code: accessTokenNameExists}
)

// UsernameExists creates a specific error for username conflicts with the conflicting username
func UsernameExists(username string) error {
	return CustomError{
		prefix:  errUserPrefix,
		code:    usernameExists,
		context: map[string]interface{}{"username": username},
	}
}

// EmailExists creates a specific error for email conflicts with the conflicting email
func EmailExists(email string) error {
	return CustomError{
		prefix:  errUserPrefix,
		code:    emailExists,
		context: map[string]interface{}{"email": email},
	}
}

// UUIDConflict creates a specific error for UUID conflicts with the conflicting UUID
func UUIDConflict(uuid string) error {
	return CustomError{
		prefix:  errUserPrefix,
		code:    uuidConflict,
		context: map[string]interface{}{"uuid": uuid},
	}
}

// NamespaceAlreadyExists creates a specific error for namespace conflicts with the conflicting namespace
func NamespaceAlreadyExists(namespace string) error {
	return CustomError{
		prefix:  errUserPrefix,
		code:    namespaceAlreadyExists,
		context: map[string]interface{}{"namespace": namespace},
	}
}

// TagIDsNotFound creates a specific error for invalid tag IDs with the IDs that do not exist
func TagIDsNotFound(ids []int64) error {
	return CustomError{
		prefix:  errUserPrefix,
		code:    tagIDsNotExist,
		err:     fmt.Errorf("some tag IDs do not exist: %v", ids),
		context: map[string]interface{}{"tag_ids": ids},
	}
}
