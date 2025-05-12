package service

import (
	"context"
	"math"
	"time"

	"github.com/ecodeclub/ekit/queue"
	"github.com/inannan423/leaforum/internal/domain"
	"github.com/inannan423/leaforum/internal/repository"
)

type RankingServiceInterface interface {
	// Caculate the ranking score and store it in redis
	TopN(ctx context.Context) error
}

type BatchRankingService struct {
	artSvc    ArticleServiceInterface
	intrSvc   InteractionServiceInterface
	batchSize int
	n         int
	repo      repository.RankingRepositoryInterface
	scoreFunc func(t time.Time, likeCnt int64) float64
}

// NewBatchRankingService creates a new BatchRankingService
func NewBatchRankingService(artSvc ArticleServiceInterface, intrSvc InteractionServiceInterface, repo repository.RankingRepositoryInterface) RankingServiceInterface {
	return &BatchRankingService{
		artSvc:    artSvc,
		intrSvc:   intrSvc,
		batchSize: 100,
		n:         100,
		repo:      repo,
		scoreFunc: func(t time.Time, likeCnt int64) float64 {
			// HackNews ranking algorithm
			ms := time.Since(t).Seconds()
			return float64(likeCnt-1) / math.Pow(float64(ms+2), 1.5)
		},
	}
}

// TopN calculates the ranking score and stores it in redis
func (s *BatchRankingService) TopN(ctx context.Context) error {
	// Get the top N articles
	articles, err := s.topN(ctx)
	if err != nil {
		return err
	}

	// Store the articles in redis
	return s.repo.ReplaceTopN(ctx, articles)
}

// topN calculates the ranking score
func (s *BatchRankingService) topN(ctx context.Context) ([]domain.Article, error) {
	// Only get 7 days of articles
	now := time.Now()
	offst := 0
	type Score struct {
		art domain.Article
		scr float64
	}
	// Crate a concurrent priority queue
	topN := queue.NewConcurrentPriorityQueue[Score](s.n, func(a, b Score) int {
		if a.scr > b.scr {
			return 1
		} else if a.scr < b.scr {
			return -1
		} else {
			return 0
		}
	})
	for {
		articles, err := s.artSvc.ListPublic(ctx, now, offst, s.batchSize)
		if err != nil {
			return nil, err
		}

		if len(articles) == 0 {
			break // If no more articles, break the loop
		}

		ids := make([]int64, len(articles))
		for i, article := range articles {
			ids[i] = article.ID
		}
		interactions, err := s.intrSvc.GetByIds(ctx, "article", ids)
		if err != nil {
			return nil, err
		}

		for _, article := range articles {
			intr, ok := interactions[article.ID]
			if !ok {
				// If the article is not found in interactions, skip it
				continue
			}
			score := s.scoreFunc(article.UpdatedAt, intr.LikeCnt+2) // Add 2 to the like count to avoid negative scores

			err = topN.Enqueue(Score{
				art: article,
				scr: score,
			})

			// If the queue is full, dequeue the lowest score
			if err == queue.ErrOutOfCapacity {
				val, _ := topN.Dequeue()
				if val.scr < score {
					// If the new score is higher than the lowest score, enqueue it
					err = topN.Enqueue(Score{
						art: article,
						scr: score,
					})
				} else {
					_ = topN.Enqueue(val)
				}
			}
		}

		// If the time difference between the last article and now is greater than 7 days, break
		// to ignore articles that are too old
		if len(articles) < s.batchSize || now.Sub(articles[len(articles)-1].UpdatedAt).Hours() > 24*7 {
			// If the number of articles is less than the batch size, we have reached the end
			break
		}
		offst += s.batchSize
	}

	// Fix index out of bounds issue
	size := topN.Len()
	res := make([]domain.Article, 0, size)

	// Dequeue in a loop and add to the result
	for topN.Len() > 0 {
		item, err := topN.Dequeue()
		if err != nil {
			break
		}
		res = append(res, item.art)
	}

	// If you need to maintain the order from high score to low score, you can reverse the result
	// because the priority queue dequeues in ascending order of score
	if len(res) > 1 {
		// Reverse the result array so that high scores are ranked first
		for i, j := 0, len(res)-1; i < j; i, j = i+1, j-1 {
			res[i], res[j] = res[j], res[i]
		}
	}

	return res, nil
}
