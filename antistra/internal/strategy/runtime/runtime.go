package runtime

import (
	"fmt"
	"sync"

	"antistra/internal/indicators"
	"antistra/internal/models"
	"antistra/internal/strategy/dag"
)

// NodeOutput types
type NodeResult struct {
	Value interface{}
	Err   error
}

// Runtime manages the execution state of a strategy
type Runtime struct {
	Graph *dag.Graph

	// State for indicators (RollingWindows)
	// Map NodeID -> RollingWindow
	windows map[string]*indicators.RollingWindow

	// Cache for indicators (instances)
	// Map NodeID -> Indicator
	inds map[string]indicators.Indicator

	// Memoization for the current evaluation cycle
	// Map NodeID -> Result
	nodeCache map[string]NodeResult

	// Track last signal to prevent duplicates
	lastSignal string // "BUY", "SELL", or ""

	StrategyID string
	mu         sync.Mutex
}

// NewRuntime initializes a runtime environment for the graph
func NewRuntime(strategyID string, g *dag.Graph) (*Runtime, error) {
	rt := &Runtime{
		StrategyID: strategyID,
		Graph:      g,
		windows:    make(map[string]*indicators.RollingWindow),
		inds:       make(map[string]indicators.Indicator),
		nodeCache:  make(map[string]NodeResult),
	}

	// Initialize indicators and windows based on graph nodes
	for id, node := range g.Nodes {
		if node.Type == dag.NodeTypeIndicator {
			if err := rt.initIndicator(id, node); err != nil {
				return nil, err
			}
		}
	}

	return rt, nil
}

func (rt *Runtime) initIndicator(id string, node *dag.Node) error {
	// Parse params
	params := node.Params

	// Helper to get int param
	getInt := func(key string) (int, error) {
		val, ok := params[key]
		if !ok {
			return 0, fmt.Errorf("missing param %s", key)
		}
		// JSON unmarshal makes numbers float64
		if f, ok := val.(float64); ok {
			return int(f), nil
		}
		if i, ok := val.(int); ok {
			return i, nil
		}
		return 0, fmt.Errorf("invalid type for param %s", key)
	}

	// Helper to get window size from indicator requirements
	// For simplicity, we assume window size = period + buffer
	// In reality we should ask the indicator struct how much history it needs.

	indName, ok := params["indicator"].(string) // e.g. "SMA", "RSI"
	if !ok {
		// Try to infer from some other field or require it?
		// For now let's assume specific node types might map to indicators or "name" param
		// The example user plan implies node type "INDICATOR" and params
		return fmt.Errorf("indicator name missing in params")
	}

	var ind indicators.Indicator
	var windowSize int
	var err error

	switch indName {
	case "SMA":
		period, e := getInt("period")
		if e != nil {
			return e
		}
		ind = indicators.NewSMA(period)
		windowSize = period
	case "EMA":
		period, e := getInt("period")
		if e != nil {
			return e
		}
		ind = indicators.NewEMA(period)
		windowSize = period * 3 // EMA needs more history for convergence
	case "RSI":
		period, e := getInt("period")
		if e != nil {
			return e
		}
		ind = indicators.NewRSI(period)
		windowSize = period * 10
	case "MACD":
		fast, e := getInt("fast")
		if e != nil {
			return e
		}
		slow, e := getInt("slow")
		if e != nil {
			return e
		}
		signal, e := getInt("signal")
		if e != nil {
			return e
		}
		ind = indicators.NewMACD(fast, slow, signal)
		windowSize = slow * 3
	default:
		return fmt.Errorf("unknown indicator: %s", indName)
	}

	if err != nil {
		return err
	}

	rt.inds[id] = ind
	rt.windows[id] = indicators.NewRollingWindow(windowSize)

	return nil
}

// Update inputs
// We assumes INPUT nodes are global inputs for the strategy (e.g. Tick)
// In a real DAG, inputs need to be fed into specific INPUT nodes.
// For MVP, we'll assume INPUT nodes extract data from the Tick.
func (rt *Runtime) updateInputs(tick models.Tick) {
	// For indicators, we need to feed the RAW price/volume into their windows.
	// But wait, the DAG structure implies:
	// INPUT(price) -> INDICATOR(SMA)
	// So the INDICATOR node needs to pull data from INPUT node?

	// Actually, indicators usually maintain their own internal state (the window).
	// In this design `windows map[string]*RollingWindow`, the window belongs to the INDICATOR node.
	// But the DATA comes from the input.

	// Issue: If we have multiple indicators on "Close", we shouldn't duplicate the window for each if they are same timeframe.
	// But strictly following the Node-based approach:
	// When we evaluate an INDICATOR node, we need to add the LATEST value from its parent (INPUT) to its window?
	// OR do we push data into windows before evaluation?

	// Let's go with: Evaluate(IndicatorNode) ->
	// 1. Evaluate Input InputNode (get current price).
	// 2. Add current price to IndicatorNode's Window.
	// 3. Calculate().

	// BUT, we must ensure we only add ONCE per tick.
	// The `nodeCache` handles memoization of the OUTPUT.
	// We also need to ensure we only `Add` to window once per tick.
	// We can use a `tickID` or just clear cache per Evaluate call.
	// Since Evaluate is called once per tick, we can assume if we are calculating, we should push?
	// NO, if we have a diamond dependency, we might visit the node twice?
	// Use `nodeCache`. If in cache, return result.
	// If not in cache, -> fetch input -> push to window -> calc -> store result.
}
