package service

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/inannan423/leaforum/internal/repository"
	"github.com/inannan423/leaforum/internal/service/sms"
	"github.com/spf13/viper"
	"golang.org/x/exp/rand"
)

type Config struct {
	codeTplId string `yaml:"code_tpl_id"`
}

var config = Config{
	codeTplId: "1877556",
}

func init() {
	viper.SetDefault("code.code_tpl_id", "1877556")
	err := viper.UnmarshalKey("code", &config)
	if err != nil {
		fmt.Println("failed to unmarshal code config: ", err)
		os.Exit(1)
	}
}

type CodeServiceInterface interface {
	// Send sends an SMS code to a phone number.
	Send(ctx context.Context, phone string, biz string) error
	// Verify verifies the SMS code sent to a phone number.
	Verify(ctx context.Context, phone string, code string, biz string) (bool, error)
	// generateCode generates a random verification code.
	generateCode() string
}

// CodeService is an interface for sending SMS codes.
type CodeService struct {
	repo   repository.CodeRepositoryInterface
	smsSvc sms.Service
}

var (
	// ErrCodeSentTooManyTimes is returned when the verification code is sent too many times
	ErrCodeSentTooManyTimes = repository.ErrCodeSentTooManyTimes
)

// NewCodeService creates a new CodeService instance.
func NewCodeService(repo repository.CodeRepositoryInterface, smsSvc sms.Service) CodeServiceInterface {
	return &CodeService{
		repo:   repo,
		smsSvc: smsSvc,
	}
}

// Send sends an SMS code to a phone number.
// "biz" is the business type, which can be used to distinguish different types of messages.
func (svc *CodeService) Send(ctx context.Context, phone string, biz string) error {
	code := svc.generateCode()
	// Send the SMS code using the SMS service
	err := svc.repo.Store(ctx, biz, phone, code)
	if err != nil {
		return fmt.Errorf("failed to store code: %w", err)
	}

	err = svc.smsSvc.Send(ctx, config.codeTplId, []string{code}, phone)
	if err != nil {
		// Redis has this code, but the SMS service failed to send it
		return fmt.Errorf("failed to send SMS: %w", err)
	}

	return nil
}

// Verify verifies the SMS code sent to a phone number.
func (svc *CodeService) Verify(ctx context.Context, phone string, code string, biz string) (bool, error) {
	return svc.repo.Verify(ctx, biz, phone, code)
}

// generateCode generates a random verification code.
func (svc *CodeService) generateCode() string {
	// Use current time as seed for random number generator
	// This ensures different random numbers each time the function is called
	rand.Seed(uint64(time.Now().UnixNano()))
	// Generate a random 6-digit code
	return fmt.Sprintf("%06d", rand.Intn(1000000))
}
