package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"awesomeProject/internal/service"
)

type Handler struct {
	svc *service.Shortener
}

func New(svc *service.Shortener) *Handler {
	return &Handler{svc: svc}
}

type ShortenRequest struct {
	URL string `json:"url"`
}

type ShortenResponse struct {
	URL  string `json:"url"`
	Code string `json:"code"`
}

// Shorten 处理 POST /shorten
func (h *Handler) Shorten(c *gin.Context) {
	var req ShortenRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.URL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	code, err := h.svc.Shorten(req.URL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, ShortenResponse{Code: code, URL: req.URL})
}

// Redirect 处理 GET /shorten/:code
func (h *Handler) Redirect(c *gin.Context) {
	code := c.Param("code")
	url, err := h.svc.Resolve(code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.Redirect(http.StatusTemporaryRedirect, strings.Join(url, ""))
}
