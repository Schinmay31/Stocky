package repository

import (
	"context"

	model "stocky/internal/model"

	"gorm.io/gorm"
)

type LedgerRepository struct {
	DB *gorm.DB
}

func NewLedgerRepository(db *gorm.DB) *LedgerRepository {
	return &LedgerRepository{DB: db}
}

func (r *LedgerRepository) WithTx(tx *gorm.DB) *LedgerRepository {
	return &LedgerRepository{DB: tx}
}

func (r *LedgerRepository) CreateEntry(ctx context.Context, entry *model.LedgerEntry) error {
	return r.DB.WithContext(ctx).Create(entry).Error
}

func (r *LedgerRepository) GetEntriesByRewardID(ctx context.Context, rewardID string) ([]model.LedgerEntry, error) {
	var entries []model.LedgerEntry
	if err := r.DB.WithContext(ctx).Where("reward_id = ?", rewardID).Find(&entries).Error; err != nil {
		return nil, err
	}
	return entries, nil
}
