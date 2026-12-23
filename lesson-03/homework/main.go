package main

import (
	"context"
	"flag"
	"homework/config"
	"homework/database"
	"homework/handlers"
	"homework/router"
	"homework/utils/jwt"
	"homework/utils/logger"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	cfgPath := flag.String("config", "config.yaml", "path to conifg file")
	flag.Parse()

	config, err := config.Load(*cfgPath)
	if err != nil {
		slog.Error("load config failed", "err", err)
		os.Exit(1)
	}

	// 设置日志
	logger.Init(config.Server.Mode)
	gin.SetMode(config.Server.Mode)

	//
	db, err := database.Open(config.Database, config.Server.Mode)

	if err != nil {
		slog.Error("database init failed", "err", err)
		os.Exit(1)
	}

	jm := jwt.NewManager(config.JWT.Secret, config.JWT.Expire)

	srv := &http.Server{
		Addr:              config.Server.Addr(),
		Handler:           router.New(handlers.New(db, jm), jm),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		slog.Info("server starting", "addr", srv.Addr, "mode", config.Server.Mode)
		if err := srv.ListenAndServe(); err != nil {
			slog.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("shutting down server")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("server shutdown error", "err", err)
	}

	if sqlDB, err := db.DB(); err != nil {
		_ = sqlDB.Close()
		slog.Error("db exception", "err", err)
	}
	slog.Info("server exited")

}
