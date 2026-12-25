package main

import (
	"database/sql"
	"log/slog"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"

	"awesomeProject/internal/cache"
	"awesomeProject/internal/handler"
	"awesomeProject/internal/middleware"
	"awesomeProject/internal/service"
	"awesomeProject/internal/store"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	// 中间件用 slog 输出结构化日志,这里统一成 JSON
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	gin.SetMode(gin.ReleaseMode) // 关掉 gin 的 debug 提示

	db, err := sql.Open("mysql", "lunar:123456@tcp(127.0.0.1:3306)/shortlink?parseTime=true")
	if err != nil {
		slog.Error("open mysql failed", "err", err)
		os.Exit(1)
	}
	if err := db.Ping(); err != nil { // sql.Open 不会真正连接,必须 Ping
		slog.Error("ping mysql failed", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	c := cache.New()
	st := store.NewMySQLStore(db)
	svc := service.New(st, c)

	// 启动时从数据库恢复发号器:取已有短码的最大编号,
	// 避免重启后从 1 重新开始、与已有短码冲突。
	maxID, err := st.MaxID()
	if err != nil {
		slog.Error("load max id failed", "err", err)
		os.Exit(1)
	}
	svc.SetSeq(maxID)
	slog.Info("sequence restored", "max_id", maxID)

	h := handler.New(svc)

	r := gin.New()
	// 中间件顺序:RequestID -> AccessLog -> Recovery -> 业务
	r.Use(
		middleware.RequestID(),
		middleware.AccessLog(),
		middleware.Recovery(),
	)

	// 路由不存在 / 方法不允许时,也返回中文 JSON
	r.HandleMethodNotAllowed = true
	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "接口不存在"})
	})
	r.NoMethod(func(c *gin.Context) {
		c.JSON(http.StatusMethodNotAllowed, gin.H{"error": "请求方法不允许"})
	})

	r.POST("/shorten", h.Shorten)
	r.GET("/shorten/:code", h.Redirect)

	slog.Info("server started", "addr", ":8080")
	if err := r.Run(":8080"); err != nil {
		slog.Error("server exited", "err", err)
		os.Exit(1)
	}
}
