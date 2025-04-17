package tencent

import (
	"context"
	"fmt"

	sms "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/sms/v20210111"
)

// Service represents the Tencent SMS service.
type Service struct {
	appId     *string
	signature *string
	client    *sms.Client
}

// NewService creates a new instance of the Tencent SMS service.
func NewTencentSMSService(client *sms.Client, appId, signature string) *Service {
	return &Service{
		client:    client,
		appId:     &appId,
		signature: &signature,
	}
}

// Send sends an SMS message.
func (s *Service) Send(ctx context.Context, tpl string, args []string, numbers ...string) error {
	req := sms.NewSendSmsRequest()
	req.SmsSdkAppId = s.appId
	req.SignName = s.signature
	req.TemplateId = &tpl
	req.PhoneNumberSet = make([]*string, len(numbers))
	for i, number := range numbers {
		req.PhoneNumberSet[i] = &number
	}
	req.TemplateParamSet = make([]*string, len(args))
	for i, arg := range args {
		req.TemplateParamSet[i] = &arg
	}
	resp, err := s.client.SendSms(req)
	if err != nil {

		return err
	}
	for _, status := range resp.Response.SendStatusSet {
		if status.Code == nil || *(status.Code) != "Ok" {
			return fmt.Errorf("failed to send SMS: %s, %s", *status.Code, *status.Message)
		}
	}
	return nil
}
