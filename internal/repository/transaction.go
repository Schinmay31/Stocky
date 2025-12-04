package repository

import (
	"context"

	model "stocky/internal/model"

	"gorm.io/gorm"
)

type TransactionRepository struct {
	DB *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) *TransactionRepository {
	return &TransactionRepository{DB: db}
}

func (r *TransactionRepository) CreateTransaction(ctx context.Context, txn *model.Transaction) error {
	return r.DB.WithContext(ctx).Create(txn).Error
}

func (r *TransactionRepository) GetTransactionsByRewardID(ctx context.Context, rewardID string) ([]model.Transaction, error) {
	var txns []model.Transaction
	if err := r.DB.WithContext(ctx).Where("reward_id = ?", rewardID).Find(&txns).Error; err != nil {
		return nil, err
	}
	return txns, nil
}
