package job

import (
	"context"
	"time"

	"github.com/inannan423/leaforum/internal/service"
)

type RankingJob struct {
	svc     service.RankingServiceInterface
	timeout time.Duration
}

func NewRankingJob(svc service.RankingServiceInterface, timeout time.Duration) *RankingJob {
	return &RankingJob{
		svc:     svc,
		timeout: timeout,
	}
}

func (r *RankingJob) Name() string {
	return "ranking"
}

func (r *RankingJob) Run() error {
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()
	return r.svc.TopN(ctx)
}
