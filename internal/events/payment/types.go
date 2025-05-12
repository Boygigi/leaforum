package payment

type PaymentEvent struct {
	BizTradeNo string
	Status     uint8
}

// Topic returns the topic name for the payment event.
func (PaymentEvent) Topic() string {
	return "payment_event"
}
