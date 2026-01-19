package market

import (
	"time"
)

// Bar represents a candlestick
type Bar struct {
	Symbol    string
	Open      float64
	High      float64
	Low       float64
	Close     float64
	Volume    float64
	Timestamp time.Time
	Duration  time.Duration
}

// Resampler aggregates small bars into larger bars
type Resampler struct {
	TargetDuration time.Duration
	CurrentBar     *Bar
	ClosedBarChan  chan Bar
}

func NewResampler(duration time.Duration) *Resampler {
	return &Resampler{
		TargetDuration: duration,
		ClosedBarChan:  make(chan Bar, 100),
	}
}

// Push adds a source bar (e.g. 1m) and attempts to aggregate
func (r *Resampler) Push(b Bar) {
	// Align timestamp to target duration bucket
	// e.g. 10:03, 5m -> 10:00
	bucketTime := b.Timestamp.Truncate(r.TargetDuration)

	if r.CurrentBar == nil {
		// Start new bar
		r.CurrentBar = &Bar{
			Symbol:    b.Symbol,
			Open:      b.Open,
			High:      b.High,
			Low:       b.Low,
			Close:     b.Close,
			Volume:    b.Volume,
			Timestamp: bucketTime,
			Duration:  r.TargetDuration,
		}
		return
	}

	// Check if this bar belongs to the current bucket
	if bucketTime.Equal(r.CurrentBar.Timestamp) {
		// Update current bar
		if b.High > r.CurrentBar.High {
			r.CurrentBar.High = b.High
		}
		if b.Low < r.CurrentBar.Low {
			r.CurrentBar.Low = b.Low
		}
		r.CurrentBar.Close = b.Close
		r.CurrentBar.Volume += b.Volume
	} else {
		// Previous bar is closed (time moved to next bucket)
		r.ClosedBarChan <- *r.CurrentBar

		// Start new bar for the new bucket
		r.CurrentBar = &Bar{
			Symbol:    b.Symbol,
			Open:      b.Open,
			High:      b.High,
			Low:       b.Low,
			Close:     b.Close,
			Volume:    b.Volume,
			Timestamp: bucketTime,
			Duration:  r.TargetDuration,
		}
	}
}

// Flush returns the current bar and clears it (useful at end of stream)
func (r *Resampler) Flush() *Bar {
	b := r.CurrentBar
	r.CurrentBar = nil
	return b
}
