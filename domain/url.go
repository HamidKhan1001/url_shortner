package domain

import (
	"context"
	"errors"
	"time"
)

var (
	// ErrNotFound is returned when a short code or long URL has no record.
	ErrNotFound = errors.New("url not found")
	// ErrInvalidURL is returned when the submitted URL cannot be parsed.
	ErrInvalidURL = errors.New("invalid url format")
	// ErrCodeConflict is returned by the repository when a short code already exists.
	ErrCodeConflict = errors.New("short code already exists")
)

// URL represents the core business entity for a URL.
type URL struct {
	ID        int64     `json:"-" gorm:"primaryKey;autoIncrement"`
	ShortCode string    `json:"short_code" gorm:"uniqueIndex;not null"`
	LongURL   string    `json:"long_url" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`
}

// URLUseCase represents the business logic interfaces.
type URLUseCase interface {
	ShortenURL(ctx context.Context, longURL string) (*URL, error)
	ResolveURL(ctx context.Context, shortCode string) (string, error)
}

// URLRepository represents the data access interface.
type URLRepository interface {
	Create(ctx context.Context, url *URL) error
	GetByShortCode(ctx context.Context, shortCode string) (*URL, error)
	GetByLongURL(ctx context.Context, longURL string) (*URL, error)
}
