// Package middleware 提供 Gin 中间件:
// 请求 ID、访问日志、panic 恢复。
//
// 中间件签名是 gin.HandlerFunc,用 r.Use(...) 注册。
package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"
)

// requestIDKey 是 request_id 在 gin.Context 里的键名。
const requestIDKey = "request_id"

// RequestID 为每个请求生成唯一 ID,写进响应头和 gin.Context。
//
// 如果上游网关已带了 X-Request-ID,就透传,方便跨服务串联。
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader("X-Request-ID")
		if id == "" {
			id = newRequestID()
		}
		c.Header("X-Request-ID", id)
		c.Set(requestIDKey, id)
		c.Next()
	}
}

// RequestIDFrom 从 gin.Context 取出请求 ID,取不到返回空串。
func RequestIDFrom(c *gin.Context) string {
	v, ok := c.Get(requestIDKey)
	if !ok {
		return ""
	}
	s, _ := v.(string)
	return s
}

func newRequestID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		// crypto/rand 失败极其罕见,这里不阻断请求
		return "unknown"
	}
	return hex.EncodeToString(b[:])
}

// Recovery 捕获 panic,记录堆栈并返回 500,避免整个进程被打挂。
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("panic recovered",
					"request_id", RequestIDFrom(c),
					"method", c.Request.Method,
					"path", c.Request.URL.Path,
					"panic", rec,
					"stack", string(debug.Stack()),
				)
				// AbortWithStatusJSON 会终止后续处理并返回 JSON
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "内部错误"})
			}
		}()
		c.Next()
	}
}

// AccessLog 输出结构化访问日志。
//
// 用 slog 而不是 fmt.Printf,是为了让日志是 JSON 的,
// 能被 Loki / ELK 直接索引。
//
// gin 的 ResponseWriter 自带 Status() 和 Size(),
// 不需要像标准库那样自己包一层 recorder。
func AccessLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		size := c.Writer.Size()
		if size < 0 {
			size = 0
		}
		slog.Info("http_request",
			"request_id", RequestIDFrom(c),
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"bytes", size,
			"cost_ms", time.Since(start).Milliseconds(),
			"remote", c.Request.RemoteAddr,
		)
	}
}
