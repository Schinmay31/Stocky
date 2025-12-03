package repository

import (
	"context"

	model "stocky/internal/model"

	"gorm.io/gorm"
)

type LedgerRepository struct {
	DB  *gorm.DB
	Ctx context.Context
}

func NewLedgerRepository(db *gorm.DB, ctx context.Context) *LedgerRepository {
	return &LedgerRepository{DB: db, Ctx: ctx}
}

func (r *LedgerRepository) CreateEntry(entry *model.LedgerEntry) error {
	return r.DB.WithContext(r.Ctx).Create(entry).Error
}

func (r *LedgerRepository) GetEntriesByRewardID(rewardID string) ([]model.LedgerEntry, error) {
	var entries []model.LedgerEntry
	if err := r.DB.WithContext(r.Ctx).Where("reward_id = ?", rewardID).Find(&entries).Error; err != nil {
		return nil, err
	}
	return entries, nil
}
