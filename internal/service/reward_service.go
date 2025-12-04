package service

import (
	"context"
	"errors"
	"fmt"

	models "stocky/internal/model"
	"stocky/internal/repository"
	redisqueue "stocky/pkg/queue/redis"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type RewardService struct {
	Queue           *redisqueue.RedisQueue
	RewardRepo      *repository.RewardRepository
	TransactionRepo *repository.TransactionRepository
	LedgerRepo      *repository.LedgerRepository
    StockPriceRepo  *repository.StockPriceRepository
	DB              *gorm.DB
	Logger          *logrus.Logger
}

// NewRewardService - constructor
func NewRewardService(queue *redisqueue.RedisQueue, db *gorm.DB, logger *logrus.Logger) *RewardService {
	if logger == nil {
		logger = logrus.New()
	}

	return &RewardService{
		Queue:           queue,
		DB:              db,
		RewardRepo:      repository.NewRewardRepository(db),
		TransactionRepo: repository.NewTransactionRepository(db),
		LedgerRepo:      repository.NewLedgerRepository(db),
        StockPriceRepo:  repository.NewStockPriceRepository(db),
		Logger:          logger,
	}
}

type RewardRequest struct {
	UserID      string  `json:"userId" binding:"required"`
	StockSymbol string  `json:"stockSymbol" binding:"required"`
	Units       float64 `json:"units" binding:"required"`
	RequestID   string  `json:"requestId" binding:"required"`
}

// CreateRewardFromRequest - ADDED ctx parameter
func (s *RewardService) CreateRewardFromRequest(ctx context.Context, req RewardRequest) (string, string, error) {
	// Validation
	if req.UserID == "" || req.StockSymbol == "" || req.Units <= 0 || req.RequestID == "" {
		return "", "FAILED", errors.New("invalid reward request")
	}

	// check if stock symbol exists
	exists, err := s.StockPriceRepo.StockSymbolExists(ctx, req.StockSymbol)
	if err != nil {
		return "", "FAILED", err
	}   
	if !exists {
		return "", "FAILED", fmt.Errorf("stock symbol %s does not exist", req.StockSymbol)
	}
	

	// Generate reward ID
	rewardID := uuid.New().String()

	// Insert Reward into reward_events table - ADDED ctx
	err = s.RewardRepo.InsertReward(ctx, rewardID, req.UserID, req.StockSymbol, req.Units, req.RequestID)
	if err != nil {
		return "", "FAILED", err
	}

	// Enqueue job in Redis queue - ADDED ctx
	if err := s.Queue.Enqueue(ctx, rewardID); err != nil {
		return "", "FAILED", err
	}
	
	s.Logger.WithField("reward_id", rewardID).Info("Enqueued reward job")
	
	// Return Response
	return rewardID, "PENDING", nil
}

// getReward - ADDED ctx parameter
func (s *RewardService) getReward(ctx context.Context, id string) (*models.RewardEvent, error) {
	var reward models.RewardEvent
	err := s.DB.WithContext(ctx).First(&reward, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &reward, nil
}

func (s *RewardService) fetchPrice(symbol string) (float64, string, error) {
	stock, err := s.StockPriceRepo.GetPrice(context.Background(), symbol)
    if err != nil {
        return 0, "", err
    }
    
    if stock.PriceNSE > stock.PriceBSE {
        return stock.PriceNSE, "NSE", nil
    }

    return stock.PriceBSE, "BSE", nil

}

// makeTransaction - ADDED ctx parameter
func (s *RewardService) makeTransaction(ctx context.Context, reward *models.RewardEvent, price float64, exchange string) error {
	// Compute basic values
	units := reward.Units
	baseAmount := units * price

	brokerage := baseAmount * 0.005   // 0.5% of base amount
	stt := baseAmount * 0.001         // 0.1% of base amount
	gst := brokerage * 0.18           // 18% of brokerage
	stampDuty := baseAmount * 0.00015 // 0.015% of base amount

	total := baseAmount + brokerage + stt + gst + stampDuty

	// Build transaction model
	txn := &models.Transaction{
		ID:           uuid.New(),
		RewardID:     reward.ID,
		Exchange:     exchange,
		StockSymbol:  reward.StockSymbol,
		Units:        units,
		PricePerUnit: price,

		BaseAmount:   baseAmount,
		BrokerageFee: brokerage,
		STTFee:       stt,
		GSTFee:       gst,
		StampDutyFee: stampDuty,
		TotalAmount:  total,

		CreatedAt: time.Now(),
	}

	// Save to database - ADDED ctx
	if err := s.TransactionRepo.CreateTransaction(ctx, txn); err != nil {
		return err
	}

	// ADDED ctx to Transaction
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// LEDGER ENTRIES
		entries := []*models.LedgerEntry{
			// Debit stock asset
			{
				ID:            uuid.New(),
				RewardID:      reward.ID,
				TransactionID: txn.ID,
				Account:       "STOCK_ASSET_" + reward.StockSymbol,
				EntryType:     "DEBIT",
				Amount:        baseAmount,
			},
			// Debit brokerage expense
			{
				ID:            uuid.New(),
				RewardID:      reward.ID,
				TransactionID: txn.ID,
				Account:       "BROKERAGE_EXPENSE",
				EntryType:     "DEBIT",
				Amount:        brokerage,
			},
			// Debit STT
			{
				ID:            uuid.New(),
				RewardID:      reward.ID,
				TransactionID: txn.ID,
				Account:       "STT_EXPENSE",
				EntryType:     "DEBIT",
				Amount:        stt,
			},
			// Debit GST
			{
				ID:            uuid.New(),
				RewardID:      reward.ID,
				TransactionID: txn.ID,
				Account:       "GST_EXPENSE",
				EntryType:     "DEBIT",
				Amount:        gst,
			},
			// Debit Stamp duty
			{
				ID:            uuid.New(),
				RewardID:      reward.ID,
				TransactionID: txn.ID,
				Account:       "STAMP_DUTY_EXPENSE",
				EntryType:     "DEBIT",
				Amount:        stampDuty,
			},
			// Credit CASH (single credit entry)
			{
				ID:            uuid.New(),
				RewardID:      reward.ID,
				TransactionID: txn.ID,
				Account:       "CASH",
				EntryType:     "CREDIT",
				Amount:        total,
			},
		}

		for _, entry := range entries {
			if err := s.LedgerRepo.WithTx(tx).CreateEntry(ctx, entry); err != nil {
				return err
			}
		}
		return nil
	})
	return err
}

// processWithRetry - ADDED ctx parameter
func (s *RewardService) processWithRetry(ctx context.Context, reward *models.RewardEvent, price float64, exchange string) error {
	var err error

	for attempt := 1; attempt <= 3; attempt++ {
		// Check if context was canceled
		select {
		case <-ctx.Done():
			return fmt.Errorf("processing canceled: %w", ctx.Err())
		default:
		}

		err = s.makeTransaction(ctx, reward, price, exchange)
		if err == nil {
			return nil // success
		}

		s.Logger.WithFields(logrus.Fields{
			"reward_id": reward.ID,
			"attempt":   attempt,
			"error":     err.Error(),
		}).Warn("Transaction attempt failed")

		// Optional: add small delay between retries
		if attempt < 3 {
			time.Sleep(time.Duration(attempt) * time.Second)
		}
	}

	return err // after 3 failures
}

// ProcessRewardJob - ADDED ctx parameter (called by worker)
func (s *RewardService) ProcessRewardJob(ctx context.Context, rewardID string) error {
	s.Logger.WithField("reward_id", rewardID).Info("Processing reward job")

	// Fetch reward details - ADDED ctx
	reward, err := s.getReward(ctx, rewardID)
	if err != nil {
		s.Logger.WithError(err).Error("Failed to fetch reward")
		return err
	}

	// Update to PROCESSING - ADDED ctx
	if err := s.RewardRepo.UpdateRewardStatus(ctx, rewardID, "PROCESSING"); err != nil {
		s.Logger.WithError(err).Error("Failed to update status to PROCESSING")
		return err
	}

	// Get price from external API (or mock for now)
	price, exchange, err := s.fetchPrice(reward.StockSymbol)
	if err != nil {
		s.Logger.WithError(err).Error("Failed to fetch price")
		s.RewardRepo.UpdateRewardStatus(ctx, rewardID, "FAILED")
		return err
	}

	// Perform transaction with retries - ADDED ctx
	if err := s.processWithRetry(ctx, reward, price, exchange); err != nil {
		s.Logger.WithError(err).Error("Failed to process transaction")
		s.RewardRepo.UpdateRewardStatus(ctx, rewardID, "FAILED")
		return err
	}

	// Mark COMPLETED - ADDED ctx
	if err := s.RewardRepo.UpdateRewardStatus(ctx, rewardID, "COMPLETED"); err != nil {
		s.Logger.WithError(err).Error("Failed to update status to COMPLETED")
		return err
	}

	s.Logger.WithField("reward_id", rewardID).Info("Reward job completed successfully")
	return nil
}