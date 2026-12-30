package errorx

import "errors"

// errOrganizationPrefix is the shared error-code prefix for organization domain errors.
const errOrganizationPrefix = "ORG-ERR"

const (
	// organizationMemberNotFound is returned when a user is not a member of the organization.
	organizationMemberNotFound = iota
	// organizationNotFound is returned when the requested organization does not exist.
	organizationNotFound
	// organizationManageForbidden is returned when the user cannot manage the organization.
	organizationManageForbidden
	// organizationAccessForbidden is returned when the user cannot access the organization.
	organizationAccessForbidden
	// organizationModeIncompatible is returned when the current architecture does not support viewing the organization.
	organizationModeIncompatible
	// organizationAlreadyExists is returned when the organization cannot be created because it already exists.
	organizationAlreadyExists
)

var (
	// ErrOrganizationMemberNotFound indicates that the requested user has no membership in the organization.
	//
	// Description: The requested user does not have a membership in the specified organization.
	//
	// en-US: Organization member not found
	ErrOrganizationMemberNotFound error = CustomError{prefix: errOrganizationPrefix, code: organizationMemberNotFound}

	// ErrOrganizationNotFound indicates that the requested organization does not exist.
	//
	// Description: The requested organization does not exist.
	//
	// en-US: Organization not found
	ErrOrganizationNotFound error = CustomError{prefix: errOrganizationPrefix, code: organizationNotFound}

	// ErrOrganizationManageForbidden indicates that the user cannot manage the requested organization.
	//
	// Description: The user does not have permission to manage the requested organization.
	//
	// en-US: You do not have permission to manage this organization
	ErrOrganizationManageForbidden error = CustomError{prefix: errOrganizationPrefix, code: organizationManageForbidden}

	// ErrOrganizationAccessForbidden indicates that the user cannot access the requested organization.
	//
	// Description: The user does not have permission to access the requested organization.
	//
	// en-US: You do not have permission to access this organization
	ErrOrganizationAccessForbidden error = CustomError{prefix: errOrganizationPrefix, code: organizationAccessForbidden}

	// ErrOrganizationModeIncompatible indicates that the organization cannot be viewed in the current architecture.
	//
	// Description: The current organization architecture does not support viewing this organization. Please migrate the organization.
	//
	// en-US: The current architecture does not support viewing this organization. Please migrate the organization.
	ErrOrganizationModeIncompatible error = CustomError{prefix: errOrganizationPrefix, code: organizationModeIncompatible}

	// ErrOrganizationAlreadyExists indicates that the system already has an organization and cannot create another one.
	//
	// Description: The system already has an organization and cannot create another one.
	//
	// en-US: The system already has an organization and cannot create another one
	ErrOrganizationAlreadyExists error = CustomError{prefix: errOrganizationPrefix, code: organizationAlreadyExists}
)

// OrganizationMemberNotFound creates an organization member error with the target identifiers.
func OrganizationMemberNotFound(organizationUUID string, userID int64) error {
	return CustomError{
		prefix: errOrganizationPrefix,
		code:   organizationMemberNotFound,
		err:    errors.New("organization member does not exist"),
		context: map[string]interface{}{
			"organization_uuid": organizationUUID,
			"user_id":           userID,
		},
	}
}

// OrganizationNotFound creates an organization-not-found error with the target UUID.
func OrganizationNotFound(organizationUUID string) error {
	return CustomError{
		prefix: errOrganizationPrefix,
		code:   organizationNotFound,
		err:    errors.New("organization does not exist"),
		context: map[string]interface{}{
			"organization_uuid": organizationUUID,
		},
	}
}

// OrganizationManageForbidden creates an organization-management error with the target UUID.
func OrganizationManageForbidden(organizationUUID string) error {
	return CustomError{
		prefix: errOrganizationPrefix,
		code:   organizationManageForbidden,
		err:    errors.New("no permission to manage organization"),
		context: map[string]interface{}{
			"organization_uuid": organizationUUID,
		},
	}
}

// OrganizationAccessForbidden creates an organization-access error with the target UUID.
func OrganizationAccessForbidden(organizationUUID string) error {
	return CustomError{
		prefix: errOrganizationPrefix,
		code:   organizationAccessForbidden,
		err:    errors.New("no permission to access organization"),
		context: map[string]interface{}{
			"organization_uuid": organizationUUID,
		},
	}
}
