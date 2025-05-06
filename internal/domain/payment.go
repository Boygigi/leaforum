package domain

import "github.com/wechatpay-apiv3/wechatpay-go/services/payments"

type Amount struct {
	Currency string // Currency code, e.g., CNY
	Total    int64  // Total amount in cents
}

type Payment struct {
	Amt         Amount
	BizTradeNo  string // Business trade number
	Description string // Description of the payment
	Status      PaymentStatus
	TxnID       string
}

type PaymentStatus uint8

const (
	PaymentStatusUnknown = iota
	PaymentStatusInit
	PaymentStatusSuccess
	PaymentStatusFailed
	PaymentStatusRefund
)

// AsUint8 converts the PaymentStatus to a uint8 value.
func (s PaymentStatus) AsUint8() uint8 {
	return uint8(s)
}

type Txn = payments.Transaction
