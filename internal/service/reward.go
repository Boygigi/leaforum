package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/inannan423/leaforum/internal/domain"
	"github.com/inannan423/leaforum/internal/repository"
)

type RewardServiceInterface interface {
	// PreReward, generates a QR code
	PreReward(ctx context.Context, r domain.Reward) (domain.CodeURL, error)
	// GetReward, rid: reward id, uid: user id
	GetReward(ctx context.Context, rid, uid int64) (domain.Reward, error)
	// UpdateRewardStatus updates the reward status
	UpdateReward(ctx context.Context, bizTradeNo string, status domain.RewardStatus) error
}

type WechatNativeRewardService struct {
	svc     NativePaymentService // Payment service
	repo    repository.RewardRepositoryInterface
	userSvc UserServiceInterface // Add user service
}

func NewWechatNativeRewardService(svc NativePaymentService, repo repository.RewardRepositoryInterface, userSvc UserServiceInterface) RewardServiceInterface {
	return &WechatNativeRewardService{svc: svc, repo: repo, userSvc: userSvc}
}

func (s *WechatNativeRewardService) PreReward(ctx context.Context, r domain.Reward) (domain.CodeURL, error) {
	// If found in cache, return directly
	code, err := s.repo.GetCachedCodeURL(ctx, r)
	if err == nil {
		return code, nil
	}

	// Initialize status
	r.Status = domain.RewardStatusInit
	rid, err := s.repo.CreateReward(ctx, r)
	if err != nil {
		return domain.CodeURL{}, err
	}

	// Call the prepay method of the payment service to create a QR code
	codeURL, err := s.svc.Prepay(ctx, domain.Payment{
		Amt: domain.Amount{
			Currency: "CNY",
			Total:    r.Amt,
		},
		BizTradeNo:  fmt.Sprintf("reward-%d", rid),
		Description: fmt.Sprintf("reward-%s", r.Target.BizName),
		Status:      domain.PaymentStatusInit,
		TxnID:       "",
	})

	if err != nil {
		return domain.CodeURL{}, err
	}

	code = domain.CodeURL{
		Rid: rid,
		URL: codeURL,
	}

	err = s.repo.CacheCodeURL(ctx, code, r)
	if err != nil {
		fmt.Println("failed to cache code url", err)
	}

	return code, nil
}

func (s *WechatNativeRewardService) UpdateReward(ctx context.Context, bizTradeNo string, status domain.RewardStatus) error {
	rid := s.toRid(bizTradeNo)
	err := s.repo.UpdateStatus(ctx, rid, status)
	if err != nil {
		return err
	}

	// If the reward is successful, perform profit sharing
	if status == domain.RewardStatusPaid {
		reward, err := s.repo.GetReward(ctx, rid)
		if err != nil {
			return err
		}

		// Calculate platform commission (10%)
		platformFee := reward.Amt / 10
		// Calculate the actual amount the user receives (90%)
		userAmount := reward.Amt - platformFee

		// Add the user's earnings to their balance
		err = s.userSvc.UpdateUserBalance(ctx, reward.Target.UserID, userAmount)
		if err != nil {
			// Log here, but it doesn't affect the process
			fmt.Println("failed to update user balance:", err)
		}
	}

	return nil
}

func (s *WechatNativeRewardService) GetReward(ctx context.Context, rid, uid int64) (domain.Reward, error) {
	r, err := s.repo.GetReward(ctx, rid)
	if err != nil {
		return domain.Reward{}, err
	}

	// Check if the user is the rewarder, otherwise it's an illegal operation
	if r.UserID != uid {
		return domain.Reward{}, errors.New("reward not found")
	}

	// If the reward is completed, return
	if r.Completed() {
		return r, nil
	}

	// The reward might not have received a notification, so query the payment service once
	resp, err := s.svc.GetPayment(ctx, s.toBizTradeNo(rid))
	if err != nil {
		fmt.Println("failed to get payment", err)
		return r, nil
	}

	// Update status
	switch resp.Status {
	case domain.PaymentStatusFailed:
		r.Status = domain.RewardStatusFailed
	case domain.PaymentStatusSuccess:
		r.Status = domain.RewardStatusPaid
	case domain.PaymentStatusInit:
		r.Status = domain.RewardStatusInit
	// If a refund occurred for the reward, update the status to failed (but I'm not handling refunds for now)
	case domain.PaymentStatusRefund:
		r.Status = domain.RewardStatusFailed
	}

	err = s.repo.UpdateStatus(ctx, rid, r.Status)
	if err != nil {
		fmt.Println("failed to update reward status", err)
		return r, nil
	}

	return r, nil
}

// toBizTradeNo converts rid to bizTradeNo
func (s *WechatNativeRewardService) toBizTradeNo(rid int64) string {
	return fmt.Sprintf("reward-%d", rid)
}

func (s *WechatNativeRewardService) toRid(bizTradeNo string) int64 {
	ridStr := strings.Split(bizTradeNo, "-")
	val, _ := strconv.ParseInt(ridStr[1], 10, 64)
	return val
}
