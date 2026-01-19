package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"antistra/internal/models"
)

type PGMarketStore struct {
	pool *pgxpool.Pool
}

func NewMarketStore(pool *pgxpool.Pool) *PGMarketStore {
	return &PGMarketStore{pool: pool}
}

func (s *PGMarketStore) GetRecentBars(ctx context.Context, symbol string, limit int) ([]models.Bar, error) {
	query := `
		SELECT symbol, open, high, low, close, volume, time
		FROM market_data
		WHERE symbol = $1
		ORDER BY time DESC
		LIMIT $2
	`
	rows, err := s.pool.Query(ctx, query, symbol, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bars []models.Bar
	for rows.Next() {
		var b models.Bar
		if err := rows.Scan(&b.Symbol, &b.Open, &b.High, &b.Low, &b.Close, &b.Volume, &b.Timestamp); err != nil {
			return nil, err
		}
		bars = append(bars, b)
	}

	// Reverse to get chronological order (ASC)
	for i, j := 0, len(bars)-1; i < j; i, j = i+1, j-1 {
		bars[i], bars[j] = bars[j], bars[i]
	}

	return bars, nil
}

func (s *PGMarketStore) GetBarsSince(ctx context.Context, symbol string, since time.Time) ([]models.Bar, error) {
	query := `
		SELECT symbol, open, high, low, close, volume, time
		FROM market_data
		WHERE symbol = $1 AND time > $2
		ORDER BY time ASC
	`
	rows, err := s.pool.Query(ctx, query, symbol, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bars []models.Bar
	for rows.Next() {
		var b models.Bar
		if err := rows.Scan(&b.Symbol, &b.Open, &b.High, &b.Low, &b.Close, &b.Volume, &b.Timestamp); err != nil {
			return nil, err
		}
		bars = append(bars, b)
	}
	return bars, nil
}
func (s *PGMarketStore) ListSymbols(ctx context.Context) ([]string, error) {
	query := `SELECT DISTINCT symbol FROM market_data ORDER BY symbol`
	rows, err := s.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var symbols []string
	for rows.Next() {
		var sym string
		if err := rows.Scan(&sym); err != nil {
			return nil, err
		}
		symbols = append(symbols, sym)
	}
	return symbols, nil
}
