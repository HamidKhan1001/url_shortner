package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/portfolio/url-shortener/domain"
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
	mockRepo.On("GetByLongURL", ctx, longURL).Return((*domain.URL)(nil), errors.New("not found"))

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
	assert.Equal(t, "invalid url format", err.Error())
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
