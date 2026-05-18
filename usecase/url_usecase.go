package usecase

import (
	"context"
	"errors"
	"net/url"
	"time"

	"github.com/portfolio/url-shortener/domain"
	"github.com/portfolio/url-shortener/pkg/base62"
)

type urlUseCase struct {
	urlRepo domain.URLRepository
}

// NewURLUseCase creates a new URL UseCase with the given repository.
func NewURLUseCase(repo domain.URLRepository) domain.URLUseCase {
	return &urlUseCase{
		urlRepo: repo,
	}
}

func (u *urlUseCase) ShortenURL(ctx context.Context, longURL string) (*domain.URL, error) {
	// Validate URL
	if _, err := url.ParseRequestURI(longURL); err != nil {
		return nil, errors.New("invalid url format")
	}

	// Check if long URL already exists
	existingURL, err := u.urlRepo.GetByLongURL(ctx, longURL)
	if err == nil && existingURL != nil {
		return existingURL, nil // Return existing short code
	}

	// Generate a unique short code
	// In a real high-scale production system, we'd handle collision retries here
	// or use a distributed ID generator (e.g., Snowflake) to guarantee uniqueness before encoding.
	// For 62^7 combinations, collisions are incredibly rare.
	shortCode, err := base62.GenerateRandomString(7)
	if err != nil {
		return nil, err
	}

	newURL := &domain.URL{
		ShortCode: shortCode,
		LongURL:   longURL,
		CreatedAt: time.Now(),
	}

	// Save to Repository
	if err := u.urlRepo.Create(ctx, newURL); err != nil {
		return nil, err
	}

	return newURL, nil
}

func (u *urlUseCase) ResolveURL(ctx context.Context, shortCode string) (string, error) {
	if len(shortCode) == 0 {
		return "", errors.New("short code cannot be empty")
	}

	urlObj, err := u.urlRepo.GetByShortCode(ctx, shortCode)
	if err != nil {
		return "", err // Repo might return a "not found" error which will be handled by delivery layer
	}

	return urlObj.LongURL, nil
}
