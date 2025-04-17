package sms

import "context"

type Service interface {
	// Send sends an SMS message.
	// tpl is the template ID for the message.
	// args are the arguments to fill in the template.
	// numbers are the phone numbers to send the message to.
	Send(ctx context.Context, tpl string, args []string, numbers ...string) error
}
