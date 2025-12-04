package service

import (
	"context"
	"sort"
	"stocky/internal/repository"
	"time"

	"fmt"
	models "stocky/internal/model"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type PortfolioService struct {
	PortfolioRepo *repository.PortfolioRepository
	RewardRepo    *repository.RewardRepository
	TxnRepo       *repository.TransactionRepository
	StockPriceRepo *repository.StockPriceRepository
    StockHistoryRepo *repository.StockPriceHistoryRepository
	DB            *gorm.DB
	Logger        *logrus.Logger
}

func NewPortfolioService(db *gorm.DB, logger *logrus.Logger) *PortfolioService {
	if logger == nil {
		logger = logrus.New()
	}

	return &PortfolioService{
		PortfolioRepo: repository.NewPortfolioRepository(db),
		RewardRepo:    repository.NewRewardRepository(db),
		TxnRepo:       repository.NewTransactionRepository(db),
		StockPriceRepo: repository.NewStockPriceRepository(db),
        StockHistoryRepo: repository.NewStockPriceHistoryRepository(db),
		DB:            db,
		Logger:        logger,
	}
}

func (s *PortfolioService) GetTodayStocks(ctx context.Context, userID string) (interface{}, error) {
	return s.RewardRepo.FetchTodayStocks(ctx, userID)
}

func (s *PortfolioService) GetHistoricalINR(ctx context.Context, userID string) (interface{}, error) {
    // 1. Get ALL rewards for the user
    rewards, err := s.RewardRepo.FetchAllRewards(ctx, userID)
    if err != nil {
        return nil, err
    }

    if len(rewards) == 0 {
        return map[string]float64{}, nil
    }

    // 2. Group rewards by day they were given
    grouped := map[string][]models.RewardEvent{}
    uniqueDays := []time.Time{}

    for _, evt := range rewards {
        day := evt.RewardTimestamp.Truncate(24 * time.Hour)
        key := day.Format("2006-01-02")

        grouped[key] = append(grouped[key], evt)
    }

    // 3. Extract sorted days (exclude today)
    today := time.Now().Truncate(24 * time.Hour)
    for dayStr := range grouped {
        d, _ := time.Parse("2006-01-02", dayStr)
        if d.Before(today) {
            uniqueDays = append(uniqueDays, d)
        }
    }
    sort.Slice(uniqueDays, func(i, j int) bool { return uniqueDays[i].Before(uniqueDays[j]) })

    // 4. Running holdings {symbol → total units as of that date}
    holdings := map[string]float64{}
    historicalValues := map[string]float64{}

    for _, day := range uniqueDays {
        key := day.Format("2006-01-02")

        // Add new rewards for THIS day to holdings
        for _, evt := range grouped[key] {
            holdings[evt.StockSymbol] += evt.Units
        }

        // 5. Compute valuation for that day
        totalValue := 0.0

        for symbol, units := range holdings {
            // price on that day
            priceEntry, err := s.StockHistoryRepo.GetPriceOnDate(ctx, symbol, day)
            if err != nil {
                continue // skip stocks without snapshot
            }

            // valuation = units * average(priceNSE, priceBSE)
            price := (priceEntry.PriceNSE + priceEntry.PriceBSE) / 2
            totalValue += units * price
        }

        historicalValues[key] = totalValue
    }

    return historicalValues, nil
}


func (s *PortfolioService) GetStats(ctx context.Context, userID string) (interface{}, error) {
    events, err := s.RewardRepo.FetchTodayStocks(ctx, userID)
    if err != nil {
        return nil, err
    }

    rewardEvents, ok := events.([]models.RewardEvent)
    if !ok {
        return nil, fmt.Errorf("invalid type returned from repository")
    }

    // Per-stock stats structure
    type StockStats struct {
        Units    float64 `json:"units"`
        Count    int     `json:"count"`
        PriceNSE float64 `json:"priceNSE"`
        PriceBSE float64 `json:"priceBSE"`
        ValueNSE float64 `json:"valueNSE"`
        ValueBSE float64 `json:"valueBSE"`
    }

    stats := make(map[string]StockStats)

    var totalPortfolioValueNSE float64 = 0
    var totalPortfolioValueBSE float64 = 0

    for _, evt := range rewardEvents {
        current := stats[evt.StockSymbol]

        // fetch price
        priceInfo, err := s.StockPriceRepo.GetPrice(ctx, evt.StockSymbol)
        if err != nil {
            return nil, fmt.Errorf("failed to fetch price for %s: %w", evt.StockSymbol, err)
        }

        // incremental value for this reward event
        incrementalValueNSE := evt.Units * priceInfo.PriceNSE
        incrementalValueBSE := evt.Units * priceInfo.PriceBSE

        // update global totals
        totalPortfolioValueNSE += incrementalValueNSE
        totalPortfolioValueBSE += incrementalValueBSE

        // update per-stock totals
        current.Units += evt.Units
        current.Count++

        current.PriceNSE = priceInfo.PriceNSE
        current.PriceBSE = priceInfo.PriceBSE

        current.ValueNSE += incrementalValueNSE
        current.ValueBSE += incrementalValueBSE

        stats[evt.StockSymbol] = current
    }

    // final response wrapper
    response := map[string]interface{}{
        "totalValueNSE": totalPortfolioValueNSE,
        "totalValueBSE": totalPortfolioValueBSE,
        "stocks":        stats,
    }

    return response, nil
}




func (s *PortfolioService) GetPortfolio(ctx context.Context, userID string) (interface{}, error) {
	return s.PortfolioRepo.GetHoldingsByUserID(ctx, userID)
}
