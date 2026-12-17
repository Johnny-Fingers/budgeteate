package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Johnny-Fingers/budgeteate/internal/config"
	"github.com/Johnny-Fingers/budgeteate/internal/db"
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
	logger.Info("budgeteate foundation initialized; waiting for shutdown signal")

	<-ctx.Done()
	logger.Info("shutdown signal received; exiting cleanly")
}
