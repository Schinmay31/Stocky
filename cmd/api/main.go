package main

import (
	"fmt"
	"log"
	"os"

	"context"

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
	Ctx = context.Background()
)

func initDB() {
	dsn := os.Getenv("DB_URL") // e.g., "postgres://user:pass@localhost:5432/assignment?sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logrus.Fatal("Failed to connect to Postgres: ", err)
	}
	db.AutoMigrate(
		&models.RewardEvent{},
		&models.User{},
		&models.Transaction{},
		&models.LedgerEntry{},
		&models.PortfolioHolding{},
	)

       // -----------------------------
    // 2 Seed 5 users if table empty
    // -----------------------------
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

	_, err = RDB.Ping(Ctx).Result()
	if err != nil {
		log.Fatal("Failed to connect to Redis:", err)
	}

	log.Println("Redis connected")
}

func main() {
	// Load environment variables (.env)
	godotenv.Load()

	// Initialize logger
	logrus.SetFormatter(&logrus.JSONFormatter{})

	// Initialize DB and Redis
	initDB()
	initRedis()

	//initialize queue
	queue := redisQueue.NewQueue(RDB, Ctx, "reward_queue")

	// Initialize Service and Handler
	rewardService := service.NewRewardService(queue, Ctx, DB)
	rewardHandler := handler.NewRewardHandler(rewardService)

    // Initialize & start reward queue worker
    rewardWorker := worker.NewRewardWorker(queue, rewardService, Ctx) 
    go rewardWorker.Start()

	// Initialize Gin router
	r := gin.Default()

	// -------------------------------
	// Add your middleware here
	// r.Use(MyMiddleware)
	// -------------------------------

	// Define routes
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	// Reward endpoints
	r.POST("/reward", rewardHandler.CreateReward)
	// r.GET("/today-stocks/{userId}",)
	// `GET /historical-inr/{userId}`** – Return the INR value of the user’s stock rewards for all past days (up to yesterday).
	// - **`GET /stats/{userId}`** – Return:
	// `/portfolio/{userId}`

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	logrus.Infof("Server running on port %s", port)
	if err := r.Run(fmt.Sprintf(":%s", port)); err != nil {
		log.Fatal(err)
	}
}
