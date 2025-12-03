package repository

import (
	"context"
	"time"

	"gorm.io/gorm"
)

type RewardRepository struct {
	DB  *gorm.DB
	Ctx context.Context
}

func NewRewardRepository(db *gorm.DB, ctx context.Context) *RewardRepository {
	return &RewardRepository{
		DB:  db,
		Ctx: ctx,
	}
}

// InsertReward inserts a new row into reward_events.
// It returns error only.
func (r *RewardRepository) InsertReward(rewardID, userID, stockSymbol string, units float64) error {
	now := time.Now()

	query := `
		INSERT INTO reward_events (
			id,
			user_id,
			stock_symbol,
			units,
			reward_timestamp,
			status,
			created_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	return r.DB.WithContext(r.Ctx).Exec(
		query,
		rewardID,
		userID,
		stockSymbol,
		units,
		now,           // reward_timestamp
		"PENDING",     // status
		now,           // created_at
	).Error
}
