package usecase

import (
	"context"
	"errors"
	"net/url"
	"time"

	"github.com/HamidKhan1001/url_shortner/domain"
	"github.com/HamidKhan1001/url_shortner/pkg/base62"
)

const (
	codeLength      = 7
	maxCodeAttempts = 5
)

// ErrCodeExhausted is returned when every generated short code collided.
var ErrCodeExhausted = errors.New("could not allocate a unique short code")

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
		return nil, domain.ErrInvalidURL
	}

	// Return the existing short code if this URL was already shortened.
	existingURL, err := u.urlRepo.GetByLongURL(ctx, longURL)
	if err == nil && existingURL != nil {
		return existingURL, nil
	}
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}

	// Codes are random, so a collision is possible but rare (62^7 combinations).
	// The unique index is the source of truth: on conflict, retry with a new code.
	for attempt := 0; attempt < maxCodeAttempts; attempt++ {
		shortCode, err := base62.GenerateRandomString(codeLength)
		if err != nil {
			return nil, err
		}

		newURL := &domain.URL{
			ShortCode: shortCode,
			LongURL:   longURL,
			CreatedAt: time.Now(),
		}

		err = u.urlRepo.Create(ctx, newURL)
		if err == nil {
			return newURL, nil
		}
		if errors.Is(err, domain.ErrURLExists) {
			// A concurrent request stored this URL first; return its code.
			return u.urlRepo.GetByLongURL(ctx, longURL)
		}
		if !errors.Is(err, domain.ErrCodeConflict) {
			return nil, err
		}
	}
	return nil, ErrCodeExhausted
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
