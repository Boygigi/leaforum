package ioc

import (
	"time"

	"github.com/inannan423/leaforum/internal/job"
	"github.com/inannan423/leaforum/internal/service"
	"github.com/robfig/cron/v3"
)

func InitRankingJob(svc service.RankingServiceInterface) *job.RankingJob {
	return job.NewRankingJob(svc, time.Second*5)
}

// InitJobs initializes the cron jobs
func InitJobs(rankingJob *job.RankingJob) *cron.Cron {
	expr := cron.New(cron.WithSeconds())
	// Every 3 minutes
	_, err := expr.AddJob("0 */3 * * * *", job.NewCronJobBuilder().Build(rankingJob))
	if err != nil {
		panic(err)
	}
	return expr
}
