package models

import (
	"antistra/internal/strategy/dag"
	"encoding/json"
	"time"
)

// StrategyStatus defines the lifecycle state of a strategy
type StrategyStatus string

const (
	StrategyStatusDraft    StrategyStatus = "draft"
	StrategyStatusActive   StrategyStatus = "active"
	StrategyStatusPaused   StrategyStatus = "paused"
	StrategyStatusArchived StrategyStatus = "archived"
)

// Strategy represents a trading strategy definition
type Strategy struct {
	ID        string         `json:"id" db:"id"`
	Name      string         `json:"name" db:"name"`
	Version   int            `json:"version" db:"version"`
	DAG       *dag.Graph     `json:"dag" db:"dag"` // JSONB representation of the strategy logic
	Status    StrategyStatus `json:"status" db:"status"`
	Timeframe string         `json:"timeframe" db:"timeframe"` // e.g., "1m", "5m", "1h"
	CreatedAt time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt time.Time      `json:"updated_at" db:"updated_at"`
}

// IndicatorMetadata defines the configuration for an indicator
type IndicatorMetadata struct {
	Name       string          `json:"name"`
	Timeframe  string          `json:"timeframe"`  // e.g., "1m", "5m", "1h"
	Parameters json.RawMessage `json:"parameters"` // Specific params like Period, StdDev etc.
}

// AlertChannelType defines where alerts are sent
type AlertChannelType string

const (
	AlertChannelWebhook AlertChannelType = "webhook"
	AlertChannelEmail   AlertChannelType = "email"
	AlertChannelPush    AlertChannelType = "push"
)

// AlertConfig defines the alerting rules for a strategy
type AlertConfig struct {
	ID         string           `json:"id" db:"id"`
	StrategyID string           `json:"strategy_id" db:"strategy_id"`
	Channel    AlertChannelType `json:"channel" db:"channel"`
	Config     json.RawMessage  `json:"config" db:"config"` // e.g. webhook URL, email address
	CreatedAt  time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time        `json:"updated_at" db:"updated_at"`
}

// Tick represents a market data update
type Tick struct {
	Symbol    string    `json:"symbol"`
	Price     float64   `json:"price"`
	Volume    float64   `json:"volume"`
	Timestamp time.Time `json:"timestamp"`
}

// SignalAction defines the type of action (Buy/Sell)
type SignalAction string

const (
	SignalActionBuy  SignalAction = "BUY"
	SignalActionSell SignalAction = "SELL"
)

// SignalType defines whether a signal is from live trading or backtesting
type SignalType string

const (
	SignalTypeLive     SignalType = "LIVE"
	SignalTypeBacktest SignalType = "BACKTEST"
)

// Signal represents a generated trading signal
type Signal struct {
	ID         string                 `json:"id" db:"id"`
	StrategyID string                 `json:"strategy_id" db:"strategy_id"`
	Symbol     string                 `json:"symbol" db:"symbol"`
	Action     SignalAction           `json:"action" db:"side"`
	Type       SignalType             `json:"type" db:"type"`
	Price      float64                `json:"price" db:"price"`
	Timestamp  time.Time              `json:"timestamp" db:"time"`
	Metadata   map[string]interface{} `json:"metadata,omitempty" db:"metadata"`
}

type Bar struct {
	Symbol    string    `json:"symbol"`
	Open      float64   `json:"open"`
	High      float64   `json:"high"`
	Low       float64   `json:"low"`
	Close     float64   `json:"close"`
	Volume    float64   `json:"volume"`
	Timestamp time.Time `json:"timestamp"`
}
