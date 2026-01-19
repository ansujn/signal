package indicators

import (
	"fmt"
)

// EMA represents an Exponential Moving Average indicator
type EMA struct {
	Period int
}

// NewEMA creates a new EMA indicator
func NewEMA(period int) *EMA {
	return &EMA{Period: period}
}

// Calculate computes the EMA from the rolling window
// This is a naive implementation calculating from the window slice.
// Ideally, EMA should be stateful, but for stateless DAG evaluation,
// we recalculate over the window or assume the window contains enough history for convergence.
// Standard practice with limited window is to use SMA for the first point.
func (e *EMA) Calculate(window *RollingWindow) (float64, error) {
	values := window.GetValues()
	if len(values) < e.Period {
		return 0, fmt.Errorf("%w: need %d values, got %d", ErrNotEnoughData, e.Period, len(values))
	}

	// For a rolling window calculation without persistent state, we need to iterate from the start of the window
	// to aproximate the current EMA. The window should ideally be larger than the period (e.g. 3x) for accuracy.
	// Here we just calculate over the available data in the window logic.

	multiplier := 2.0 / float64(e.Period+1)

	// Start with SMA of the first 'Period' elements as the initial EMA
	// Actually, standard typically starts with first value or SMA of first N.
	// Let's use SMA of first 'Period' values as the seed if we have enough data,
	// or specific logic if the user provides a window exactly equal to period.

	// Implementation:
	// 1. Calculate SMA for the first 'Period' data points
	// 2. Iterate through the rest to calculate EMA

	// Check if we have enough data for at least one EMA value
	// We strictly need at least 'Period' data points.

	// Calculate seed SMA
	firstChunk := values[:e.Period]
	sum := 0.0
	for _, v := range firstChunk {
		sum += v
	}
	currentEMA := sum / float64(e.Period)

	// Calculate EMA for the remaining points
	for i := e.Period; i < len(values); i++ {
		currentEMA = (values[i]-currentEMA)*multiplier + currentEMA
	}

	return currentEMA, nil
}

func (e *EMA) Metadata() IndicatorMetadata {
	return IndicatorMetadata{
		Name: "EMA",
		Params: map[string]interface{}{
			"period": e.Period,
		},
	}
}

// Helper to calculate standard EMA multiplier
func Multiplier(period int) float64 {
	return 2.0 / float64(period+1)
}
