package runtime_test

import (
	"testing"
	"time"

	"antistra/internal/models"
	"antistra/internal/strategy/dag"
	"antistra/internal/strategy/runtime"
)

func TestEvaluate_SimpleSMA(t *testing.T) {
	// Strategy: Close > SMA(3) -> Buy
	// Nodes:
	// 1. INPUT (price)
	// 2. INDICATOR (SMA 3, input=1)
	// 3. CONDITION (> , input=1, input=2)
	// 4. ACTION (Buy, input=3)

	graph := &dag.Graph{
		Nodes: map[string]*dag.Node{
			"1": {ID: "1", Type: dag.NodeTypeInput, Params: map[string]interface{}{"field": "price"}},
			"2": {ID: "2", Type: dag.NodeTypeIndicator, InputIDs: []string{"1"}, Params: map[string]interface{}{"indicator": "SMA", "period": 3}},
			"3": {ID: "3", Type: dag.NodeTypeCondition, InputIDs: []string{"1", "2"}, Params: map[string]interface{}{"operator": ">"}},
			"4": {ID: "4", Type: dag.NodeTypeAction, InputIDs: []string{"3"}, Params: map[string]interface{}{"side": "BUY"}},
		},
		Root: "4",
	}
	graph.ResolveLinks()

	rt, err := runtime.NewRuntime("test-simple-sma", graph)
	if err != nil {
		t.Fatalf("Failed to init runtime: %v", err)
	}

	// Tick 1: Price 100.
	// SMA state: [100]. SMA = err (need 3)
	// Condition should fail (error propagation? or handle gracefully?)
	// Indicators return error if not enough data.
	// Runtime should propagate error.

	tick1 := models.Tick{Symbol: "BTC", Price: 100, Timestamp: time.Now()}
	sig, err := rt.Evaluate(tick1)
	// Should fail due to SMA not ready
	if err == nil {
		t.Logf("Expected error (not enough data), got nil. Result: %v", sig)
		// Usually we might want to suppress "not enough data" errors in production loop,
		// but here strict check returns error.
	}

	// Tick 2: Price 110.
	// SMA state: [100, 110].
	rt.Evaluate(models.Tick{Symbol: "BTC", Price: 110, Timestamp: time.Now()})

	// Tick 3: Price 120.
	// SMA state: [100, 110, 120]. SMA = 110.
	// Condition: 120 > 110 is True.
	// Action: Buy.
	sig, err = rt.Evaluate(models.Tick{Symbol: "BTC", Price: 120, Timestamp: time.Now()})
	if err != nil {
		t.Fatalf("Tick 3 failed: %v", err)
	}

	if sig == nil {
		t.Fatal("Expected signal on Tick 3, got nil")
	}
	if sig.Action != models.SignalActionBuy {
		t.Errorf("Expected BUY, got %s", sig.Action)
	}
	if sig.Price != 120 {
		t.Errorf("Expected signal price 120, got %f", sig.Price)
	}
}

func TestEvaluate_NoSignal(t *testing.T) {
	// Strategy: Close < SMA(3) -> Buy

	graph := &dag.Graph{
		Nodes: map[string]*dag.Node{
			"1": {ID: "1", Type: dag.NodeTypeInput, Params: map[string]interface{}{"field": "price"}},
			"2": {ID: "2", Type: dag.NodeTypeIndicator, InputIDs: []string{"1"}, Params: map[string]interface{}{"indicator": "SMA", "period": 3}},
			"3": {ID: "3", Type: dag.NodeTypeCondition, InputIDs: []string{"1", "2"}, Params: map[string]interface{}{"operator": "<"}},
			"4": {ID: "4", Type: dag.NodeTypeAction, InputIDs: []string{"3"}, Params: map[string]interface{}{"side": "BUY"}},
		},
		Root: "4",
	}
	graph.ResolveLinks()

	rt, _ := runtime.NewRuntime("test-no-signal", graph)

	// Feed enough data
	rt.Evaluate(models.Tick{Price: 100})
	rt.Evaluate(models.Tick{Price: 110})

	// Tick 3: Price 120. SMA=110.
	// Condition: 120 < 110 is False.
	// No signal.
	sig, err := rt.Evaluate(models.Tick{Price: 120})
	if err != nil {
		t.Fatalf("Tick 3 failed: %v", err)
	}
	if sig != nil {
		t.Errorf("Expected no signal, got %v", sig)
	}
}
