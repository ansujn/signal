package alerts_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"antistra/internal/alerts"
	"antistra/internal/models"

	// Need models from store? No, just interface
	"go.uber.org/zap"
)

// MockSignalStore
type MockSignalStore struct{}

func (m *MockSignalStore) Create(ctx context.Context, signal models.Signal) error         { return nil }
func (m *MockSignalStore) CreateBatch(ctx context.Context, signals []models.Signal) error { return nil }
func (m *MockSignalStore) List(ctx context.Context, strategyID string, limit int) ([]models.Signal, error) {
	return nil, nil
}
func (m *MockSignalStore) Search(ctx context.Context, strategyID string, signalType models.SignalType, limit int) ([]models.Signal, error) {
	return nil, nil
}

// MockAdapter captures sent alerts
type MockAdapter struct {
	Sent []models.Signal
}

func (m *MockAdapter) Send(ctx context.Context, signal models.Signal, config json.RawMessage) error {
	m.Sent = append(m.Sent, signal)
	return nil
}

func TestAlertRouting(t *testing.T) {
	logger := zap.NewNop()
	mockStore := &MockSignalStore{}
	am := alerts.NewAlertManager(logger, mockStore)

	mock := &MockAdapter{}
	am.RegisterAdapter(models.AlertChannelWebhook, mock)

	// Config: Strategy "strat-1" -> Webhook
	cfg := models.AlertConfig{
		StrategyID: "strat-1",
		Channel:    models.AlertChannelWebhook,
		Config:     []byte(`{"url":"http://example.com"}`),
	}
	am.LoadConfigs([]models.AlertConfig{cfg})

	// Signal for strat-1
	sig1 := models.Signal{StrategyID: "strat-1", Symbol: "BTC", Action: models.SignalActionBuy, Price: 100}
	if err := am.ProcessSignal(context.Background(), sig1); err != nil {
		t.Fatalf("ProcessSignal failed: %v", err)
	}

	// Wait a bit for goroutine
	time.Sleep(100 * time.Millisecond)

	if len(mock.Sent) != 1 {
		t.Errorf("Expected 1 alert sent, got %d", len(mock.Sent))
	}

	// Signal for strat-2 (no config)
	sig2 := models.Signal{StrategyID: "strat-2"}
	if err := am.ProcessSignal(context.Background(), sig2); err != nil {
		t.Fatalf("ProcessSignal failed: %v", err)
	}

	time.Sleep(50 * time.Millisecond)
	if len(mock.Sent) != 1 {
		t.Errorf("Expected still 1 alert sent, got %d", len(mock.Sent))
	}
}
