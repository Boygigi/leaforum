package ioc

import (
	"github.com/inannan423/leaforum/internal/service/sms"
	"github.com/inannan423/leaforum/internal/service/sms/memory"
)

func InitSMS() sms.Service {
	// Initialize the SMS service
	smsService := memory.NewMemorySMSService()
	return smsService
}
