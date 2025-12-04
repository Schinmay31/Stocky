package cron

import (
	"context"
	"time"

	models "stocky/internal/model"
	"stocky/internal/repository"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type StockHistoryCron struct {
	StockRepo      *repository.StockPriceRepository
	HistoryRepo    *repository.StockPriceHistoryRepository
	Logger         *logrus.Logger
}

func NewStockHistoryCron(stockRepo *repository.StockPriceRepository, historyRepo *repository.StockPriceHistoryRepository, logger *logrus.Logger) *StockHistoryCron {
	if logger == nil {
		logger = logrus.New()
	}

	return &StockHistoryCron{
		StockRepo:   stockRepo,
		HistoryRepo: historyRepo,
		Logger:      logger,
	}
}

// Runs once per day at midnight
func (c *StockHistoryCron) RunDailySnapshot() {
	c.Logger.Info("Starting daily stock price snapshot cron")

	ticker := time.NewTicker(24 * time.Hour)

	go func() {
		for {
			<-ticker.C
			c.takeSnapshot()
		}
	}()
}

func (c *StockHistoryCron) takeSnapshot() {
	ctx := context.Background()

	stocks, err := c.StockRepo.GetAll(ctx)
	if err != nil {
		c.Logger.WithError(err).Error("Failed to fetch latest stock prices")
		return
	}

	for _, s := range stocks {
		entry := models.StockPriceHistory{
			ID:          uuid.New(),
			StockSymbol: s.StockSymbol,
			PriceNSE:    s.PriceNSE,
			PriceBSE:    s.PriceBSE,
			CapturedAt:  time.Now(),
		}

		err := c.HistoryRepo.CreateSnapshot(ctx, &entry)
		if err != nil {
			c.Logger.WithError(err).Errorf("Failed to insert price history for %s", s.StockSymbol)
			continue
		}

		c.Logger.Infof("Captured daily price snapshot for %s (NSE: %.2f, BSE: %.2f)", s.StockSymbol, s.PriceNSE, s.PriceBSE)
	}
}
