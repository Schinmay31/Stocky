package worker

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/sirupsen/logrus"

	"stocky/internal/service"
	redisqueue "stocky/pkg/queue/redis"
)

// RewardWorker processes reward jobs from Redis
type RewardWorker struct {
	queue   *redisqueue.RedisQueue
	service *service.RewardService
	logger  *logrus.Logger
}

// NewRewardWorker creates a new worker
func NewRewardWorker(
	queue *redisqueue.RedisQueue,
	service *service.RewardService,
	logger *logrus.Logger,
) *RewardWorker {
	if logger == nil {
		logger = logrus.New()
	}

	return &RewardWorker{
		queue:   queue,
		service: service,
		logger:  logger,
	}
}

// Start begins polling the Redis queue with proper context handling
func (w *RewardWorker) Start(ctx context.Context) error {
	w.logger.Info("Reward worker started...")

	for {
		select {
		case <-ctx.Done():
			w.logger.Info("Worker received shutdown signal, stopping gracefully...")
			return ctx.Err()

		default:
			// Process one job with timeout
			if err := w.processNextJob(ctx); err != nil {
				// Log error but continue processing
				if err != context.Canceled && err != context.DeadlineExceeded {
					w.logger.WithError(err).Error("Error processing job")
				}
			}
		}
	}
}

// processNextJob fetches and processes a single job
func (w *RewardWorker) processNextJob(ctx context.Context) error {
	// Create a timeout context for this specific job
	jobCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Block for up to 5 seconds waiting for a job
	jobID, err := w.queue.Dequeue(jobCtx, 5*time.Second)

	// Handle different error cases
	if err != nil {
		// Check if it's just a timeout (no jobs available)
		if err == redis.Nil || err == context.DeadlineExceeded {
			// This is normal - queue is empty
			return nil
		}

		// Check if parent context was canceled
		if err == context.Canceled {
			return err
		}

		// Real Redis error
		return fmt.Errorf("failed to dequeue job: %w", err)
	}

	// Empty job ID (shouldn't happen with proper Dequeue implementation)
	if jobID == "" {
		w.logger.Warn("Received empty job ID from queue")
		return nil
	}

	// Process the job
	w.logger.WithField("job_id", jobID).Info("Processing reward job")

	startTime := time.Now()
	err = w.service.ProcessRewardJob(jobCtx, jobID)
	duration := time.Since(startTime)

	if err != nil {
		w.logger.WithFields(logrus.Fields{
			"job_id":   jobID,
			"duration": duration.Milliseconds(),
			"error":    err.Error(),
		}).Error("Failed to process reward job")

		//  Implement retry logic or move to dead letter queue
		// For now, we'll just log and continue
		return fmt.Errorf("job processing failed: %w", err)
	}

	w.logger.WithFields(logrus.Fields{
		"job_id":   jobID,
		"duration": duration.Milliseconds(),
	}).Info("Successfully processed reward job")

	return nil
}

// StartMultiple starts multiple worker goroutines for parallel processing
func StartMultiple(
	ctx context.Context,
	count int,
	queue *redisqueue.RedisQueue,
	service *service.RewardService,
	logger *logrus.Logger,
) {
	for i := 0; i < count; i++ {
		workerID := i + 1
		workerLogger := logger.WithField("worker_id", workerID)

		worker := NewRewardWorker(queue, service, workerLogger.Logger)

		go func(id int) {
			workerLogger.Infof("Starting worker %d", id)
			if err := worker.Start(ctx); err != nil {
				if err != context.Canceled {
					workerLogger.WithError(err).Errorf("Worker %d stopped with error", id)
				} else {
					workerLogger.Infof("Worker %d stopped gracefully", id)
				}
			}
		}(workerID)
	}

	logger.Infof("Started %d reward workers", count)
}
