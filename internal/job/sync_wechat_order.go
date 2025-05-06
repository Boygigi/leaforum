package job

import (
	"context"
	"fmt"
	"time"

	"github.com/inannan423/leaforum/internal/service"
)

type SyncWechatOrderJob struct {
	svc *service.NativePaymentService
}

func NewSyncWechatOrderJob(svc *service.NativePaymentService) *SyncWechatOrderJob {
	return &SyncWechatOrderJob{
		svc: svc,
	}
}

func (j *SyncWechatOrderJob) Name() string {
	return "sync_wechat_order_job"
}

func (j *SyncWechatOrderJob) Run() error {
	offset := 0

	limit := 100

	now := time.Now().Add(-time.Minute * 30)

	for {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)

		pmts, err := j.svc.FindExpiredPayment(ctx, offset, limit, now)
		cancel()

		if err != nil {
			return err
		}

		for _, pm := range pmts {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
			err := j.svc.SyncWechatInfo(ctx, pm.BizTradeNo)
			if err != nil {
				fmt.Println("SyncWechatInfo error:", err)
			}
			cancel()
		}

		if len(pmts) < limit {
			return nil
		}

		offset += len(pmts)
	}
}
