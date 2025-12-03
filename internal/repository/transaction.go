package repository

import (
	"context"

	model "stocky/internal/model"

	"gorm.io/gorm"
)

type TransactionRepository struct {
	DB  *gorm.DB
	Ctx context.Context
}

func NewTransactionRepository(db *gorm.DB, ctx context.Context) *TransactionRepository {
	return &TransactionRepository{DB: db, Ctx: ctx}
}

func (r *TransactionRepository) CreateTransaction(txn *model.Transaction) error {
	return r.DB.WithContext(r.Ctx).Create(txn).Error
}

func (r *TransactionRepository) GetTransactionsByRewardID(rewardID string) ([]model.Transaction, error) {
	var txns []model.Transaction
	if err := r.DB.WithContext(r.Ctx).Where("reward_id = ?", rewardID).Find(&txns).Error; err != nil {
		return nil, err
	}
	return txns, nil
}
