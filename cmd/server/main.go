package main

import (
	"context"
	"errors"
	"log"
	nethttp "net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/HamidKhan1001/url_shortner/delivery/http"
	"github.com/HamidKhan1001/url_shortner/domain"
	"github.com/HamidKhan1001/url_shortner/repository"
	"github.com/HamidKhan1001/url_shortner/usecase"
)

func main() {
	// Load environment variables if .env file exists (ignore error for production where env vars are injected)
	_ = godotenv.Load()

	// 1. Initialize Database (PostgreSQL)
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=localhost user=postgres password=postgres dbname=urlshortener port=5432 sslmode=disable"
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true})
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

	// 5. Start server with timeouts and graceful shutdown
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	srv := &nethttp.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("Server starting on port %s", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, nethttp.ErrServerClosed) {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Graceful shutdown failed: %v", err)
	}
}
