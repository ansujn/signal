package indicators

import (
	"fmt"
)

// RSI represents a Relative Strength Index indicator
type RSI struct {
	Period int
}

// NewRSI creates a new RSI indicator
func NewRSI(period int) *RSI {
	return &RSI{Period: period}
}

// Calculate computes the RSI from the rolling window
// RSI requires a series of price changes (gains and losses).
// Similar to EMA, RSI is typically smoothed.
// Standard RSI uses Wilder's Smoothing (which is effectively an EMA with alpha = 1/N).
func (r *RSI) Calculate(window *RollingWindow) (float64, error) {
	values := window.GetValues()
	if len(values) < r.Period+1 { // Need period + 1 to calculate at least one change
		return 0, fmt.Errorf("%w: need %d values, got %d", ErrNotEnoughData, r.Period+1, len(values))
	}

	// Calculate changes
	changes := make([]float64, len(values)-1)
	for i := 0; i < len(values)-1; i++ {
		changes[i] = values[i+1] - values[i]
	}

	// First RSI calculation needs simple average of gains and losses over the first 'period' changes
	var avgGain, avgLoss float64
	for i := 0; i < r.Period; i++ {
		change := changes[i]
		if change > 0 {
			avgGain += change
		} else {
			avgLoss += -change
		}
	}
	avgGain /= float64(r.Period)
	avgLoss /= float64(r.Period)

	// Smoothing step for the rest of the data
	// Wilder's Smoothing: (Previous Avg * (n-1) + Current) / n
	for i := r.Period; i < len(changes); i++ {
		change := changes[i]
		var gain, loss float64
		if change > 0 {
			gain = change
		} else {
			loss = -change
		}

		avgGain = (avgGain*float64(r.Period-1) + gain) / float64(r.Period)
		avgLoss = (avgLoss*float64(r.Period-1) + loss) / float64(r.Period)
	}

	if avgLoss == 0 {
		return 100, nil
	}

	rs := avgGain / avgLoss
	return 100 - (100 / (1 + rs)), nil
}

func (r *RSI) Metadata() IndicatorMetadata {
	return IndicatorMetadata{
		Name: "RSI",
		Params: map[string]interface{}{
			"period": r.Period,
		},
	}
}
