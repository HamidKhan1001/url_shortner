package http

import (
	"errors"
	"log"
	"net/http"

	"github.com/HamidKhan1001/url_shortner/domain"
	"github.com/gin-gonic/gin"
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
		if errors.Is(err, domain.ErrInvalidURL) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid URL provided"})
			return
		}
		log.Printf("shorten failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	// The public base URL is derived from the request. Behind a proxy, this relies
	// on X-Forwarded-Proto being set by a trusted proxy.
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
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "URL not found"})
			return
		}
		log.Printf("resolve failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	// 302 rather than 301: browsers do not cache it, so every visit reaches the
	// server and the target can be changed later.
	c.Redirect(http.StatusFound, longURL)
}
