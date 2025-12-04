package model

import (
	"time"

	"github.com/google/uuid"
)

//
// ------------------------------
// USERS
// ------------------------------
//

type User struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name      string    `gorm:"type:text"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

//
// ------------------------------
// REWARD EVENTS
// ------------------------------
//

type RewardEvent struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID          uuid.UUID `gorm:"type:uuid;not null"`
	User            User      `gorm:"foreignKey:UserID"`
	StockSymbol     string    `gorm:"type:text;not null"`
	Units           float64   `gorm:"type:numeric(18,6);not null"`
	RewardTimestamp time.Time `gorm:"not null"`
	Status          string    `gorm:"type:text;not null"`
	RequestID       string    `gorm:"type:text;unique"`
	CreatedAt       time.Time `gorm:"autoCreateTime"`
}

//
// ------------------------------
// TRANSACTIONS
// ------------------------------
//

type Transaction struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey"`
	RewardID       uuid.UUID `gorm:"type:uuid;not null"`
	Reward         RewardEvent `gorm:"foreignKey:RewardID"`
	Exchange       string    `gorm:"type:text;not null"` // NSE / BSE
	StockSymbol    string    `gorm:"type:text;not null"`
	Units          float64   `gorm:"type:numeric(18,6);not null"`
	PricePerUnit   float64   `gorm:"type:numeric(18,4);not null"`
	BaseAmount     float64   `gorm:"type:numeric(18,4);not null"`
	BrokerageFee   float64   `gorm:"type:numeric(18,4);not null"`
	STTFee         float64   `gorm:"type:numeric(18,4);not null"`
	GSTFee         float64   `gorm:"type:numeric(18,4);not null"`
	StampDutyFee   float64   `gorm:"type:numeric(18,4);not null"`
	TotalAmount    float64   `gorm:"type:numeric(18,4);not null"`
	CreatedAt      time.Time `gorm:"autoCreateTime"`
}

//
// ------------------------------
// LEDGER ENTRIES
// ------------------------------
//

type LedgerEntry struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey"`
	RewardID      uuid.UUID `gorm:"type:uuid;not null"`
	Reward        RewardEvent `gorm:"foreignKey:RewardID"`
	TransactionID uuid.UUID `gorm:"type:uuid"`
	Transaction   Transaction `gorm:"foreignKey:TransactionID"`
	Account       string      `gorm:"type:text;not null"` // CASH, BROKERAGE_EXPENSE, STOCK_ASSET, etc.
	EntryType     string      `gorm:"type:text;not null"` // DEBIT / CREDIT
	Amount        float64     `gorm:"type:numeric(18,4);not null"`
	CreatedAt     time.Time   `gorm:"autoCreateTime"`
}

//
// ------------------------------
// PORTFOLIO HOLDINGS
// ------------------------------
//

type PortfolioHolding struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID       uuid.UUID `gorm:"type:uuid;not null"`
	User         User      `gorm:"foreignKey:UserID"`
	StockSymbol  string    `gorm:"type:text;not null"`
	TotalUnits   float64   `gorm:"type:numeric(18,6);not null"`
	AvgBuyPrice  float64   `gorm:"type:numeric(18,4);not null"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime"`

	// Unique Constraint
	// UNIQUE (user_id, stock_symbol)
}

//
// ------------------------------
// STOCK PRICES
// ------------------------------
//

type StockPrice struct {
    ID              uuid.UUID `gorm:"type:uuid;primaryKey"`
    StockSymbol     string    `gorm:"type:text;unique;not null"`
    PriceNSE        float64   `gorm:"type:numeric(18,4);not null"`
    PriceBSE        float64   `gorm:"type:numeric(18,4);not null"`
    UpdatedAt       time.Time `gorm:"autoUpdateTime"`
}

//
// ------------------------------
// STOCK PRICE HISTORY
// ------------------------------
//

type StockPriceHistory struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	StockSymbol string    `gorm:"type:text;not null"`
	PriceNSE    float64   `gorm:"type:numeric(18,4);not null"`
	PriceBSE    float64   `gorm:"type:numeric(18,4);not null"`
	CapturedAt  time.Time `gorm:"not null"` // usually end-of-day
}
