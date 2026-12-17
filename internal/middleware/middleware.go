// Package middleware 提供 HTTP 中间件:
// 请求 ID、访问日志、panic 恢复。
//
// 中间件签名统一为 func(http.Handler) http.Handler,
// 这是标准库的约定,不依赖任何框架。
package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"
)

// Middleware 是中间件的统一类型。
type Middleware func(http.Handler) http.Handler

// Chain 把多个中间件套在 h 上。
//
// 注意顺序:mws[0] 是最外层,最先收到请求、最后返回响应。
// 典型顺序:RequestID -> AccessLog -> Recovery -> 业务。
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

type ctxKey string

const requestIDKey ctxKey = "request_id"

// RequestID 为每个请求生成唯一 ID,写进响应头和 context。
//
// 如果上游网关已带了 X-Request-ID,就透传,方便跨服务串联。
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = newRequestID()
		}
		w.Header().Set("X-Request-ID", id)
		ctx := context.WithValue(r.Context(), requestIDKey, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequestIDFrom 从 context 取出请求 ID,取不到返回空串。
func RequestIDFrom(ctx context.Context) string {
	v, _ := ctx.Value(requestIDKey).(string)
	return v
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
func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("panic recovered",
					"request_id", RequestIDFrom(r.Context()),
					"method", r.Method,
					"path", r.URL.Path,
					"panic", rec,
					"stack", string(debug.Stack()),
				)
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":"内部错误"}`))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// statusRecorder 包一层 ResponseWriter,用来记录状态码和字节数。
// ResponseWriter 本身不暴露"实际写了多少",所以要自己记。
type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (s *statusRecorder) WriteHeader(code int) {
	// 只记录第一次 WriteHeader,和标准库行为保持一致
	if s.status == 0 {
		s.status = code
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	n, err := s.ResponseWriter.Write(b)
	s.bytes += n
	return n, err
}

// AccessLog 输出结构化访问日志。
//
// 用 slog 而不是 fmt.Printf,是为了让日志是 JSON 的,
// 能被 Loki / ELK 直接索引。
func AccessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w}

		next.ServeHTTP(rec, r)

		if rec.status == 0 {
			// 业务没写状态码也没写 body,标准库会返回 200
			rec.status = http.StatusOK
		}
		slog.Info("http_request",
			"request_id", RequestIDFrom(r.Context()),
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"bytes", rec.bytes,
			"cost_ms", time.Since(start).Milliseconds(),
			"remote", r.RemoteAddr,
		)
	})
}
