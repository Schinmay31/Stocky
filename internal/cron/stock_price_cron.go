package cron

import (
	"context"
	"math/rand"
	"time"

	"stocky/internal/repository"

	"github.com/sirupsen/logrus"
)

type StockPriceCron struct {
	StockRepo *repository.StockPriceRepository
	Logger    *logrus.Logger
}

func NewStockPriceCron(stockRepo *repository.StockPriceRepository, logger *logrus.Logger) *StockPriceCron {
	if logger == nil {
		logger = logrus.New()
	}

	return &StockPriceCron{
		StockRepo: stockRepo,
		Logger:    logger,
	}
}

// Runs every hour
func (c *StockPriceCron) RunPriceUpdater() {
	c.Logger.Info("Starting hourly stock price updater cron")

	ticker := time.NewTicker(1 * time.Hour)

	go func() {
		for range ticker.C {
			c.updatePrices()
		}
	}()
}

// Actual update logic
func (c *StockPriceCron) updatePrices() {
	ctx := context.Background()

	stocks, err := c.StockRepo.GetAll(ctx)
	if err != nil {
		c.Logger.WithError(err).Error("Failed to fetch stocks")
		return
	}

	for _, s := range stocks {

		// Random delta between -2% and +2%
		deltaNSE := (rand.Float64()*4 - 2) / 100
		deltaBSE := (rand.Float64()*4 - 2) / 100

		newNSE := s.PriceNSE * (1 + deltaNSE)
		newBSE := s.PriceBSE * (1 + deltaBSE)

		err := c.StockRepo.UpdatePrices(ctx, s.StockSymbol, newNSE, newBSE)
		if err != nil {
			c.Logger.WithError(err).Errorf("Failed to update price for %s", s.StockSymbol)
			continue
		}

		c.Logger.Infof(
			"Updated %s | NSE: %.2f → %.2f (%.2f%%), BSE: %.2f → %.2f (%.2f%%)",
			s.StockSymbol,
			s.PriceNSE, newNSE, deltaNSE*100,
			s.PriceBSE, newBSE, deltaBSE*100,
		)
	}

	c.Logger.Info("Stock price update cycle complete")
}
