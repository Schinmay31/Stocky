package worker

import (
	"context"
	"log"
	"time"

	"stocky/internal/service"
	redisqueue "stocky/pkg/queue/redis"
)

// RewardWorker processes reward jobs from Redis
type RewardWorker struct {
	Queue   *redisqueue.RedisQueue
	Service *service.RewardService
	Ctx     context.Context
	Delay   time.Duration // optional delay between retries
}

// NewRewardWorker creates a new worker
func NewRewardWorker(queue *redisqueue.RedisQueue, service *service.RewardService, ctx context.Context) *RewardWorker {
	return &RewardWorker{
		Queue:   queue,
		Service: service,
		Ctx:     ctx,
		Delay:   1 * time.Second, // adjust if needed
	}
}

// Start begins polling the Redis queue
func (w *RewardWorker) Start() {
	log.Println("Reward worker started...")
	for {
		select {
		case <-w.Ctx.Done():
			log.Println("Worker shutting down...")
			return
		default:
			// Pop a job with timeout
			jobID, err := w.Queue.Dequeue(5 * time.Second)
			if err != nil {
				if err.Error() != "redis: nil" {
					log.Println("Failed to dequeue job:", err)
				}
				continue
			}

			if jobID == "" {
				// No job, continue polling
				time.Sleep(w.Delay)
				continue
			}

			log.Println("Processing reward job:", jobID)

			// TODO: Call your service layer to process the reward
			err = w.Service.ProcessRewardJob(jobID)

			if err != nil {   
				log.Printf("Failed to process job %s: %v\n", jobID, err)
				// You can re-enqueue the job if needed
				// _ = w.Queue.Enqueue(jobID)
				continue
			}

			log.Println("Completed reward job:", jobID)
		}
	}
}
