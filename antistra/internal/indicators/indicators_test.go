package indicators_test

import (
	"math"
	"testing"

	"antistra/internal/indicators"
)

func assertFloat(t *testing.T, expected, actual, epsilon float64) {
	if math.Abs(expected-actual) > epsilon {
		t.Errorf("Expected %.4f, but got %.4f", expected, actual)
	}
}

func TestRollingWindow(t *testing.T) {
	rw := indicators.NewRollingWindow(3)
	rw.Add(1.0)
	rw.Add(2.0)

	vals := rw.GetValues()
	if len(vals) != 2 {
		t.Errorf("Expected 2 values, got %d", len(vals))
	}
	if vals[0] != 1.0 || vals[1] != 2.0 {
		t.Errorf("Unexpected values: %v", vals)
	}

	rw.Add(3.0)
	rw.Add(4.0) // Should overwrite 1.0

	vals = rw.GetValues()
	if len(vals) != 3 {
		t.Errorf("Expected 3 values, got %d", len(vals))
	}
	// Order should be 2.0, 3.0, 4.0
	if vals[0] != 2.0 || vals[1] != 3.0 || vals[2] != 4.0 {
		t.Errorf("Unexpected values after overwrite: %v", vals)
	}
}

func TestSMA(t *testing.T) {
	rw := indicators.NewRollingWindow(5)
	sma := indicators.NewSMA(3)

	// Add data
	rw.Add(10)
	rw.Add(20)

	// Not enough data
	_, err := sma.Calculate(rw)
	if err == nil {
		t.Error("Expected error for insufficient data")
	}

	rw.Add(30)
	// Now we have 10, 20, 30. SMA(3) = 20
	val, err := sma.Calculate(rw)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	assertFloat(t, 20.0, val, 0.001)

	rw.Add(40)
	// Window: 10, 20, 30, 40. SMA(3) of last 3 (20, 30, 40) = 30
	val, err = sma.Calculate(rw)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	assertFloat(t, 30.0, val, 0.001)
}

func TestEMA(t *testing.T) {
	// Period 3. Multiplier = 2/(3+1) = 0.5
	ema := indicators.NewEMA(3)
	rw := indicators.NewRollingWindow(10)

	// Seed: 10, 10, 10 -> SMA=10, EMA=10
	rw.Add(10)
	rw.Add(10)
	rw.Add(10)

	val, err := ema.Calculate(rw)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	assertFloat(t, 10.0, val, 0.001)

	// Next: 20
	// EMA = (20 - 10)*0.5 + 10 = 15
	rw.Add(20)
	val, err = ema.Calculate(rw)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	assertFloat(t, 15.0, val, 0.001)
}

func TestRSI(t *testing.T) {
	// RSI(2).
	// Need 2+1 = 3 values minimum.
	rsi := indicators.NewRSI(2)
	rw := indicators.NewRollingWindow(10)

	rw.Add(10)
	rw.Add(11) // Gain 1
	rw.Add(12) // Gain 1
	// Period 2.
	// Changes: 1, 1.
	// AvgGain = 1, AvgLoss = 0.
	// RS = infinity -> RSI = 100.

	val, err := rsi.Calculate(rw)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	assertFloat(t, 100.0, val, 0.001)

	rw.Add(11) // Loss 1.
	// Previous AvgGain=1, AvgLoss=0.
	// Current Change = -1 (Loss 1).
	// New AvgGain = (1*(1) + 0)/2 = 0.5
	// New AvgLoss = (0*(1) + 1)/2 = 0.5
	// RS = 1. RSI = 100 - 100/2 = 50.
	val, err = rsi.Calculate(rw)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	assertFloat(t, 50.0, val, 0.001)
}
