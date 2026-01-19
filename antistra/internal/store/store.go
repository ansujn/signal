package store

import (
	"antistra/internal/models"
	"context"
	"time"
)

type StrategyStore interface {
	Create(ctx context.Context, strategy *models.Strategy) error
	Get(ctx context.Context, id string) (*models.Strategy, error)
	List(ctx context.Context) ([]*models.Strategy, error)
	UpdateStatus(ctx context.Context, id string, status models.StrategyStatus) error
}

type MarketStore interface {
	GetRecentBars(ctx context.Context, symbol string, limit int) ([]models.Bar, error)
	GetBarsSince(ctx context.Context, symbol string, since time.Time) ([]models.Bar, error)
	ListSymbols(ctx context.Context) ([]string, error)
}
