package errorx

const errLicensePrefix = "LICENSE-ERR"

const (
	noActiveLicense = iota
	licenseExpired
	licenseFeatureDisabled
	licenseLimitExceeded
	invalidLicenseExtra
	customerLicenseNotFound
	licenseProductMismatch
	customerLicenseDeviceLimit
	licenseAlreadyImported
)

var (
	// no active license found
	//
	// Description: No active license found for the current system.
	//
	// en-US: No active license found
	ErrNoActiveLicense error = CustomError{prefix: errLicensePrefix, code: noActiveLicense}
	// license is expired
	//
	// Description: The license is expired, could not be verified and imported.
	//
	// en-US: License is expired, could not be verified and imported.
	ErrLicenseExpired error = CustomError{prefix: errLicensePrefix, code: licenseExpired}
	// feature is disabled by license
	//
	// Description: The feature is not enabled by the current license.
	//
	// en-US: Feature is not enabled by license
	ErrLicenseFeatureDisabled error = CustomError{prefix: errLicensePrefix, code: licenseFeatureDisabled}
	// resource limit exceeded
	//
	// Description: The operation exceeds the limit allowed by the current license.
	//
	// en-US: License limit exceeded
	ErrLicenseLimitExceeded error = CustomError{prefix: errLicensePrefix, code: licenseLimitExceeded}
	// license extra is invalid
	//
	// Description: The license extra data is invalid, could not be created, updated or imported.
	//
	// en-US: License extra is invalid
	ErrInvalidLicenseExtra error = CustomError{prefix: errLicensePrefix, code: invalidLicenseExtra}
	// customer license not found
	//
	// Description: No current license for the requested product belongs to the authenticated customer.
	//
	// en-US: No current customer license found for the requested product
	ErrCustomerLicenseNotFound error = CustomError{prefix: errLicensePrefix, code: customerLicenseNotFound}
	// Description: The signed license product does not match the platform product.
	ErrLicenseProductMismatch error = CustomError{prefix: errLicensePrefix, code: licenseProductMismatch}
	// customer license device limit reached
	//
	// Description: The license has reached its device limit and no more devices can be activated.
	//
	// en-US: License device limit reached ({{.used}}/{{.limit}})
	ErrCustomerLicenseDeviceLimit error = CustomError{prefix: errLicensePrefix, code: customerLicenseDeviceLimit}
	// license already imported
	//
	// Description: An active license with the same key already exists, so the import would create a duplicate row.
	//
	// en-US: License already imported, delete the existing license before importing it again
	ErrLicenseAlreadyImported error = CustomError{prefix: errLicensePrefix, code: licenseAlreadyImported}
)

// NewInvalidLicenseExtraError wraps the underlying validation detail (unknown
// flag/limit key or bad JSON) so the 400 response carries an actionable
// message while remaining identifiable via errors.Is(err, ErrInvalidLicenseExtra).
func NewInvalidLicenseExtraError(err error) error {
	return NewCustomError(errLicensePrefix, invalidLicenseExtra, err, nil)
}

func CustomerLicenseNotFound(err error, errCtx context) error {
	return NewCustomError(errLicensePrefix, customerLicenseNotFound, err, errCtx)
}

func LicenseProductMismatch(expected, actual string) error {
	return NewCustomError(errLicensePrefix, licenseProductMismatch, nil, Ctx().Set("expected", expected).Set("actual", actual))
}

// CustomerLicenseDeviceLimit reports the 409 error used when a license has no
// device seat left. The numbers travel in the error context so the HTTP layer
// can render them in the response body.
func CustomerLicenseDeviceLimit(used, limit int) error {
	return NewCustomError(errLicensePrefix, customerLicenseDeviceLimit, nil, Ctx().Set("used", used).Set("limit", limit))
}
