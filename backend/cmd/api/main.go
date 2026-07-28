package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"stock-view/backend/internal/cache"
	"stock-view/backend/internal/config"
	"stock-view/backend/internal/database"
	"stock-view/backend/internal/server"
)

func main() {
	ctx := context.Background()
	cfg, err := config.Load(ctx)
	if err != nil {
		slog.Error("configuration initialization failed", "error", err)
		os.Exit(1)
	}

	if err := database.Init(ctx, cfg.Database, cfg.AutoMigrate); err != nil {
		slog.Error("database initialization failed", "error", err)
		os.Exit(1)
	}
	defer database.Close()

	if err := cache.Init(ctx, cfg.Redis); err != nil {
		slog.Error("redis initialization failed", "error", err)
		os.Exit(1)
	}
	defer cache.Close()

	if err := cache.LoadStockNames(ctx, database.Ent); err != nil {
		slog.Error("stock name pool initialization failed", "error", err)
		os.Exit(1)
	}

	router := server.NewRouter(cfg)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		slog.Info("api server listening", "addr", srv.Addr, "env", cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("api server failed", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("api server shutdown failed", "error", err)
		os.Exit(1)
	}
}
