package repository

import (
	"context"
	"time"

	"github.com/inannan423/leaforum/internal/domain"
	"github.com/inannan423/leaforum/internal/repository/dao"
)

type PaymentRepositoryInterface interface {
	AddPayment(ctx context.Context, payment domain.Payment) error
	UpdatePayment(ctx context.Context, payment domain.Payment) error
	FindExpiredPayments(ctx context.Context, offset int, limit int, t time.Time) ([]domain.Payment, error)
	GetPayment(ctx context.Context, bizTradeNO string) (domain.Payment, error)
}

type PaymentRepository struct {
	dao dao.PaymentDAOInterface
}

func NewPaymentRepository(dao dao.PaymentDAOInterface) PaymentRepositoryInterface {
	return &PaymentRepository{
		dao: dao,
	}
}

func (r *PaymentRepository) toDomain(payment dao.Payment) domain.Payment {
	return domain.Payment{
		Amt: domain.Amount{
			Currency: payment.Currency,
			Total:    payment.Amt,
		},
		BizTradeNo:  payment.BizTradeNO,
		Description: payment.Description,
		Status:      domain.PaymentStatus(payment.Status),
		TxnID:       payment.TxnID.String,
	}
}

func (r *PaymentRepository) toEntity(payment domain.Payment) dao.Payment {
	return dao.Payment{
		Amt:         payment.Amt.Total,
		Currency:    payment.Amt.Currency,
		Description: payment.Description,
		BizTradeNO:  payment.BizTradeNo,
		Status:      payment.Status.AsUint8(),
	}
}

func (r *PaymentRepository) AddPayment(ctx context.Context, payment domain.Payment) error {
	paymentEntity := r.toEntity(payment)
	return r.dao.Insert(ctx, paymentEntity)
}

func (r *PaymentRepository) UpdatePayment(ctx context.Context, payment domain.Payment) error {
	return r.dao.UpdatedTxnIDAndStatus(ctx, payment.BizTradeNo, payment.TxnID, payment.Status)
}

func (r *PaymentRepository) FindExpiredPayments(ctx context.Context, offset int, limit int, t time.Time) ([]domain.Payment, error) {
	payments, err := r.dao.FindExpiredPayment(ctx, offset, limit, t)
	if err != nil {
		return nil, err
	}
	domainPayments := make([]domain.Payment, len(payments))
	for i, payment := range payments {
		domainPayments[i] = r.toDomain(payment)
	}
	return domainPayments, nil
}

func (r *PaymentRepository) GetPayment(ctx context.Context, bizTradeNO string) (domain.Payment, error) {
	payment, err := r.dao.GetPayment(ctx, bizTradeNO)
	return r.toDomain(payment), err
}
