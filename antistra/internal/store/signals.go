package store

import (
	"context"

	"antistra/internal/models"
)

type SignalStore interface {
	Create(ctx context.Context, signal models.Signal) error
	CreateBatch(ctx context.Context, signals []models.Signal) error
	List(ctx context.Context, strategyID string, limit int) ([]models.Signal, error)
	// Filtered search
	Search(ctx context.Context, strategyID string, signalType models.SignalType, limit int) ([]models.Signal, error)
}
