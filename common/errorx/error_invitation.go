package errorx

const errInvitationPrefix = "INVITATION-ERR"

const (
	userPhoneNotSet = iota
	invitationNotFound
	userAlreadyHasInvitationCode
	userRealNameNotVerified
)

var (
	// phone number isn't set, cannot create invitation code
	//
	// Description: The phone number is not set, cannot create invitation code.
	//
	// en-US: phone number is not set, cannot create invitation code
	ErrUserPhoneNotSet error = CustomError{prefix: errInvitationPrefix, code: userPhoneNotSet}
	// invitation not found
	//
	// Description: The invitation not found.
	//
	// en-US: Invitation not found
	ErrInvitationNotFound error = CustomError{prefix: errInvitationPrefix, code: invitationNotFound}
	// invitation code already exists
	//
	// Description: The invitation code already exists.
	//
	// en-US: Invitation code already exists
	ErrUserAlreadyHasInvitationCode error = CustomError{prefix: errInvitationPrefix, code: userAlreadyHasInvitationCode}
	// real-name verification is not approved
	//
	// Description: The user has not passed real-name verification, cannot use the invitation feature.
	//
	// en-US: Real-name verification is not approved, invitation feature is unavailable
	ErrUserRealNameNotVerified error = CustomError{prefix: errInvitationPrefix, code: userRealNameNotVerified}
)
