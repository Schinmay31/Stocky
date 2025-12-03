package repository

import (
	"context"
	"time"

	model "stocky/internal/model"

	"gorm.io/gorm"
)

type StockPriceHistoryRepository struct {
	DB  *gorm.DB
	Ctx context.Context
}

func NewStockPriceHistoryRepository(db *gorm.DB, ctx context.Context) *StockPriceHistoryRepository {
	return &StockPriceHistoryRepository{DB: db, Ctx: ctx}
}

func (r *StockPriceHistoryRepository) CreateSnapshot(snapshot *model.StockPriceHistory) error {
	return r.DB.WithContext(r.Ctx).Create(snapshot).Error
}

func (r *StockPriceHistoryRepository) GetSnapshots(stockSymbol string, from, to time.Time) ([]model.StockPriceHistory, error) {
	var snapshots []model.StockPriceHistory
	if err := r.DB.WithContext(r.Ctx).
		Where("stock_symbol = ? AND captured_at BETWEEN ? AND ?", stockSymbol, from, to).
		Find(&snapshots).Error; err != nil {
		return nil, err
	}
	return snapshots, nil
}
