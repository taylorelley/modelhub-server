package consts

type PaymentChannel string

const (
	ChannelPaypal  PaymentChannel = "paypal"
	ChannelBalance PaymentChannel = "balance"

	TradeStatusSuccess string = "SUCCESS"

	// TradeStatusRefund Transaction order status: Refunded
	TradeStatusRefund string = "REFUND"

	// TradeStatusNotPay Transaction order status: Unpaid
	TradeStatusNotPay string = "NOTPAY"

	// TradeStatusClosed Transaction order status: Closed
	TradeStatusClosed string = "CLOSED"

	// TradeStatusRevoked Transaction order status: Revoked
	TradeStatusRevoked string = "REVOKED"

	// TradeStatusUserPaying Transaction order status: User Paying
	TradeStatusUserPaying string = "USERPAYING"

	// TradeStatusPayError Transaction order status: Payment Failed
	TradeStatusPayError string = "PAYERROR"
)

type PaymentStatus int

const (
	PaymentSuccess PaymentStatus = iota
	PaymentPending
	PaymentClosed
	PaymentFailed
	PaymentTimeout
)
