package retryable

import (
	"github.com/inannan423/leaforum/internal/service/sms"
)

type Service struct {
	svc      sms.Service
	retryCnt int
}

// func (s Service) Send(ctx context.Context, tpl string, args []string, numbers ...string) error {
// 	err := s.svc.Send(ctx, tpl, args, numbers...)
// 	if err != nil && s.retryCnt < 10 {
// 		err = s.svc.Send(ctx, tpl, args, numbers...)
// 		s.retryCnt++
// 	}
// }
