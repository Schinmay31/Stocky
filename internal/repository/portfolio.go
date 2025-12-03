package repository

import (
	"context"

	model "stocky/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PortfolioRepository struct {
	DB  *gorm.DB
	Ctx context.Context
}

func NewPortfolioRepository(db *gorm.DB, ctx context.Context) *PortfolioRepository {
	return &PortfolioRepository{DB: db, Ctx: ctx}
}

func (r *PortfolioRepository) CreateOrUpdateHolding(holding *model.PortfolioHolding) error {
	return r.DB.WithContext(r.Ctx).
		Clauses(
			// Upsert: update on conflict
			clause.OnConflict{
				Columns:   []clause.Column{{Name: "user_id"}, {Name: "stock_symbol"}},
				DoUpdates: clause.AssignmentColumns([]string{"total_units", "avg_buy_price", "updated_at"}),
			},
		).
		Create(holding).Error
}

func (r *PortfolioRepository) GetHoldingsByUserID(userID string) ([]model.PortfolioHolding, error) {
	var holdings []model.PortfolioHolding
	if err := r.DB.WithContext(r.Ctx).Where("user_id = ?", userID).Find(&holdings).Error; err != nil {
		return nil, err
	}
	return holdings, nil
}
