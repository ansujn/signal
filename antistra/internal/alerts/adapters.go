package alerts

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"antistra/internal/models"

	"go.uber.org/zap"
)

// DeliveryAdapter defines the interface for sending alerts
type DeliveryAdapter interface {
	Send(ctx context.Context, signal models.Signal, config json.RawMessage) error
}

// LogAdapter simply logs the signal (default)
type LogAdapter struct {
	Logger *zap.Logger
}

func (l *LogAdapter) Send(ctx context.Context, signal models.Signal, config json.RawMessage) error {
	l.Logger.Info("ALERT TRIGGERED",
		zap.String("strategy_id", signal.StrategyID),
		zap.String("symbol", signal.Symbol),
		zap.String("action", string(signal.Action)),
		zap.Float64("price", signal.Price),
	)
	return nil
}

// WebhookAdapter sends a POST request
type WebhookAdapter struct {
	Client *http.Client
}

type WebhookConfig struct {
	URL string `json:"url"`
}

func (w *WebhookAdapter) Send(ctx context.Context, signal models.Signal, config json.RawMessage) error {
	var cfg WebhookConfig
	if err := json.Unmarshal(config, &cfg); err != nil {
		return fmt.Errorf("invalid webhook config: %w", err)
	}

	payload, err := json.Marshal(signal)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", cfg.URL, bytes.NewBuffer(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := w.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("webhook failed with status: %d", resp.StatusCode)
	}

	return nil
}
