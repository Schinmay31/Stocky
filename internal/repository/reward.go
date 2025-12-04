package repository

import (
	"context"
	"errors"
	"fmt"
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


func (r *RewardRepository) FetchTodayStocks(ctx context.Context, userID string) (interface{}, error) {
    // Convert userID string → uuid.UUID
    uid, err := uuid.Parse(userID)
    if err != nil {
        return nil, fmt.Errorf("invalid userID: %w", err)
    }

    // Compute start + end of today (UTC or DB timezone)
    now := time.Now()
    startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
    endOfDay := startOfDay.Add(24 * time.Hour)

    var events []models.RewardEvent

    err = r.DB.WithContext(ctx).
        Where("user_id = ?", uid).
        Where("reward_timestamp >= ? AND reward_timestamp < ?", startOfDay, endOfDay).
        Find(&events).
        Error

    if err != nil {
        return nil, err
    }

    return events, nil
}


func (r *RewardRepository) FetchAllRewards(ctx context.Context, userID string) ([]models.RewardEvent, error) {
    uid, err := uuid.Parse(userID)
    if err != nil {
        return nil, fmt.Errorf("invalid userID: %w", err)
    }

    var events []models.RewardEvent

    err = r.DB.WithContext(ctx).
        Where("user_id = ?", uid).
        Order("reward_timestamp ASC").
        Find(&events).Error

    if err != nil {
        return nil, err
    }

    return events, nil
}
