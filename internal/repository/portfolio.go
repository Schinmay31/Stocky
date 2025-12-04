package repository

import (
	"context"

	model "stocky/internal/model"

	"gorm.io/gorm"
)

type PortfolioRepository struct {
	DB  *gorm.DB
	Ctx context.Context
}

func NewPortfolioRepository(db *gorm.DB) *PortfolioRepository {
	return &PortfolioRepository{DB: db}
}

func (r *PortfolioRepository) GetHoldingsByUserID(ctx context.Context ,userID string) ([]model.PortfolioHolding, error) {
	var holdings []model.PortfolioHolding
	if err := r.DB.WithContext(r.Ctx).Where("user_id = ?", userID).Find(&holdings).Error; err != nil {
		return nil, err
	}
	return holdings, nil
}


