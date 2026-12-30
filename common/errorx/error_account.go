package errorx

const errAccountPrefix = "ACT-ERR"

const (
	insufficientBalance = iota
	subscriptionExist
	invalidUnitType
	wrongTimeRange
	negativePrice
	sceneNotAllowed
	priceTimeRuleInUse
	invalidPriceTimeRule
	discountWindowOverlap
)

var (
	// account balance is not enough for the operation
	//
	// Description: The user's account balance is insufficient to complete the requested transaction or operation.
	//
	// en-US: Insufficient balance
	ErrInsufficientBalance error = CustomError{prefix: errAccountPrefix, code: insufficientBalance}
	// user already has an active subscription
	//
	// Description: The user is attempting to subscribe to a service for which they already have an active subscription.
	//
	// en-US: Exist active subscription
	ErrSubscriptionExist error = CustomError{prefix: errAccountPrefix, code: subscriptionExist}
	// the unit type provided is not valid
	//
	// Description: The unit type specified in the request (e.g., for billing) is not recognized or supported.
	//
	// en-US: Invalid unit type. Must be one of the following: day, week, month, year
	ErrInvalidUnitType error = CustomError{prefix: errAccountPrefix, code: invalidUnitType}
	// the time range provided is invalid
	//
	// Description: The specified time range is invalid, for example, the start time is after the end time.
	//
	// en-US: Invalid subscription time range
	ErrWrongTimeRange error = CustomError{prefix: errAccountPrefix, code: wrongTimeRange}
	// the price provided is negative
	//
	// Description: The price specified in the request is negative.
	//
	// en-US: Price must be non-negative
	ErrNegativePrice error = CustomError{prefix: errAccountPrefix, code: negativePrice}
	// the scene is not allowed for sync deduct
	//
	// Description: The specified scene type is not in the allowed list for sync deduction operations.
	//
	// en-US: Scene is not allowed for sync deduct
	ErrSceneNotAllowed error = CustomError{prefix: errAccountPrefix, code: sceneNotAllowed}
	// the price time rule is still referenced by an enabled price
	//
	// Description: The price time rule cannot be deleted because at least one enabled price is bound to it.
	//
	// en-US: Price time rule is in use by enabled prices
	ErrPriceTimeRuleInUse error = CustomError{prefix: errAccountPrefix, code: priceTimeRuleInUse}
	// the price time rule or a time-rule-bound price is invalid
	//
	// Description: A price time rule is malformed (e.g. unknown timezone or an empty window), or a price bound to a time rule does not match its base price.
	//
	// en-US: Invalid price time rule
	ErrInvalidPriceTimeRule error = CustomError{prefix: errAccountPrefix, code: invalidPriceTimeRule}
	// the target already has a discount in the requested validity window
	//
	// Description: A user or organization may hold at most one effective discount at any instant. The requested validity window overlaps the window of another pending or active discount of the same target, so the new discount cannot be created.
	//
	// en-US: The user or organization already has a discount in the selected time range
	ErrDiscountWindowOverlap error = CustomError{prefix: errAccountPrefix, code: discountWindowOverlap}
)

// InvalidPriceTimeRule wraps the reason a price time rule or a
// time-rule-bound price was rejected.
func InvalidPriceTimeRule(err error, ctx context) error {
	return CustomError{prefix: errAccountPrefix, code: invalidPriceTimeRule, err: err, context: ctx}
}

func InsufficientBalance(ctx context) error {
	return CustomError{prefix: errAccountPrefix, code: insufficientBalance, context: ctx}
}

// DiscountWindowOverlap reports a create or update whose validity window
// overlaps another pending or active discount of the same target. The caller
// passes only the transport context: the wrapped store error names the
// conflicting row and windows, which must not reach the administrator.
func DiscountWindowOverlap(ctx context) error {
	return CustomError{prefix: errAccountPrefix, code: discountWindowOverlap, context: ctx}
}
