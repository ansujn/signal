package main

import (
	"log"

	"context"

	"antistra/api"
	"antistra/api/handlers"
	"antistra/internal/alerts"
	"antistra/internal/store/postgres"
	"antistra/internal/strategy/runner"
	"antistra/pkg/logger"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

func main() {
	if err := logger.Init(); err != nil {
		log.Fatalf("Failed to init logger: %v", err)
	}
	defer logger.Sync()

	logger.Log.Info("Starting AntiStra Server...")

	// Database Connection
	// User params: localhost:5433, user=postgres, password=password, db=strategy_builder
	dbURL := "postgres://postgres:password@localhost:5433/strategy_builder"
	dbPool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		logger.Log.Fatal("Unable to connect to database", zap.Error(err))
	}
	defer dbPool.Close()

	if err := dbPool.Ping(context.Background()); err != nil {
		logger.Log.Fatal("Failed to ping database", zap.Error(err))
	}
	logger.Log.Info("Connected to PostgreSQL")

	// Stores
	stratStore := postgres.NewPGStrategyStore(dbPool)
	marketStore := postgres.NewMarketStore(dbPool)
	signalStore := postgres.NewPGSignalStore(dbPool)

	// Services
	alertManager := alerts.NewAlertManager(logger.Log, signalStore)

	// Strategy Runner
	runnerSvc := runner.NewRunner(stratStore, marketStore, alertManager)
	go runnerSvc.Start(context.Background())

	// Handlers
	stratHandler := handlers.NewStrategyHandler(stratStore)
	alertHandler := handlers.NewAlertHandler(alertManager)
	marketHandler := handlers.NewMarketHandler(marketStore)
	backtestHandler := handlers.NewBacktestHandler(stratStore, marketStore, signalStore)

	server := api.NewServer(8080, stratHandler, alertHandler, marketHandler, backtestHandler)
	if err := server.Start(); err != nil {
		logger.Log.Fatal("Server failed", zap.Error(err))
	}
}
