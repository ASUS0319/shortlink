package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"awesomeProject/internal/middleware"
	"awesomeProject/internal/service"
	"awesomeProject/internal/store"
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
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求体不合法"})
		return
	}

	code, err := h.svc.Shorten(req.URL)
	if err != nil {
		// 真实错误只写日志,响应中返回固定文案,避免泄露内部信息
		slog.Error("shorten failed",
			"request_id", middleware.RequestIDFrom(c),
			"err", err,
			"url", req.URL,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "内部错误"})
		return
	}

	c.JSON(http.StatusOK, ShortenResponse{Code: code, URL: req.URL})
}

// Redirect 处理 GET /shorten/:code
func (h *Handler) Redirect(c *gin.Context) {
	code := c.Param("code")
	url, err := h.svc.Resolve(code)
	if err != nil {
		// 短码不存在 -> 404;其他错误 -> 500
		if errors.Is(err, store.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "短链不存在"})
			return
		}
		slog.Error("resolve failed",
			"request_id", middleware.RequestIDFrom(c),
			"err", err,
			"code", code,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "内部错误"})
		return
	}
	c.Redirect(http.StatusTemporaryRedirect, strings.Join(url, ""))
}
