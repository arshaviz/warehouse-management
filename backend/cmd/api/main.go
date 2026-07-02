package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"warehouse/docs"
	"warehouse/internal/cache"
	"warehouse/internal/config"
	"warehouse/internal/db"
	"warehouse/internal/handler"
	"warehouse/internal/repository"
	"warehouse/internal/service"
	"warehouse/migrations"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	cfg := config.Load()
	ctx := context.Background()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("database connect failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool, migrations.FS); err != nil {
		slog.Error("migration failed", "err", err)
		os.Exit(1)
	}
	if err := db.SeedUsers(ctx, pool); err != nil {
		slog.Error("seed users failed", "err", err)
		os.Exit(1)
	}

	c := cache.New(cfg.RedisURL)

	// wire repositories -> services -> handlers
	itemRepo := repository.NewItemRepo(pool)
	locRepo := repository.NewLocationRepo(pool)
	stockRepo := repository.NewStockRepo(pool)
	userRepo := repository.NewUserRepo(pool)
	reqRepo := repository.NewRequestRepo(pool)
	whRepo := repository.NewWarehouseRepo(pool)

	authSvc := service.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpiry)
	itemSvc := service.NewItemService(itemRepo, c)
	stockSvc := service.NewStockService(stockRepo, c)
	reqSvc := service.NewRequestService(reqRepo, stockSvc, itemSvc)

	router := handler.NewRouter(handler.Deps{
		Auth:     authSvc,
		Item:     handler.NewItemHandler(itemSvc),
		Stock:    handler.NewStockHandler(stockSvc),
		Location:  handler.NewLocationHandler(service.NewLocationService(locRepo, c)),
		Warehouse: handler.NewWarehouseHandler(service.NewWarehouseService(whRepo)),
		Request:   handler.NewRequestHandler(reqSvc),
		AuthH:    handler.NewAuthHandler(authSvc),
		Pool:     pool,
		Cache:    c,
		OpenAPI:  docs.OpenAPI,
	})

	srv := &http.Server{Addr: ":" + cfg.Port, Handler: router}

	// graceful shutdown
	go func() {
		slog.Info("server listening", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown error", "err", err)
	}
}
