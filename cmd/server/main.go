package main

import (
	"log/slog"
	"net/http"
	"os"

	"awesomeProject/internal/cache"
	"awesomeProject/internal/handler"
	"awesomeProject/internal/middleware"
	"awesomeProject/internal/service"
	"awesomeProject/internal/store"
)

func main() {
	// 中间件用 slog 输出结构化日志,这里统一成 JSON
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	c := cache.New()
	st := store.NewMemoryStore()
	svc := service.New(st, c)
	h := handler.New(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("/shorten", h.Shorten)
	mux.HandleFunc("/shorten/", h.Redirect)

	// 中间件从外到内:RequestID -> AccessLog -> Recovery -> 业务
	root := middleware.Chain(mux,
		middleware.RequestID,
		middleware.AccessLog,
		middleware.Recovery,
	)

	slog.Info("server started", "addr", ":8080")
	if err := http.ListenAndServe(":8080", root); err != nil {
		slog.Error("server exited", "err", err)
		os.Exit(1)
	}
}
