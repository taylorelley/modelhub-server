package errorx

const errFederationSitePrefix = "FS-ERR"

const (
	codeFederationSiteNotFound = iota
	codeFederationSiteOwnerOrgNotFound
	codeFederationSiteSelfReference
)

var (
	// Description: The requested federation site was not found.
	//
	// en-US: Federation site not found
	ErrFederationSiteNotFound error = CustomError{prefix: errFederationSitePrefix, code: codeFederationSiteNotFound}

	// Description: The specified owner organization (parent site) was not found.
	//
	// en-US: Owner organization not found
	ErrFederationSiteOwnerOrgNotFound error = CustomError{prefix: errFederationSitePrefix, code: codeFederationSiteOwnerOrgNotFound}

	// Description: A federation site cannot reference itself as its owner organization.
	//
	// en-US: Federation site cannot reference itself as owner organization
	ErrFederationSiteSelfReference error = CustomError{prefix: errFederationSitePrefix, code: codeFederationSiteSelfReference}
)
