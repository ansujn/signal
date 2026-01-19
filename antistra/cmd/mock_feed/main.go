package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	DBURL           = "postgres://postgres:password@localhost:5433/strategy_builder"
	Interval        = 1 * time.Minute // Production: 1 Minute. Demo: Can speed up.
	DemoSpeedFactor = 1               // Set to 1 for real-time 1m. Set to 60 for 1s = 1m.
)

var Symbols = []string{"BTCUSDT", "ETHUSDT", "SOLUSDT", "AAPL", "TSLA"}

// State to keep track of current price for random walk
var currentPrices = make(map[string]float64)

func init() {
	// Initialize starting prices
	currentPrices["BTCUSDT"] = 42000.0
	currentPrices["ETHUSDT"] = 2500.0
	currentPrices["SOLUSDT"] = 100.0
	currentPrices["AAPL"] = 180.0
	currentPrices["TSLA"] = 220.0
}

func main() {
	fmt.Println("Starting Mock Market Data Feed...")
	fmt.Printf("Target DB: %s\n", DBURL)
	fmt.Printf("Symbols: %v\n", Symbols)
	fmt.Printf("Interval: %v\n", Interval)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Connect to DB
	dbPool, err := pgxpool.New(ctx, DBURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	defer dbPool.Close()

	// Ticker
	ticker := time.NewTicker(Interval)
	defer ticker.Stop()

	// Backfill 500 bars
	backfillStart := time.Now().Truncate(time.Minute).Add(-500 * Interval)
	fmt.Println("Backfilling 500 bars...")
	for i := 0; i < 500; i++ {
		t := backfillStart.Add(time.Duration(i) * Interval)
		generateAndInsert(ctx, dbPool, t)
	}

	// Initial Real-time Run
	generateAndInsert(ctx, dbPool, time.Now().Truncate(time.Minute))

	// Graceful Shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Println("\nShutting down feed...")
		cancel()
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			generateAndInsert(ctx, dbPool, time.Now().Truncate(time.Minute))
		}
	}
}

func generateAndInsert(ctx context.Context, db *pgxpool.Pool, t time.Time) {
	// now := time.Now().Truncate(time.Minute) // Align to minute
	// fmt.Printf("[%s] Generating bars...\n", now.Format(time.RFC3339))
	// Use provided time 't'

	for _, sym := range Symbols {
		price := currentPrices[sym]

		// Random Walk
		// Max movement 0.5%
		change := (rand.Float64() - 0.5) * 0.01 * price
		closePrice := price + change

		// OHL generation
		openPrice := price
		highPrice := openPrice
		if closePrice > highPrice {
			highPrice = closePrice
		}
		// Add some noise to high
		highPrice += rand.Float64() * 0.001 * price

		lowPrice := openPrice
		if closePrice < lowPrice {
			lowPrice = closePrice
		}
		// Add some noise to low
		lowPrice -= rand.Float64() * 0.001 * price

		vol := rand.Float64() * 1000

		// Update state
		currentPrices[sym] = closePrice

		// Insert
		query := `
			INSERT INTO market_data (time, symbol, open, high, low, close, volume)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (time, symbol) DO NOTHING
		`
		_, err := db.Exec(ctx, query, t, sym, openPrice, highPrice, lowPrice, closePrice, vol)
		if err != nil {
			log.Printf("Error inserting %s: %v", sym, err)
		} else {
			// fmt.Printf("  Saved %s: %.2f\n", sym, closePrice)
		}
	}
}
