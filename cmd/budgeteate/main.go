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
	"sync"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/Johnny-Fingers/budgeteate/internal/ai"
	"github.com/Johnny-Fingers/budgeteate/internal/ai/agent"
	_ "github.com/Johnny-Fingers/budgeteate/internal/ai/providers/gemini"
	"github.com/Johnny-Fingers/budgeteate/internal/config"
	"github.com/Johnny-Fingers/budgeteate/internal/db"
	"github.com/Johnny-Fingers/budgeteate/internal/httpapi"
	"github.com/Johnny-Fingers/budgeteate/internal/netfix"
	"github.com/Johnny-Fingers/budgeteate/internal/repository"
	"github.com/Johnny-Fingers/budgeteate/internal/service"
	"github.com/Johnny-Fingers/budgeteate/internal/telegram"
	"github.com/Johnny-Fingers/budgeteate/internal/webui"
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

	// Enable pure-Go DNS fallback on non-rooted Android/Termux (no /etc/resolv.conf).
	netfix.ConfigureAndroidDNS(logger)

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
	pendingRepo := repository.NewPendingActionRepository(conn)
	botStateRepo := repository.NewBotStateRepository(conn)

	// Services
	catalogSvc := service.NewCatalogService(catalogRepo)
	incomeSvc := service.NewIncomeService(incomeRepo, cfg.Finance.BaseCurrency, cfg.Finance.Location)
	budgetSvc := service.NewBudgetService(budgetRepo)
	expenseSvc := service.NewExpenseService(expenseRepo, budgetRepo, cfg.Finance.BaseCurrency, cfg.Finance.Location)
	metricsSvc := service.NewMetricsService(metricsRepo, cfg.Finance.BaseCurrency)
	backupSvc := service.NewBackupService(conn, cfg.Finance.Location)

	// HTTP API server + embedded React SPA
	apiServer := httpapi.NewServer(httpapi.ServerDeps{
		Config:        cfg,
		DB:            conn,
		Catalog:       catalogSvc,
		Income:        incomeSvc,
		Budget:        budgetSvc,
		Expenses:      expenseSvc,
		Metrics:       metricsSvc,
		Backup:        backupSvc,
		StaticHandler: webui.Handler(),
		Logger:        logger,
	})

	httpSrv := &http.Server{
		Addr:              cfg.Server.Address(),
		Handler:           apiServer.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	var tgBot *telegram.Bot
	if cfg.Telegram.Enabled {
		aiProvider, err := ai.NewProvider(cfg.AI)
		if err != nil {
			logger.Error("failed to initialize AI provider", "provider", cfg.AI.Provider, "error", err)
			os.Exit(1)
		}
		logger.Info("AI provider ready",
			"provider", aiProvider.Name(),
			"supports_tools", aiProvider.Capabilities().SupportsTools,
			"supports_audio", aiProvider.Capabilities().SupportsAudio,
		)

		ag := agent.New(agent.Deps{
			Provider:     aiProvider,
			Catalog:      catalogSvc,
			Income:       incomeSvc,
			Budget:       budgetSvc,
			Expenses:     expenseSvc,
			Metrics:      metricsSvc,
			PendingRepo:  pendingRepo,
			BaseCurrency: cfg.Finance.BaseCurrency,
			Location:     cfg.Finance.Location,
		})

		tgBot = telegram.NewBot(telegram.BotDeps{
			Client:        telegram.NewClient(cfg.Telegram.BotToken),
			AllowedUserID: cfg.Telegram.AllowedUserID,
			Agent:         ag,
			Metrics:       metricsSvc,
			Backup:        backupSvc,
			StateRepo:     botStateRepo,
			BaseCurrency:  cfg.Finance.BaseCurrency,
			Location:      cfg.Finance.Location,
			Logger:        logger,
		})
	} else {
		logger.Info("telegram bot disabled (set TELEGRAM_ENABLED=true to enable)")
	}

	var wg sync.WaitGroup
	errCh := make(chan error, 2)

	wg.Add(1)
	go func() {
		defer wg.Done()
		logger.Info("http server listening", "addr", httpSrv.Addr)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("http server: %w", err)
		}
	}()

	if tgBot != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := tgBot.Run(ctx); err != nil {
				errCh <- fmt.Errorf("telegram bot: %w", err)
			}
		}()
	}

	select {
	case <-ctx.Done():
		logger.Info("shutdown signal received; stopping services")
	case srvErr := <-errCh:
		logger.Error("service terminated with error", "error", srvErr)
		stop()
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		logger.Error("http server graceful shutdown failed", "error", err)
	}

	wg.Wait()
	logger.Info("budgeteate stopped cleanly")
}
