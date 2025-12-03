package service

import (
	"context"
	"errors"

	"stocky/internal/repository"
	redisqueue "stocky/pkg/queue/redis"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RewardService struct {
	Queue      *redisqueue.RedisQueue
	Ctx        context.Context
	Repo       *repository.RewardRepository
	DB         *gorm.DB
}

func NewRewardService(queue *redisqueue.RedisQueue, ctx context.Context, db *gorm.DB) *RewardService {
	return &RewardService{
		Queue: queue,
		Ctx:   ctx,
		DB:    db,
		Repo:  repository.NewRewardRepository(db, ctx),
	}
}

type RewardRequest struct {
	UserID      string
	StockSymbol string
	Units       float64
}

func (s *RewardService) CreateRewardFromRequest(req RewardRequest) (string, string, error) {

	// 1️⃣ Validation
	if req.UserID == "" || req.StockSymbol == "" || req.Units <= 0 {
		return "", "FAILED", errors.New("invalid reward request")
	}

	// 2️⃣ Generate reward ID
	rewardID := uuid.New().String()

	// 3️⃣ Insert Reward into reward_events table
	err := s.Repo.InsertReward(rewardID, req.UserID, req.StockSymbol, req.Units)
	if err != nil {
		return "", "FAILED", err
	}

	// 4️⃣ Enqueue job in Redis queue (worker will process stock purchase, etc.)
	if err := s.Queue.Enqueue(rewardID); err != nil {
		return "", "FAILED", err
	}

	// 5️⃣ Return Response
	return rewardID, "PENDING", nil
}

func (s *RewardService) ProcessRewardJob(rewardID string) error {              // add ERROR in return type
	// 1️⃣ Fetch reward from DB
	// var reward models.RewardEvent
	// if err := s.DB.WithContext(s.Ctx).First(&reward, "id = ?", rewardID).Error; err != nil {
	// 	return err
	// }

	// // 2️⃣ Update status to PROCESSING
	// reward.Status = "PROCESSING"
	// if err := s.DB.WithContext(s.Ctx).Save(&reward).Error; err != nil {
	// 	return err
	// }

	// // 3️⃣ Execute business logic: purchase stock, ledger entries, update portfolio...
	// // TODO: Implement your logic here

	// // 4️⃣ Update status to COMPLETED
	// reward.Status = "COMPLETED"

	// return s.DB.WithContext(s.Ctx).Save(&reward).Error

	return s.DB.WithContext(s.Ctx).Save("").Error
}
