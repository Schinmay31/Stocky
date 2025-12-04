package repository

import (
	"context"
	"errors"
	"time"

	models "stocky/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RewardRepository struct {
	DB *gorm.DB
}

func NewRewardRepository(db *gorm.DB) *RewardRepository {
	return &RewardRepository{
		DB: db,
	}
}

// Get reward by request ID
func (r *RewardRepository) GetByRequestID(ctx context.Context, requestID string) (*models.RewardEvent, error) {
	var reward models.RewardEvent

	err := r.DB.WithContext(ctx).
		Where("request_id = ?", requestID).
		First(&reward).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // not found, not an error
		}
		return nil, err
	}

	return &reward, nil
}

// Insert a new reward event
func (r *RewardRepository) InsertReward(
	ctx context.Context,
	rewardID string,
	userID string,
	stockSymbol string,
	units float64,
	requestID string,
) error {

	reward := &models.RewardEvent{
		ID:              uuid.MustParse(rewardID),
		UserID:          uuid.MustParse(userID),
		StockSymbol:     stockSymbol,
		Units:           units,
		RewardTimestamp: time.Now(),
		Status:          "PENDING",
		RequestID:       requestID,
	}

	return r.DB.WithContext(ctx).Create(reward).Error
}

// Update only status
func (r *RewardRepository) UpdateRewardStatus(ctx context.Context, rewardID string, status string) error {
	return r.DB.WithContext(ctx).
		Model(&models.RewardEvent{}).
		Where("id = ?", rewardID).
		Update("status", status).Error
}
