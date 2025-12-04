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

	"stocky/internal/handler"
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

	// Start worker(s) with context
	// Option 1: Single worker
	rewardWorker := worker.NewRewardWorker(queue, rewardService, logger)
	go func() {
		if err := rewardWorker.Start(ctx); err != nil && err != context.Canceled {
			logger.WithError(err).Error("Worker stopped with error")
		}
	}()

	//  Multiple workers for parallel processing
	// Uncomment to run 3 workers instead of 1
	// worker.StartMultiple(ctx, 3, queue, rewardService, logger)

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
		api.POST("/reward", rewardHandler.CreateReward)
		// api.GET("/today-stocks/:userId", rewardHandler.GetTodayStocks)
		// api.GET("/historical-inr/:userId", rewardHandler.GetHistoricalINR)
		// api.GET("/stats/:userId", rewardHandler.GetStats)
		// api.GET("/portfolio/:userId", rewardHandler.GetPortfolio)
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