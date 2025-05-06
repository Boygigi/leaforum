package service

import (
	"context"
	"fmt"
	"time"

	"github.com/inannan423/leaforum/internal/domain"
	events "github.com/inannan423/leaforum/internal/events/article"
	"github.com/inannan423/leaforum/internal/repository"
	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/services/partnerpayments/native"
)

type PaymentServiceInterface interface {
	// Prepay returns a prepayment URL for the given payment.
	Prepay(ctx context.Context, payment domain.Payment) (string, error)
}

type NativePaymentService struct {
	svc       *native.NativeApiService
	appID     string
	mchid     string // business ID
	notifyURL string // notification URL
	repo      repository.PaymentRepositoryInterface

	status   map[string]domain.PaymentStatus
	producer events.Producer
}

func NewNativePaymentService(
	svc *native.NativeApiService,
	appID string,
	mchid string,
	repo repository.PaymentRepositoryInterface,
) *NativePaymentService {
	return &NativePaymentService{
		svc:       svc,
		appID:     appID,
		mchid:     mchid,
		notifyURL: "https://wechat.jetstudio.tech/pay/callback",
		repo:      repo,
		status: map[string]domain.PaymentStatus{
			"SUCCESS":    domain.PaymentStatusSuccess,
			"PAYERROR":   domain.PaymentStatusFailed,
			"NOTPAY":     domain.PaymentStatusInit,
			"USERPAYING": domain.PaymentStatusInit,
			"CLOSED":     domain.PaymentStatusFailed,
			"REVOKED":    domain.PaymentStatusFailed,
			"REFUND":     domain.PaymentStatusRefund,
		},
	}
}

// Prepay initiates a prepayment for the given payment.
// We can use it to create QR codes for payments.
func (n *NativePaymentService) Prepay(ctx context.Context, payment domain.Payment) (string, error) {
	err := n.repo.AddPayment(ctx, payment)
	if err != nil {
		return "", err
	}
	resp, result, err := n.svc.Prepay(ctx, native.PrepayRequest{
		// Wechat has changed the parameter name from Appid to SpAppid
		SpAppid:     core.String(n.appID),
		SpMchid:     core.String(n.mchid),
		Description: core.String(payment.Description),
		// A unique identifier for the order
		OutTradeNo: core.String(payment.BizTradeNo),
		NotifyUrl:  core.String(n.notifyURL),
		TimeExpire: core.Time(time.Now().Add(2 * time.Hour)),
		Amount: &native.Amount{
			Total:    core.Int64(payment.Amt.Total),
			Currency: core.String(payment.Amt.Currency),
		},
	})

	fmt.Println("Prepay response:", resp, " result:", result, "error:", err)
	if err != nil {
		return "", err
	}

	return *resp.CodeUrl, nil
}
