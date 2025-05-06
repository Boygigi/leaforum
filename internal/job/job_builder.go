package job

import (
	"fmt"
	"time"

	"github.com/robfig/cron/v3"
)

type CronJobBuilder struct{}

func NewCronJobBuilder() *CronJobBuilder {
	return &CronJobBuilder{}
}

func (b *CronJobBuilder) Build(job Job) cron.Job {
	name := job.Name()

	return cronJobFuncAdapter(func() error {
		start := time.Now()

		fmt.Printf("Starting job %s \n", name)

		defer func() {
			end := time.Now()
			duration := end.Sub(start)
			// Log the job execution time
			fmt.Printf("Job %s executed in %s \n", name, duration)
		}()

		err := job.Run()
		if err != nil {
			// Log the error
			fmt.Printf("Job %s failed: %v \n", name, err)
		}
		return nil
	})
}

type cronJobFuncAdapter func() error

func (f cronJobFuncAdapter) Run() {
	_ = f()
}
