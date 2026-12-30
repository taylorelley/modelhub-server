package errorx

import "fmt"

const errRiskPrefix = "RISK-ERR"

const (
	contactBlocked = iota
)

var (
	// contact risk rules rejected the request
	//
	// Description: The contact (email domain or phone number) is not allowed by the risk rules.
	//
	// en-US: Contact is not allowed by risk rules
	ErrContactBlocked error = CustomError{prefix: errRiskPrefix, code: contactBlocked}
)

// ContactBlocked creates a risk rejection carrying the risk engine's message
// (which states the specific scene, e.g. profile update or verification code
// requests) and the reason code for tracing.
func ContactBlocked(reasonCode, message string) error {
	return CustomError{
		prefix:  errRiskPrefix,
		code:    contactBlocked,
		err:     fmt.Errorf("%s", message),
		context: map[string]interface{}{"reason_code": reasonCode},
	}
}
