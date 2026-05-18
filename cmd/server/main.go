package main

import (
	"context"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/portfolio/url-shortener/delivery/http"
	"github.com/portfolio/url-shortener/domain"
	"github.com/portfolio/url-shortener/repository"
	"github.com/portfolio/url-shortener/usecase"
)

func main() {
	// Load environment variables if .env file exists (ignore error for production where env vars are injected)
	_ = godotenv.Load()

	// 1. Initialize Database (PostgreSQL)
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=localhost user=postgres password=postgres dbname=urlshortener port=5432 sslmode=disable"
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto-migrate the schema
	err = db.AutoMigrate(&domain.URL{})
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// 2. Initialize Cache (Redis)
	redisAddr := os.Getenv("REDIS_URL")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}
	redisClient := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})
	if err := redisClient.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("Failed to connect to redis: %v", err)
	}

	// 3. Dependency Injection (Clean Architecture)
	urlRepo := repository.NewPostgresRedisRepo(db, redisClient)
	urlUseCase := usecase.NewURLUseCase(urlRepo)

	// 4. Setup Router (Gin)
	router := gin.Default()
	
	// Add a simple health check endpoint for deployment probes (e.g., Kubernetes)
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "UP"})
	})

	http.NewURLHandler(router, urlUseCase)

	// 5. Start Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server starting on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
