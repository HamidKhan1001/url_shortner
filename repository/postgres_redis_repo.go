package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/portfolio/url-shortener/domain"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type postgresRedisRepo struct {
	db    *gorm.DB
	cache *redis.Client
}

// NewPostgresRedisRepo creates a repository using PostgreSQL for persistence and Redis for high-availability caching.
func NewPostgresRedisRepo(db *gorm.DB, cache *redis.Client) domain.URLRepository {
	return &postgresRedisRepo{
		db:    db,
		cache: cache,
	}
}

func (r *postgresRedisRepo) Create(ctx context.Context, url *domain.URL) error {
	// Insert into PostgreSQL
	if err := r.db.WithContext(ctx).Create(url).Error; err != nil {
		return err
	}

	// Cache proactively to improve read performance immediately after creation
	// The cache TTL can be configured; 24 hours is a sensible default for active links.
	urlBytes, _ := json.Marshal(url)
	r.cache.Set(ctx, "short:"+url.ShortCode, urlBytes, 24*time.Hour)
	r.cache.Set(ctx, "long:"+url.LongURL, urlBytes, 24*time.Hour)

	return nil
}

func (r *postgresRedisRepo) GetByShortCode(ctx context.Context, shortCode string) (*domain.URL, error) {
	// 1. Try to get from Cache (Redis)
	cacheKey := "short:" + shortCode
	cachedData, err := r.cache.Get(ctx, cacheKey).Result()
	if err == nil {
		var url domain.URL
		if err := json.Unmarshal([]byte(cachedData), &url); err == nil {
			return &url, nil // Cache Hit
		}
	} else if !errors.Is(err, redis.Nil) {
		// Log cache error in a real app, but proceed to DB fallback for high availability
	}

	// 2. Cache Miss - Get from Database
	var url domain.URL
	if err := r.db.WithContext(ctx).Where("short_code = ?", shortCode).First(&url).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("url not found")
		}
		return nil, err
	}

	// 3. Set Cache for future requests
	urlBytes, _ := json.Marshal(&url)
	r.cache.Set(ctx, cacheKey, urlBytes, 24*time.Hour)

	return &url, nil
}

func (r *postgresRedisRepo) GetByLongURL(ctx context.Context, longURL string) (*domain.URL, error) {
	// 1. Try to get from Cache
	cacheKey := "long:" + longURL
	cachedData, err := r.cache.Get(ctx, cacheKey).Result()
	if err == nil {
		var url domain.URL
		if err := json.Unmarshal([]byte(cachedData), &url); err == nil {
			return &url, nil // Cache Hit
		}
	}

	// 2. Cache Miss - Get from Database
	var url domain.URL
	if err := r.db.WithContext(ctx).Where("long_url = ?", longURL).First(&url).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("url not found")
		}
		return nil, err
	}

	// 3. Set Cache
	urlBytes, _ := json.Marshal(&url)
	r.cache.Set(ctx, cacheKey, urlBytes, 24*time.Hour)

	return &url, nil
}
