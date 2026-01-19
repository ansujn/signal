package indicators

import "fmt"

// SMA represents a Simple Moving Average indicator
type SMA struct {
	Period int
}

// NewSMA creates a new SMA indicator
func NewSMA(period int) *SMA {
	return &SMA{Period: period}
}

// Calculate computes the SMA from the rolling window
func (s *SMA) Calculate(window *RollingWindow) (float64, error) {
	values := window.GetValues()
	if len(values) < s.Period {
		return 0, fmt.Errorf("%w: need %d values, got %d", ErrNotEnoughData, s.Period, len(values))
	}

	// Use only the last 'Period' values
	slice := values[len(values)-s.Period:]
	sum := 0.0
	for _, v := range slice {
		sum += v
	}

	return sum / float64(s.Period), nil
}

func (s *SMA) Metadata() IndicatorMetadata {
	return IndicatorMetadata{
		Name: "SMA",
		Params: map[string]interface{}{
			"period": s.Period,
		},
	}
}
