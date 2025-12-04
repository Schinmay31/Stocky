package repository

import (
	"context"
	"stocky/internal/model"

	"gorm.io/gorm"
)

type StockPriceRepository struct {
	DB *gorm.DB
}

func NewStockPriceRepository(db *gorm.DB) *StockPriceRepository {
	return &StockPriceRepository{DB: db}
}

func (r *StockPriceRepository) GetAll(ctx context.Context) ([]model.StockPrice, error) {
	var list []model.StockPrice
	err := r.DB.WithContext(ctx).Find(&list).Error
	return list, err
}

func (r *StockPriceRepository) GetPrice(ctx context.Context, symbol string) (*model.StockPrice, error) {
    var price model.StockPrice
    err := r.DB.WithContext(ctx).Where("stock_symbol = ?", symbol).First(&price).Error
    if err != nil {
        return nil, err
    }
    return &price, nil
}

func (r *StockPriceRepository) StockSymbolExists(ctx context.Context, symbol string) (bool, error) {
	var count int64
	err := r.DB.WithContext(ctx).Model(&model.StockPrice{}).Where("stock_symbol = ?", symbol).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *StockPriceRepository) UpdatePrices(ctx context.Context, symbol string, nse float64, bse float64) error {
	return r.DB.WithContext(ctx).
		Model(&model.StockPrice{}).
		Where("stock_symbol = ?", symbol).
		Updates(map[string]interface{}{
			"price_nse": nse,
			"price_bse": bse,
		}).Error
}

