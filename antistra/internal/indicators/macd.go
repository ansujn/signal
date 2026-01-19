package indicators

import (
	"fmt"
)

// MACD represents the MACD indicator
type MACD struct {
	FastPeriod   int
	SlowPeriod   int
	SignalPeriod int
}

// NewMACD creates a new MACD indicator (default 12, 26, 9)
func NewMACD(fast, slow, signal int) *MACD {
	return &MACD{
		FastPeriod:   fast,
		SlowPeriod:   slow,
		SignalPeriod: signal,
	}
}

// Calculate computes the MACD histogram value (MACD Line - Signal Line)
// NOTE: This function currently returns the Histogram value.
// In a real system, we might want to return a struct {MACD, Signal, Histogram}
// For this interface returning float64, we'll return the Histogram as it's the primary "oscillator" value,
// but usually strategies check for crossovers.
// TODO: Refactor Indicator interface to support multiple return values or complex types?
// For now, let's assume we implement specific getters if needed, or return the main value.
func (m *MACD) Calculate(window *RollingWindow) (float64, error) {
	values := window.GetValues()
	// We need enough data for the Slow EMA to stabilize reasonably well
	if len(values) < m.SlowPeriod {
		return 0, fmt.Errorf("%w: need %d values, got %d", ErrNotEnoughData, m.SlowPeriod, len(values))
	}

	// Helper to calculate EMA series
	calculateEMA := func(data []float64, period int) []float64 {
		if len(data) < period {
			return nil
		}
		result := make([]float64, len(data))
		// SMA seed
		sum := 0.0
		for i := 0; i < period; i++ {
			sum += data[i]
		}
		current := sum / float64(period)
		// Fill first period-1 with 0 or something (they aren't valid EMAs technically)
		// For alignment we'll just put the seed at index period-1
		result[period-1] = current

		multiplier := 2.0 / float64(period+1)
		for i := period; i < len(data); i++ {
			current = (data[i]-current)*multiplier + current
			result[i] = current
		}
		return result
	}

	slowEMAs := calculateEMA(values, m.SlowPeriod)
	fastEMAs := calculateEMA(values, m.FastPeriod)

	// valid MACD line starts from SlowPeriod-1
	macdLine := make([]float64, len(values))
	validDataCount := 0

	// We only care about the tail where both exist
	// But Signal line needs 'SignalPeriod' of MACD line values.

	for i := 0; i < len(values); i++ {
		if i >= m.SlowPeriod-1 {
			macdLine[i] = fastEMAs[i] - slowEMAs[i]
			validDataCount++
		}
	}

	if validDataCount < m.SignalPeriod {
		return 0, fmt.Errorf("%w: need more data for signal line", ErrNotEnoughData)
	}

	// Calculate Signal Line (EMA of MACD Line)
	// We need to extract the valid MACD chunk to feed into EMA calc
	validMACD := macdLine[m.SlowPeriod-1:]
	signalEMAs := calculateEMA(validMACD, m.SignalPeriod)

	// Last values
	lastMACD := validMACD[len(validMACD)-1]
	lastSignal := signalEMAs[len(signalEMAs)-1]

	histogram := lastMACD - lastSignal

	return histogram, nil
}

func (m *MACD) Metadata() IndicatorMetadata {
	return IndicatorMetadata{
		Name: "MACD",
		Params: map[string]interface{}{
			"fast":   m.FastPeriod,
			"slow":   m.SlowPeriod,
			"signal": m.SignalPeriod,
		},
	}
}
