package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/portfolio/url-shortener/domain"
)

type URLHandler struct {
	URLUseCase domain.URLUseCase
}

// NewURLHandler creates new HTTP handlers and registers them with the Gin router.
func NewURLHandler(router *gin.Engine, useCase domain.URLUseCase) {
	handler := &URLHandler{
		URLUseCase: useCase,
	}

	router.POST("/api/v1/shorten", handler.ShortenURL)
	router.GET("/:shortCode", handler.ResolveURL)
}

// ShortenRequest represents the JSON request body.
type ShortenRequest struct {
	URL string `json:"url" binding:"required,url"`
}

func (h *URLHandler) ShortenURL(c *gin.Context) {
	var req ShortenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid URL provided"})
		return
	}

	urlObj, err := h.URLUseCase.ShortenURL(c.Request.Context(), req.URL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Assuming the app runs on localhost:8080 for development, but would be an env var in production.
	// For portfolio simplicity, we just return the code and let the client construct the full URL, 
	// or we can construct it here.
	host := c.Request.Host
	scheme := "http"
	if c.Request.TLS != nil || c.Request.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	shortenedURL := scheme + "://" + host + "/" + urlObj.ShortCode

	c.JSON(http.StatusCreated, gin.H{
		"short_url":  shortenedURL,
		"short_code": urlObj.ShortCode,
		"long_url":   urlObj.LongURL,
	})
}

func (h *URLHandler) ResolveURL(c *gin.Context) {
	shortCode := c.Param("shortCode")

	longURL, err := h.URLUseCase.ResolveURL(c.Request.Context(), shortCode)
	if err != nil {
		if err.Error() == "url not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "URL not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	// Perform the redirect!
	// 301 Moved Permanently implies browsers will cache it (highly scalable but you lose analytics).
	// 302 Found is better for tracking analytics as requests always hit the server.
	c.Redirect(http.StatusFound, longURL)
}
