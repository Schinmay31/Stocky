package repository

import (
	"context"

	model "stocky/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type StockPriceRepository struct {
	DB  *gorm.DB
	Ctx context.Context
}

func NewStockPriceRepository(db *gorm.DB, ctx context.Context) *StockPriceRepository {
	return &StockPriceRepository{DB: db, Ctx: ctx}
}

func (r *StockPriceRepository) UpsertPrice(price *model.StockPrice) error {
	return r.DB.WithContext(r.Ctx).
		Clauses(
			clause.OnConflict{
				Columns:   []clause.Column{{Name: "stock_symbol"}},
				DoUpdates: clause.AssignmentColumns([]string{"price_in_inr", "updated_at"}),
			},
		).
		Create(price).Error
}

func (r *StockPriceRepository) GetPrice(stockSymbol string) (*model.StockPrice, error) {
	var sp model.StockPrice
	if err := r.DB.WithContext(r.Ctx).First(&sp, "stock_symbol = ?", stockSymbol).Error; err != nil {
		return nil, err
	}
	return &sp, nil
}
