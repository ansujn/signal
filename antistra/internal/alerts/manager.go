package alerts

import (
	"context"
	"net/http"
	"sync"
	"time"

	"antistra/internal/models"

	"antistra/internal/store"

	"go.uber.org/zap"
)

// AlertManager handles the routing of signals to configured channels
type AlertManager struct {
	configs     map[string][]models.AlertConfig
	adapters    map[models.AlertChannelType]DeliveryAdapter
	signalStore store.SignalStore
	logger      *zap.Logger
	mu          sync.RWMutex
}

func NewAlertManager(logger *zap.Logger, signalStore store.SignalStore) *AlertManager {
	am := &AlertManager{
		configs:     make(map[string][]models.AlertConfig),
		adapters:    make(map[models.AlertChannelType]DeliveryAdapter),
		signalStore: signalStore,
		logger:      logger,
	}

	// Register default adapters
	am.RegisterAdapter(models.AlertChannelWebhook, &WebhookAdapter{Client: &http.Client{Timeout: 5 * time.Second}})
	// We can map email/push to LogAdapter for now as stubs
	logAdapter := &LogAdapter{Logger: logger}
	am.RegisterAdapter(models.AlertChannelEmail, logAdapter)
	am.RegisterAdapter(models.AlertChannelPush, logAdapter)

	return am
}

func (am *AlertManager) RegisterAdapter(channel models.AlertChannelType, adapter DeliveryAdapter) {
	am.mu.Lock()
	defer am.mu.Unlock()
	am.adapters[channel] = adapter
}

func (am *AlertManager) LoadConfigs(configs []models.AlertConfig) {
	am.mu.Lock()
	defer am.mu.Unlock()

	// Reset and reload
	am.configs = make(map[string][]models.AlertConfig)
	for _, cfg := range configs {
		am.configs[cfg.StrategyID] = append(am.configs[cfg.StrategyID], cfg)
	}
}

func (am *AlertManager) ProcessSignal(ctx context.Context, signal models.Signal) error {
	// Persist signal to DB
	if err := am.signalStore.Create(ctx, signal); err != nil {
		am.logger.Error("Failed to store signal", zap.Error(err))
	}

	am.mu.RLock()
	configs, ok := am.configs[signal.StrategyID]
	am.mu.RUnlock()

	if !ok || len(configs) == 0 {
		return nil
	}

	for _, cfg := range configs {
		am.mu.RLock()
		adapter, ok := am.adapters[cfg.Channel]
		am.mu.RUnlock()

		if !ok {
			am.logger.Warn("No adapter found for channel", zap.String("channel", string(cfg.Channel)))
			continue
		}

		// Execute asynchronously to avoid blocking the runtime loop?
		// For MVP, synchronous or goroutine. Goroutine safer for throughput.
		go func(c models.AlertConfig, s models.Signal) {
			// Create a detached context with timeout for delivery
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()

			if err := adapter.Send(ctx, s, c.Config); err != nil {
				am.logger.Error("Failed to send alert",
					zap.String("channel", string(c.Channel)),
					zap.Error(err),
				)
			}
		}(cfg, signal)
	}

	return nil
}

func (am *AlertManager) GetHistory(ctx context.Context, strategyID string, limit int) ([]models.Signal, error) {
	return am.signalStore.List(ctx, strategyID, limit)
}
