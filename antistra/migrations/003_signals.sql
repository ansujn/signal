CREATE TYPE signal_type AS ENUM ('LIVE', 'BACKTEST');

CREATE TABLE IF NOT EXISTS signals (
    id UUID PRIMARY KEY,
    strategy_id UUID NOT NULL REFERENCES strategies(id) ON DELETE CASCADE,
    symbol VARCHAR(20) NOT NULL,
    time TIMESTAMPTZ NOT NULL,
    side VARCHAR(10) NOT NULL, -- BUY, SELL
    type VARCHAR(20) NOT NULL DEFAULT 'LIVE', -- LIVE, BACKTEST
    price NUMERIC,
    metadata JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_signals_strategy_time ON signals(strategy_id, time DESC);
CREATE INDEX idx_signals_type ON signals(type);
