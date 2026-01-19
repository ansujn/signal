package postgres

import (
	"context"
	"fmt"

	"antistra/internal/models"
	"antistra/internal/strategy/dag"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PGStrategyStore struct {
	db *pgxpool.Pool
}

func NewPGStrategyStore(db *pgxpool.Pool) *PGStrategyStore {
	return &PGStrategyStore{db: db}
}

func (s *PGStrategyStore) Create(ctx context.Context, strat *models.Strategy) error {
	query := `
		INSERT INTO strategies (id, name, version, dag, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := s.db.Exec(ctx, query,
		strat.ID,
		strat.Name,
		strat.Version,
		strat.DAG,
		strat.Status,
		strat.CreatedAt,
		strat.UpdatedAt,
	)
	return err
}

func (s *PGStrategyStore) Get(ctx context.Context, id string) (*models.Strategy, error) {
	query := `
		SELECT id, name, version, dag, status, created_at, updated_at
		FROM strategies
		WHERE id = $1
	`
	var strat models.Strategy
	var dagRaw []byte // pgx scans JSONB into []byte or string

	err := s.db.QueryRow(ctx, query, id).Scan(
		&strat.ID,
		&strat.Name,
		&strat.Version,
		&dagRaw,
		&strat.Status,
		&strat.CreatedAt,
		&strat.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	// Parse DAG from raw JSON bytes
	graph, err := dag.Parse(dagRaw)
	if err != nil {
		return nil, fmt.Errorf("failed to parse DAG for strategy %s: %w", strat.ID, err)
	}
	strat.DAG = graph
	return &strat, nil
}

func (s *PGStrategyStore) List(ctx context.Context) ([]*models.Strategy, error) {
	query := `SELECT id, version, name, status, dag, created_at, updated_at FROM strategies ORDER BY created_at DESC`
	rows, err := s.db.Query(ctx, query) // Corrected s.pool to s.db
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var strategies []*models.Strategy
	for rows.Next() {
		var st models.Strategy
		var dagJSON []byte
		if err := rows.Scan(&st.ID, &st.Version, &st.Name, &st.Status, &dagJSON, &st.CreatedAt, &st.UpdatedAt); err != nil {
			return nil, err
		}
		// Parse DAG
		graph, err := dag.Parse(dagJSON)
		if err != nil {
			// Skip or warn? For now returning error might block entire list.
			// Let's log and continue? Or return error.
			return nil, fmt.Errorf("failed to parse DAG for strategy %s: %w", st.ID, err)
		}
		st.DAG = graph
		strategies = append(strategies, &st)
	}
	return strategies, nil
}

func (s *PGStrategyStore) UpdateStatus(ctx context.Context, id string, status models.StrategyStatus) error {
	query := `
		UPDATE strategies 
		SET status = $2, updated_at = NOW()
		WHERE id = $1
	`
	tag, err := s.db.Exec(ctx, query, id, status)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("strategy not found")
	}
	return nil
}
