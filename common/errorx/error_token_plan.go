package errorx

import (
	"database/sql"
	"errors"
	"fmt"
)

const errTokenPlanPrefix = "TOKENPLAN-ERR"

const (
	tokenPlanError = iota
	tokenPlanInUsing
	tokenPlanPriceLower
	tokenPlanLatestPeriodNotPaid
	tokenPlanNameDuplicate
)

var (
	// token plan error need retry or contact admin to check
	//
	// Description: Please retry later or contact admin to check TokenPlan error.
	//
	// en-US: Please retry later or contact admin to check Token plan error
	ErrTokenPlanError error = CustomError{prefix: errTokenPlanPrefix, code: tokenPlanError}

	// token plan is in using
	//
	// Description: The token plan in request is already in using.
	//
	// en-US: Token plan is in using
	ErrTokenPlanInUsing error = CustomError{prefix: errTokenPlanPrefix, code: tokenPlanInUsing}

	// token plan price lower
	//
	// Description: The token plan price in request is lower than the current plan price.
	//
	// en-US: Token plan price lower lower than the current plan price
	ErrTokenPlanPriceLower error = CustomError{prefix: errTokenPlanPrefix, code: tokenPlanPriceLower}

	// token plan latest period is not paid
	//
	// Description: The token plan latest period in request is not paid.
	//
	// en-US: Token plan latest period is not paid
	ErrTokenPlanLatestPeriodNotPaid error = CustomError{prefix: errTokenPlanPrefix, code: tokenPlanLatestPeriodNotPaid}

	// token plan name already exists
	//
	// Description: The token plan name in request is already used by another plan.
	//
	// en-US: Token plan name already exists
	ErrTokenPlanNameDuplicate error = CustomError{prefix: errTokenPlanPrefix, code: tokenPlanNameDuplicate}
)

// TokenPlanNameDuplicate builds the duplicate-name error. The conflicting name
// is carried in context so the localized API layer can render it and so callers
// can match the error with errors.Is(err, ErrTokenPlanNameDuplicate).
func TokenPlanNameDuplicate(planName string) error {
	return CustomError{
		prefix:  errTokenPlanPrefix,
		code:    tokenPlanNameDuplicate,
		err:     fmt.Errorf("Token plan name already exists: %s", planName),
		context: Ctx().Set("plan_name", planName),
	}
}

func HandleTokenPlanError(err error, ctx map[string]interface{}) error {
	if err == nil {
		return nil
	}
	customErr := CustomError{
		prefix:  errTokenPlanPrefix,
		context: ctx,
		err:     err,
	}
	if errors.Is(err, sql.ErrNoRows) {
		customErr.prefix = errSysPrefix
		customErr.code = int(databaseNoRows)
		return customErr
	} else {
		customErr.code = int(tokenPlanError)
		return customErr
	}
}
