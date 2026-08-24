package main

import (
	"context"
	"errors"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/config"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/db"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/httpapi"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/idempotency"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/identity"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/metrics"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/repository"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/service"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/worker"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg := config.Load()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	database, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("database", "error", err)
		os.Exit(1)
	}
	defer database.Close()
	users := repository.UserRepo{DB: database.SQL}
	if err := users.EnsureDefaults(ctx, identity.HashPassword("summer-pass")); err != nil {
		logger.Error("seed users", "error", err)
		os.Exit(1)
	}
	sessions := repository.SessionRepo{DB: database.SQL}
	films := repository.FilmRepo{DB: database.SQL}
	plans := repository.PlanRepo{DB: database.SQL}
	registry := metrics.New()
	auth := service.AuthService{Users: users, Sessions: sessions, SessionTTL: cfg.SessionTTL}
	filmService := service.FilmService{Films: films}
	planService := service.PlanService{Plans: plans, Films: films, Idempotency: idempotency.Store{DB: database.SQL}}
	jobs := repository.JobRepo{DB: database.SQL}
	w := &worker.Worker{Jobs: jobs, Sessions: sessions, Interval: cfg.WorkerInterval, Lease: 10 * time.Second, Logger: logger, Metrics: registry}
	go w.Run(ctx)
	api := &httpapi.Server{Auth: auth, Films: filmService, Plans: planService, Metrics: registry, Logger: logger, Ready: database.Ping}
	server := &http.Server{Addr: cfg.Address, Handler: api.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		logger.Info("server started", "addr", cfg.Address)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server", "error", err)
			cancel()
		}
	}()
	<-ctx.Done()
	shutdownCtx, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	_ = server.Shutdown(shutdownCtx)
	logger.Info("server stopped")
}
