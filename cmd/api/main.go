package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"stocky/internal/cron"
	"stocky/internal/handler"
	"stocky/internal/repository"
	"stocky/internal/service"
	"stocky/internal/worker"

	models "stocky/internal/model"
	redisQueue "stocky/pkg/queue/redis"
)

var (
	DB  *gorm.DB
	RDB *redis.Client
)

func initDB() {
	dsn := os.Getenv("DB_URL")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logrus.Fatal("Failed to connect to Postgres: ", err)
	}

	// Auto migrate tables
	if err := db.AutoMigrate(
		&models.RewardEvent{},
		&models.User{},
		&models.Transaction{},
		&models.LedgerEntry{},
		&models.PortfolioHolding{},
		&models.StockPrice{},
	); err != nil {
		logrus.Fatal("Failed to migrate database: ", err)
	}

	// Seed 5 users if table empty
	var count int64
	db.Model(&models.User{}).Count(&count)

	if count == 0 {
		users := []models.User{
			{ID: uuid.New(), Name: "Chinmay Sabnis"},
			{ID: uuid.New(), Name: "Rahul Sharma"},
			{ID: uuid.New(), Name: "Aditi Mehta"},
			{ID: uuid.New(), Name: "Karan Patel"},
			{ID: uuid.New(), Name: "Sneha Desai"},
		}

		if err := db.Create(&users).Error; err != nil {
			logrus.Fatal("Failed to seed users: ", err)
		}

		logrus.Info("Seeded 5 users")
	}

	//  seed 10 Indian stock prices if table empty  10 nse + 10bse
	var stockCount int64
	db.Model(&models.StockPrice{}).Count(&stockCount)

	if stockCount == 0 {
		stockPrices := []models.StockPrice{
			{ID: uuid.New(), StockSymbol: "RELIANCE", PriceNSE: 2500.10, PriceBSE: 2501.00},
			{ID: uuid.New(), StockSymbol: "TCS", PriceNSE: 3450.60, PriceBSE: 3450.30},
			{ID: uuid.New(), StockSymbol: "INFY", PriceNSE: 1560.75, PriceBSE: 1560.00},
			{ID: uuid.New(), StockSymbol: "HDFCBANK", PriceNSE: 1685.25, PriceBSE: 1686.00},
			{ID: uuid.New(), StockSymbol: "ICICIBANK", PriceNSE: 965.40, PriceBSE: 966.00},
			{ID: uuid.New(), StockSymbol: "SBIN", PriceNSE: 645.80, PriceBSE: 646.00},
			{ID: uuid.New(), StockSymbol: "HINDUNILVR", PriceNSE: 2540.00, PriceBSE: 2539.93},
			{ID: uuid.New(), StockSymbol: "BAJFINANCE", PriceNSE: 7100.90, PriceBSE: 7101.00},
			{ID: uuid.New(), StockSymbol: "ITC", PriceNSE: 440.55, PriceBSE: 440.00},
			{ID: uuid.New(), StockSymbol: "LT", PriceNSE: 3420.30, PriceBSE: 3421.00},
		}

		if err := db.Create(&stockPrices).Error; err != nil {
			logrus.Fatal("Failed to seed stock prices: ", err)
		}

		logrus.Info("Seeded 10 Indian stock prices")
	}

	DB = db
	logrus.Info("Postgres connected")
}

func initRedis() {
	redisURL := os.Getenv("REDIS_URL")
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Fatal("Invalid Redis URL:", err)
	}

	RDB = redis.NewClient(opt)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = RDB.Ping(ctx).Result()
	if err != nil {
		log.Fatal("Failed to connect to Redis:", err)
	}

	log.Println("Redis connected")
}

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		logrus.Warn("No .env file found, using environment variables")
	}

	// Initialize logger
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{})
	logger.SetLevel(logrus.InfoLevel)

	// Initialize DB and Redis
	initDB()
	initRedis()

	// Create a root context that we can cancel
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize queue
	queue := redisQueue.NewQueue(RDB, "reward_queue")

	// Initialize Service and Handler
	rewardService := service.NewRewardService(queue, DB, logger)
	rewardHandler := handler.NewRewardHandler(rewardService, logger)
	portfolioService := service.NewPortfolioService(DB, logger)
	portfolioHandler := handler.NewPortfolioHandler(portfolioService, logger)
	StockPriceRepo := repository.NewStockPriceRepository(DB)
	historyRepo := repository.NewStockPriceHistoryRepository(DB)

	// Start worker with context
	//  Single worker
	rewardWorker := worker.NewRewardWorker(queue, rewardService, logger)
	go func() {
		if err := rewardWorker.Start(ctx); err != nil && err != context.Canceled {
			logger.WithError(err).Error("Worker stopped with error")
		}
	}()

	// Start stock price cron job &  // Start cron (runs hourly in background)
	stockCron := cron.NewStockPriceCron(StockPriceRepo, logger)
	stockCron.RunPriceUpdater()

	// Start stock history cron job
	historyCron := cron.NewStockHistoryCron(StockPriceRepo, historyRepo, logger)
	historyCron.RunDailySnapshot() // daily db snapshot

	// Initialize Gin router
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()

	// Add middleware
	r.Use(gin.Recovery())
	r.Use(ginLogger(logger))

	// Define routes
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"db":     "connected",
			"redis":  "connected",
		})
	})

	// API routes
	api := r.Group("/api/v1")
	{
		// Reward module
		reward := api.Group("/reward")
		{
			reward.POST("/", rewardHandler.CreateReward)
		}

		// Portfolio module
		portfolio := api.Group("/")
		{
			portfolio.GET("/today-stocks/:userId", portfolioHandler.GetTodayStocks)
			portfolio.GET("/stats/:userId", portfolioHandler.GetStats)
			portfolio.GET("/historical-inr/:userId", portfolioHandler.GetHistoricalINR)
			// portfolio.GET("/:userId", portfolioHandler.GetPortfolio)
		}
	}

	// Get port
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Create HTTP server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", port),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		logger.Infof("Server starting on port %s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Server failed to start: ", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// Cancel context to stop workers
	cancel()

	// Shutdown HTTP server with 5 second timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Fatal("Server forced to shutdown: ", err)
	}

	// Close Redis connection
	if err := RDB.Close(); err != nil {
		logger.Error("Error closing Redis connection: ", err)
	}

	// Close DB connection
	sqlDB, err := DB.DB()
	if err == nil {
		sqlDB.Close()
	}

	logger.Info("Server exited gracefully")
}

// ginLogger is a middleware that logs HTTP requests
func ginLogger(logger *logrus.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		// Process request
		c.Next()

		// Log after request
		duration := time.Since(startTime)
		logger.WithFields(logrus.Fields{
			"method":     c.Request.Method,
			"path":       c.Request.URL.Path,
			"status":     c.Writer.Status(),
			"duration":   duration.Milliseconds(),
			"ip":         c.ClientIP(),
			"user_agent": c.Request.UserAgent(),
		}).Info("HTTP Request")
	}
}
