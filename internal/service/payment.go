package service

import (
	"context"
	"fmt"
	"time"

	"github.com/inannan423/leaforum/internal/domain"
	events "github.com/inannan423/leaforum/internal/events/article"
	"github.com/inannan423/leaforum/internal/repository"
	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments/native"
)

type PaymentServiceInterface interface {
	// Prepay returns a prepayment URL for the given payment.
	Prepay(ctx context.Context, payment domain.Payment) (string, error)
	GetPayment(ctx context.Context, bizTradeNo string) (domain.Payment, error)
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
		Appid:       core.String(n.appID),
		Mchid:       core.String(n.mchid),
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

func (n *NativePaymentService) HandleCallback(ctx context.Context, txn *payments.Transaction) error {
	return n.updateByTxn(ctx, txn)
}

func (n *NativePaymentService) updateByTxn(ctx context.Context, txn *payments.Transaction) error {
	status, ok := n.status[*txn.TradeState]

	if !ok {
		return fmt.Errorf("unknown status: %s", *txn.TradeState)
	}

	err := n.repo.UpdatePayment(ctx, domain.Payment{
		BizTradeNo: *txn.OutTradeNo,
		TxnID:      *txn.TransactionId,
		Status:     status,
	})

	if err != nil {
		return err
	}

	return nil
}

// SyncWechatInfo synchronizes the payment information with WeChat.
func (n *NativePaymentService) SyncWechatInfo(ctx context.Context, BizTradeNo string) error {
	txn, _, err := n.svc.QueryOrderByOutTradeNo(ctx, native.QueryOrderByOutTradeNoRequest{
		OutTradeNo: core.String(BizTradeNo),
		Mchid:      core.String(n.mchid),
	})
	if err != nil {
		return err
	}
	return n.updateByTxn(ctx, txn)
}

func (n *NativePaymentService) FindExpiredPayment(ctx context.Context, offset int, limit int, t time.Time) ([]domain.Payment, error) {
	return n.repo.FindExpiredPayments(ctx, offset, limit, t)
}

func (n *NativePaymentService) GetPayment(ctx context.Context, bizTradeNo string) (domain.Payment, error) {
	return n.repo.GetPayment(ctx, bizTradeNo)
}
