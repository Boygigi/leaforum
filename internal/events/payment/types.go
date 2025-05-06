package payment

type PaymentEvent struct {
	BizTradeNo string
	Status     string
}

// Topic 函数返回事件的主题
func (PaymentEvent) Topic() string {
	return "payment_event"
}
