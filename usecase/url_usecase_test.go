package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/HamidKhan1001/url_shortner/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockURLRepository is a mock implementation of domain.URLRepository
type MockURLRepository struct {
	mock.Mock
}

func (m *MockURLRepository) Create(ctx context.Context, url *domain.URL) error {
	args := m.Called(ctx, url)
	return args.Error(0)
}

func (m *MockURLRepository) GetByShortCode(ctx context.Context, shortCode string) (*domain.URL, error) {
	args := m.Called(ctx, shortCode)
	if url, ok := args.Get(0).(*domain.URL); ok {
		return url, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockURLRepository) GetByLongURL(ctx context.Context, longURL string) (*domain.URL, error) {
	args := m.Called(ctx, longURL)
	if url, ok := args.Get(0).(*domain.URL); ok {
		return url, args.Error(1)
	}
	return nil, args.Error(1)
}

func TestShortenURL_Success(t *testing.T) {
	mockRepo := new(MockURLRepository)
	uc := NewURLUseCase(mockRepo)
	ctx := context.Background()
	longURL := "https://www.example.com/very/long/path"

	// Mock GetByLongURL to return not found (meaning it's a new URL)
	mockRepo.On("GetByLongURL", ctx, longURL).Return((*domain.URL)(nil), domain.ErrNotFound)

	// Mock Create to succeed
	mockRepo.On("Create", ctx, mock.AnythingOfType("*domain.URL")).Return(nil)

	url, err := uc.ShortenURL(ctx, longURL)

	assert.NoError(t, err)
	assert.NotNil(t, url)
	assert.Equal(t, longURL, url.LongURL)
	assert.Len(t, url.ShortCode, 7) // Base62 short code is length 7

	mockRepo.AssertExpectations(t)
}

func TestShortenURL_AlreadyExists(t *testing.T) {
	mockRepo := new(MockURLRepository)
	uc := NewURLUseCase(mockRepo)
	ctx := context.Background()
	longURL := "https://www.example.com/existing"

	existingURL := &domain.URL{
		ShortCode: "existIn",
		LongURL:   longURL,
		CreatedAt: time.Now(),
	}

	mockRepo.On("GetByLongURL", ctx, longURL).Return(existingURL, nil)

	url, err := uc.ShortenURL(ctx, longURL)

	assert.NoError(t, err)
	assert.NotNil(t, url)
	assert.Equal(t, existingURL.ShortCode, url.ShortCode)

	mockRepo.AssertExpectations(t)
}

func TestShortenURL_InvalidURL(t *testing.T) {
	mockRepo := new(MockURLRepository)
	uc := NewURLUseCase(mockRepo)
	ctx := context.Background()
	invalidURL := "not-a-url"

	url, err := uc.ShortenURL(ctx, invalidURL)

	assert.Error(t, err)
	assert.Nil(t, url)
	assert.ErrorIs(t, err, domain.ErrInvalidURL)
}

func TestResolveURL_Success(t *testing.T) {
	mockRepo := new(MockURLRepository)
	uc := NewURLUseCase(mockRepo)
	ctx := context.Background()
	shortCode := "abc1234"

	expectedURL := &domain.URL{
		ShortCode: shortCode,
		LongURL:   "https://www.example.com/target",
		CreatedAt: time.Now(),
	}

	mockRepo.On("GetByShortCode", ctx, shortCode).Return(expectedURL, nil)

	longURL, err := uc.ResolveURL(ctx, shortCode)

	assert.NoError(t, err)
	assert.Equal(t, "https://www.example.com/target", longURL)

	mockRepo.AssertExpectations(t)
}

func TestShortenURL_RetriesOnCodeConflict(t *testing.T) {
	mockRepo := new(MockURLRepository)
	uc := NewURLUseCase(mockRepo)
	ctx := context.Background()
	longURL := "https://www.example.com/collide"

	mockRepo.On("GetByLongURL", ctx, longURL).Return((*domain.URL)(nil), domain.ErrNotFound)
	mockRepo.On("Create", ctx, mock.AnythingOfType("*domain.URL")).Return(domain.ErrCodeConflict).Twice()
	mockRepo.On("Create", ctx, mock.AnythingOfType("*domain.URL")).Return(nil).Once()

	url, err := uc.ShortenURL(ctx, longURL)

	assert.NoError(t, err)
	assert.NotNil(t, url)
	mockRepo.AssertNumberOfCalls(t, "Create", 3)
}

func TestShortenURL_GivesUpAfterMaxAttempts(t *testing.T) {
	mockRepo := new(MockURLRepository)
	uc := NewURLUseCase(mockRepo)
	ctx := context.Background()
	longURL := "https://www.example.com/always-collides"

	mockRepo.On("GetByLongURL", ctx, longURL).Return((*domain.URL)(nil), domain.ErrNotFound)
	mockRepo.On("Create", ctx, mock.AnythingOfType("*domain.URL")).Return(domain.ErrCodeConflict)

	url, err := uc.ShortenURL(ctx, longURL)

	assert.ErrorIs(t, err, ErrCodeExhausted)
	assert.Nil(t, url)
	mockRepo.AssertNumberOfCalls(t, "Create", maxCodeAttempts)
}

func TestShortenURL_LookupErrorIsReturned(t *testing.T) {
	mockRepo := new(MockURLRepository)
	uc := NewURLUseCase(mockRepo)
	ctx := context.Background()
	longURL := "https://www.example.com/db-down"
	boom := errors.New("connection refused")

	mockRepo.On("GetByLongURL", ctx, longURL).Return((*domain.URL)(nil), boom)

	url, err := uc.ShortenURL(ctx, longURL)

	assert.ErrorIs(t, err, boom)
	assert.Nil(t, url)
	mockRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
}

func TestResolveURL_NotFound(t *testing.T) {
	mockRepo := new(MockURLRepository)
	uc := NewURLUseCase(mockRepo)
	ctx := context.Background()

	mockRepo.On("GetByShortCode", ctx, "missing").Return((*domain.URL)(nil), domain.ErrNotFound)

	_, err := uc.ResolveURL(ctx, "missing")

	assert.ErrorIs(t, err, domain.ErrNotFound)
}
