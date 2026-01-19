package postgres

import (
	"context"
	"fmt"

	"antistra/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PGSignalStore struct {
	db *pgxpool.Pool
}

func NewPGSignalStore(db *pgxpool.Pool) *PGSignalStore {
	return &PGSignalStore{db: db}
}

func (s *PGSignalStore) Create(ctx context.Context, sig models.Signal) error {
	query := `
		INSERT INTO signals (id, strategy_id, symbol, time, side, type, price, metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := s.db.Exec(ctx, query,
		sig.ID,
		sig.StrategyID,
		sig.Symbol,
		sig.Timestamp,
		sig.Action,
		sig.Type,
		sig.Price,
		sig.Metadata,
	)
	return err
}

func (s *PGSignalStore) CreateBatch(ctx context.Context, signals []models.Signal) error {
	if len(signals) == 0 {
		return nil
	}

	batch := &pgx.Batch{}
	query := `
		INSERT INTO signals (id, strategy_id, symbol, time, side, type, price, metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	for _, sig := range signals {
		batch.Queue(query,
			sig.ID,
			sig.StrategyID,
			sig.Symbol,
			sig.Timestamp,
			sig.Action,
			sig.Type,
			sig.Price,
			sig.Metadata,
		)
	}

	br := s.db.SendBatch(ctx, batch)
	defer br.Close()

	if _, err := br.Exec(); err != nil {
		return fmt.Errorf("failed to execute batch: %w", err)
	}
	return nil
}

func (s *PGSignalStore) List(ctx context.Context, strategyID string, limit int) ([]models.Signal, error) {
	// Default to listing all types if not specified, but typically we want everything
	query := `
		SELECT id, strategy_id, symbol, time, side, type, price, metadata
		FROM signals
		WHERE strategy_id = $1
		ORDER BY time DESC
		LIMIT $2
	`
	rows, err := s.db.Query(ctx, query, strategyID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var signals []models.Signal
	for rows.Next() {
		var sig models.Signal
		if err := rows.Scan(
			&sig.ID,
			&sig.StrategyID,
			&sig.Symbol,
			&sig.Timestamp,
			&sig.Action,
			&sig.Type,
			&sig.Price,
			&sig.Metadata,
		); err != nil {
			return nil, err
		}
		signals = append(signals, sig)
	}
	return signals, nil
}

func (s *PGSignalStore) Search(ctx context.Context, strategyID string, signalType models.SignalType, limit int) ([]models.Signal, error) {
	query := `
		SELECT id, strategy_id, symbol, time, side, type, price, metadata
		FROM signals
		WHERE strategy_id = $1 AND type = $2
		ORDER BY time DESC
		LIMIT $3
	`
	rows, err := s.db.Query(ctx, query, strategyID, signalType, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var signals []models.Signal
	for rows.Next() {
		var sig models.Signal
		if err := rows.Scan(
			&sig.ID,
			&sig.StrategyID,
			&sig.Symbol,
			&sig.Timestamp,
			&sig.Action,
			&sig.Type,
			&sig.Price,
			&sig.Metadata,
		); err != nil {
			return nil, err
		}
		signals = append(signals, sig)
	}
	return signals, nil
}
