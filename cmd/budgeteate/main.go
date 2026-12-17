package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Johnny-Fingers/budgeteate/internal/config"
	"github.com/Johnny-Fingers/budgeteate/internal/db"
	"github.com/Johnny-Fingers/budgeteate/internal/httpapi"
	"github.com/Johnny-Fingers/budgeteate/internal/repository"
	"github.com/Johnny-Fingers/budgeteate/internal/service"
)

func main() {
	envFile := flag.String("env", ".env", "path to optional .env file")
	flag.Parse()

	cfg, err := config.Load(*envFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "budgeteate: invalid configuration: %v\n", err)
		os.Exit(1)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.Server.LogLevel,
	}))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger.Info("starting budgeteate", "config", cfg)

	conn, err := db.Open(ctx, cfg.Server.DBPath)
	if err != nil {
		logger.Error("failed to open sqlite database", "error", err)
		os.Exit(1)
	}
	defer func() {
		if closeErr := conn.Close(); closeErr != nil {
			logger.Error("failed to close sqlite database", "error", closeErr)
		}
	}()

	if err := db.Migrate(ctx, conn); err != nil {
		logger.Error("failed to apply database migrations", "error", err)
		os.Exit(1)
	}
	logger.Info("database ready", "path", cfg.Server.DBPath)

	// Repositories
	catalogRepo := repository.NewCatalogRepository(conn)
	incomeRepo := repository.NewIncomeRepository(conn)
	budgetRepo := repository.NewBudgetRepository(conn)
	expenseRepo := repository.NewExpenseRepository(conn)
	metricsRepo := repository.NewMetricsRepository(conn)

	// Services
	catalogSvc := service.NewCatalogService(catalogRepo)
	incomeSvc := service.NewIncomeService(incomeRepo, cfg.Finance.BaseCurrency, cfg.Finance.Location)
	budgetSvc := service.NewBudgetService(budgetRepo)
	expenseSvc := service.NewExpenseService(expenseRepo, budgetRepo, cfg.Finance.BaseCurrency, cfg.Finance.Location)
	metricsSvc := service.NewMetricsService(metricsRepo, cfg.Finance.BaseCurrency)
	backupSvc := service.NewBackupService(conn, cfg.Finance.Location)

	// HTTP API server
	apiServer := httpapi.NewServer(httpapi.ServerDeps{
		Config:   cfg,
		DB:       conn,
		Catalog:  catalogSvc,
		Income:   incomeSvc,
		Budget:   budgetSvc,
		Expenses: expenseSvc,
		Metrics:  metricsSvc,
		Backup:   backupSvc,
		Logger:   logger,
	})

	httpSrv := &http.Server{
		Addr:              cfg.Server.Address(),
		Handler:           apiServer.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("http server listening", "addr", httpSrv.Addr)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case <-ctx.Done():
		logger.Info("shutdown signal received; stopping http server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpSrv.Shutdown(shutdownCtx); err != nil {
			logger.Error("http server graceful shutdown failed", "error", err)
		}
	case srvErr := <-errCh:
		if srvErr != nil {
			logger.Error("http server error", "error", srvErr)
			os.Exit(1)
		}
	}

	logger.Info("budgeteate stopped cleanly")
}
