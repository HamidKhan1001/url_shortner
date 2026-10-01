package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/HamidKhan1001/url_shortner/domain"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type stubUseCase struct {
	shorten func(ctx context.Context, longURL string) (*domain.URL, error)
	resolve func(ctx context.Context, code string) (string, error)
}

func (s stubUseCase) ShortenURL(ctx context.Context, longURL string) (*domain.URL, error) {
	return s.shorten(ctx, longURL)
}

func (s stubUseCase) ResolveURL(ctx context.Context, code string) (string, error) {
	return s.resolve(ctx, code)
}

func newRouter(uc domain.URLUseCase) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	NewURLHandler(r, uc)
	return r
}

func do(r http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestShorten_Created(t *testing.T) {
	r := newRouter(stubUseCase{shorten: func(_ context.Context, u string) (*domain.URL, error) {
		return &domain.URL{ShortCode: "abc1234", LongURL: u}, nil
	}})

	w := do(r, http.MethodPost, "/api/v1/shorten", `{"url":"https://example.com/a"}`)

	assert.Equal(t, http.StatusCreated, w.Code)
	assert.Contains(t, w.Body.String(), `"short_code":"abc1234"`)
	assert.Contains(t, w.Body.String(), `"short_url":"http://`)
}

func TestShorten_RejectsInvalidBody(t *testing.T) {
	r := newRouter(stubUseCase{})

	for _, body := range []string{`{}`, `{"url":"not a url"}`, `not json`} {
		w := do(r, http.MethodPost, "/api/v1/shorten", body)
		assert.Equal(t, http.StatusBadRequest, w.Code, body)
	}
}

func TestShorten_InvalidURLFromUseCaseIs400(t *testing.T) {
	r := newRouter(stubUseCase{shorten: func(context.Context, string) (*domain.URL, error) {
		return nil, domain.ErrInvalidURL
	}})

	w := do(r, http.MethodPost, "/api/v1/shorten", `{"url":"https://example.com"}`)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestShorten_InternalErrorsAreNotLeaked(t *testing.T) {
	r := newRouter(stubUseCase{shorten: func(context.Context, string) (*domain.URL, error) {
		return nil, errors.New("pq: password authentication failed for user postgres")
	}})

	w := do(r, http.MethodPost, "/api/v1/shorten", `{"url":"https://example.com"}`)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.NotContains(t, w.Body.String(), "password")
}

func TestResolve_Redirects(t *testing.T) {
	r := newRouter(stubUseCase{resolve: func(context.Context, string) (string, error) {
		return "https://example.com/target", nil
	}})

	w := do(r, http.MethodGet, "/abc1234", "")

	assert.Equal(t, http.StatusFound, w.Code)
	assert.Equal(t, "https://example.com/target", w.Header().Get("Location"))
}

func TestResolve_NotFound(t *testing.T) {
	r := newRouter(stubUseCase{resolve: func(context.Context, string) (string, error) {
		return "", domain.ErrNotFound
	}})

	w := do(r, http.MethodGet, "/nope", "")

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestResolve_UnexpectedErrorIs500(t *testing.T) {
	r := newRouter(stubUseCase{resolve: func(context.Context, string) (string, error) {
		return "", errors.New("boom")
	}})

	w := do(r, http.MethodGet, "/abc", "")

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.NotContains(t, w.Body.String(), "boom")
}
