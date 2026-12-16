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
	// ErrURLExists is returned by the repository when the long URL was already stored,
	// for example by a concurrent request. The caller should read the existing record.
	ErrURLExists = errors.New("long url already exists")
)

// URL represents the core business entity for a URL.
type URL struct {
	ID        int64  `json:"-" gorm:"primaryKey;autoIncrement"`
	ShortCode string `json:"short_code" gorm:"uniqueIndex;not null"`
	LongURL   string `json:"long_url" gorm:"not null"`
	// LongURLHash is the SHA-256 of LongURL (hex). It carries the unique index that stops
	// two requests from storing the same URL under different codes. A hash is indexed
	// instead of the URL itself because long URLs can exceed PostgreSQL's index row limit.
	// Nullable so rows created before this column existed do not collide.
	LongURLHash *string   `json:"-" gorm:"uniqueIndex;size:64"`
	CreatedAt   time.Time `json:"created_at"`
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
