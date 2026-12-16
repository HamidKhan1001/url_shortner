package repository_test

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/HamidKhan1001/url_shortner/domain"
	"github.com/HamidKhan1001/url_shortner/repository"
	"github.com/HamidKhan1001/url_shortner/usecase"
)

// These tests need real PostgreSQL and Redis. They are skipped unless
// TEST_DATABASE_URL is set, so `go test ./...` still works without Docker.
//
//	TEST_DATABASE_URL="host=localhost user=postgres password=postgres dbname=urlshortener port=5432 sslmode=disable"
//	TEST_REDIS_URL=localhost:6379
//
// Redis database 15 is flushed before every test; do not point this at a Redis you care about.
func setup(t testing.TB) (domain.URLRepository, *gorm.DB, *redis.Client) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping integration test")
	}
	redisAddr := os.Getenv("TEST_REDIS_URL")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true})
	if err != nil {
		t.Fatalf("postgres: %v", err)
	}
	if err := db.AutoMigrate(&domain.URL{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := db.Exec("TRUNCATE TABLE urls RESTART IDENTITY").Error; err != nil {
		t.Fatalf("truncate: %v", err)
	}
	rc := redis.NewClient(&redis.Options{Addr: redisAddr, DB: 15})
	if err := rc.FlushDB(context.Background()).Err(); err != nil {
		t.Fatalf("redis: %v", err)
	}
	t.Cleanup(func() {
		rc.Close()
		if sqlDB, err := db.DB(); err == nil {
			sqlDB.Close()
		}
	})
	return repository.NewPostgresRedisRepo(db, rc), db, rc
}

func TestCreateThenResolve(t *testing.T) {
	repo, _, _ := setup(t)
	ctx := context.Background()
	if err := repo.Create(ctx, &domain.URL{ShortCode: "abc1234", LongURL: "https://example.com/a"}); err != nil {
		t.Fatal(err)
	}
	got, err := repo.GetByShortCode(ctx, "abc1234")
	if err != nil || got.LongURL != "https://example.com/a" {
		t.Fatalf("got %+v, err %v", got, err)
	}
	if _, err := repo.GetByShortCode(ctx, "nope000"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestDuplicateShortCodeIsConflict(t *testing.T) {
	repo, _, _ := setup(t)
	ctx := context.Background()
	if err := repo.Create(ctx, &domain.URL{ShortCode: "same123", LongURL: "https://example.com/a"}); err != nil {
		t.Fatal(err)
	}
	err := repo.Create(ctx, &domain.URL{ShortCode: "same123", LongURL: "https://example.com/b"})
	if !errors.Is(err, domain.ErrCodeConflict) {
		t.Fatalf("want ErrCodeConflict, got %v", err)
	}
}

// A cache outage must cost latency, not availability.
func TestResolveSurvivesRedisOutage(t *testing.T) {
	repo, _, rc := setup(t)
	ctx := context.Background()
	if err := repo.Create(ctx, &domain.URL{ShortCode: "down123", LongURL: "https://example.com/a"}); err != nil {
		t.Fatal(err)
	}
	rc.Close() // every later Redis call now fails
	got, err := repo.GetByShortCode(ctx, "down123")
	if err != nil || got.LongURL != "https://example.com/a" {
		t.Fatalf("with Redis down: got %+v, err %v", got, err)
	}
}

// Many concurrent requests for the same new URL must produce one row and one code.
func TestConcurrentShortenSameURL(t *testing.T) {
	repo, db, _ := setup(t)
	uc := usecase.NewURLUseCase(repo)
	ctx := context.Background()
	const workers = 50
	codes := make([]string, workers)
	errs := make([]error, workers)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			u, err := uc.ShortenURL(ctx, "https://example.com/the/same/page")
			if err != nil {
				errs[i] = err
				return
			}
			codes[i] = u.ShortCode
		}(i)
	}
	close(start)
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Fatalf("worker %d: %v", i, err)
		}
	}
	var rows int64
	db.Model(&domain.URL{}).Where("long_url = ?", "https://example.com/the/same/page").Count(&rows)
	if rows != 1 {
		t.Errorf("want 1 row for the URL, got %d", rows)
	}
	distinct := map[string]bool{}
	for _, c := range codes {
		distinct[c] = true
	}
	if len(distinct) != 1 {
		t.Errorf("want every caller to get the same code, got %d distinct codes", len(distinct))
	}
}

func BenchmarkResolveCacheHit(b *testing.B) {
	repo, _, _ := setup(b)
	ctx := context.Background()
	_ = repo.Create(ctx, &domain.URL{ShortCode: "hot1234", LongURL: "https://example.com/hot"})
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if _, err := repo.GetByShortCode(ctx, "hot1234"); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkResolveCacheMiss(b *testing.B) {
	repo, _, rc := setup(b)
	ctx := context.Background()
	_ = repo.Create(ctx, &domain.URL{ShortCode: "cold123", LongURL: "https://example.com/cold"})
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			rc.Del(ctx, "short:cold123") // force a PostgreSQL read each time
			if _, err := repo.GetByShortCode(ctx, "cold123"); err != nil {
				b.Fatal(err)
			}
		}
	})
}
