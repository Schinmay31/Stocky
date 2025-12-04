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

func NewStockPriceHistoryRepository(db *gorm.DB) *StockPriceHistoryRepository {
	return &StockPriceHistoryRepository{DB: db}
}

func (r *StockPriceHistoryRepository) CreateSnapshot(ct context.Context, snapshot *model.StockPriceHistory) error {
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

func (r *StockPriceHistoryRepository) GetPriceOnDate(ctx context.Context, symbol string, day time.Time) (*model.StockPriceHistory, error) {
    start := day.Truncate(24 * time.Hour)
    end := start.Add(24 * time.Hour)

    var entry model.StockPriceHistory

    err := r.DB.WithContext(ctx).
        Where("stock_symbol = ?", symbol).
        Where("captured_at >= ? AND captured_at < ?", start, end).
        First(&entry).Error

    if err != nil {
        return nil, err
    }

    return &entry, nil
}
