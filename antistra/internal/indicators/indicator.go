package indicators

import (
	"errors"
	"sync"
)

var (
	ErrNotEnoughData = errors.New("not enough data points to calculate indicator")
)

// RollingWindow maintains a fixed-size buffer of historical data (prices/volumes)
type RollingWindow struct {
	size   int
	values []float64
	cursor int // points to the next insertion slot
	full   bool
	mu     sync.RWMutex
}

// NewRollingWindow creates a fixed-size rolling window
func NewRollingWindow(size int) *RollingWindow {
	if size <= 0 {
		size = 1
	}
	return &RollingWindow{
		size:   size,
		values: make([]float64, size),
	}
}

// Add appends a new value to the window, overwriting the oldest if full
func (rw *RollingWindow) Add(val float64) {
	rw.mu.Lock()
	defer rw.mu.Unlock()

	rw.values[rw.cursor] = val
	rw.cursor = (rw.cursor + 1) % rw.size
	if rw.cursor == 0 {
		rw.full = true
	}
}

// GetValues returns a copy of the values in chronological order (oldest to newest)
func (rw *RollingWindow) GetValues() []float64 {
	rw.mu.RLock()
	defer rw.mu.RUnlock()

	if !rw.full && rw.cursor == 0 {
		return []float64{}
	}

	result := make([]float64, 0, rw.size)
	if !rw.full {
		result = append(result, rw.values[:rw.cursor]...)
	} else {
		// Oldest is at rw.cursor, newest is at rw.cursor-1
		result = append(result, rw.values[rw.cursor:]...)
		result = append(result, rw.values[:rw.cursor]...)
	}
	return result
}

// IsFull check if the window has filled up its buffer
func (rw *RollingWindow) IsFull() bool {
	rw.mu.RLock()
	defer rw.mu.RUnlock()
	return rw.full
}

// Indicator defines the common interface for all technical indicators
type Indicator interface {
	Calculate(window *RollingWindow) (float64, error)
	Metadata() IndicatorMetadata
}

type IndicatorMetadata struct {
	Name   string
	Params map[string]interface{}
}
