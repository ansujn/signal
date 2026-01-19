package handlers

import (
	"net/http"
	"time"

	"antistra/internal/store"
	"antistra/internal/strategy/runtime"

	// Typo check? Will use models
	"antistra/internal/models"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type BacktestHandler struct {
	stratStore  store.StrategyStore
	marketStore store.MarketStore
	signalStore store.SignalStore
}

func NewBacktestHandler(stratStore store.StrategyStore, marketStore store.MarketStore, signalStore store.SignalStore) *BacktestHandler {
	return &BacktestHandler{
		stratStore:  stratStore,
		marketStore: marketStore,
		signalStore: signalStore,
	}
}

// RunBacktest handles POST /strategies/:id/backtest
// Params: from (RFC3339), to (RFC3339), symbol (optional)
func (h *BacktestHandler) RunBacktest(c echo.Context) error {
	id := c.Param("id")
	timeframeStr := c.QueryParam("timeframe") // e.g. "5m", "15m", "1h"

	// Parse Timeframe
	var targetDuration time.Duration
	if timeframeStr != "" {
		d, err := time.ParseDuration(timeframeStr)
		if err == nil {
			targetDuration = d
		}
	}

	// Parse Time Range
	to := time.Now()
	from := to.Add(-24 * time.Hour) // Default last 24h

	if fromStr := c.QueryParam("from"); fromStr != "" {
		if t, err := time.Parse(time.RFC3339, fromStr); err == nil {
			from = t
		}
	}
	if toStr := c.QueryParam("to"); toStr != "" {
		if t, err := time.Parse(time.RFC3339, toStr); err == nil {
			to = t
		}
	}

	// Fetch Strategy
	strat, err := h.stratStore.Get(c.Request().Context(), id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Strategy not found"})
	}

	// Determine Symbols to run
	var symbols []string
	reqSymbol := c.QueryParam("symbol")
	if reqSymbol != "" && reqSymbol != "all" {
		symbols = []string{reqSymbol}
	} else {
		// Fetch all symbols from market data
		symbols, err = h.marketStore.ListSymbols(c.Request().Context())
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to list symbols"})
		}
	}

	if len(symbols) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "No symbols available for backtest"})
	}

	var totalBarsProcessed int
	var allSignals []models.Signal

	// Process each symbol
	for _, symbol := range symbols {
		bars, err := h.marketStore.GetBarsSince(c.Request().Context(), symbol, from)
		if err != nil {
			continue // Skip failed symbols
		}

		// Filter 'to'
		var filteredBars []models.Bar
		for _, b := range bars {
			if !b.Timestamp.After(to) {
				filteredBars = append(filteredBars, b)
			}
		}

		if len(filteredBars) == 0 {
			continue
		}

		// Initialize Runtime for this symbol
		rt, err := runtime.NewRuntime(id, strat.DAG)
		if err != nil {
			continue
		}

		// Prepare Bars for evaluation
		var evalBars []models.Bar
		if targetDuration > time.Minute {
			// Resample 1m bars to target duration
			resampler := &resamplerAdaptor{
				targetDuration: targetDuration,
				currentBar:     nil,
			}
			for _, b := range filteredBars {
				if closedBar := resampler.push(b); closedBar != nil {
					evalBars = append(evalBars, *closedBar)
				}
			}
			if lastBar := resampler.flush(); lastBar != nil {
				evalBars = append(evalBars, *lastBar)
			}
		} else {
			evalBars = filteredBars
		}

		totalBarsProcessed += len(evalBars)

		// Evaluation Loop
		warmupCount := 50
		if len(evalBars) < warmupCount {
			warmupCount = 0
		}

		for i, bar := range evalBars {
			tick := models.Tick{
				Symbol:    bar.Symbol,
				Price:     bar.Close,
				Volume:    bar.Volume,
				Timestamp: bar.Timestamp,
			}

			if i < warmupCount {
				_, _ = rt.Evaluate(tick)
				continue
			}

			sig, err := rt.Evaluate(tick)
			if err == nil && sig != nil {
				sig.ID = uuid.NewString()
				sig.StrategyID = strat.ID
				sig.Type = models.SignalTypeBacktest
				if sig.Metadata == nil {
					sig.Metadata = make(map[string]interface{})
				}
				sig.Metadata["backtest_run"] = time.Now().Unix()
				sig.Metadata["ref_timeframe"] = timeframeStr
				allSignals = append(allSignals, *sig)
			}
		}
	}

	// Persist all signals
	if len(allSignals) > 0 {
		if err := h.signalStore.CreateBatch(c.Request().Context(), allSignals); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to save signals"})
		}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"status":            "success",
		"symbols_processed": len(symbols),
		"bars_processed":    totalBarsProcessed,
		"signals_generated": len(allSignals),
		"timeframe":         timeframeStr,
		"from":              from,
		"to":                to,
	})
}

// Simple internal resampler adaptor for models.Bar
type resamplerAdaptor struct {
	targetDuration time.Duration
	currentBar     *models.Bar
}

func (r *resamplerAdaptor) push(b models.Bar) *models.Bar {
	bucketTime := b.Timestamp.Truncate(r.targetDuration)
	if r.currentBar == nil {
		r.currentBar = &models.Bar{
			Symbol:    b.Symbol,
			Open:      b.Open,
			High:      b.High,
			Low:       b.Low,
			Close:     b.Close,
			Volume:    b.Volume,
			Timestamp: bucketTime,
		}
		return nil
	}

	if bucketTime.Equal(r.currentBar.Timestamp) {
		if b.High > r.currentBar.High {
			r.currentBar.High = b.High
		}
		if b.Low < r.currentBar.Low {
			r.currentBar.Low = b.Low
		}
		r.currentBar.Close = b.Close
		r.currentBar.Volume += b.Volume
		return nil
	} else {
		closed := *r.currentBar
		r.currentBar = &models.Bar{
			Symbol:    b.Symbol,
			Open:      b.Open,
			High:      b.High,
			Low:       b.Low,
			Close:     b.Close,
			Volume:    b.Volume,
			Timestamp: bucketTime,
		}
		return &closed
	}
}

func (r *resamplerAdaptor) flush() *models.Bar {
	return r.currentBar
}
