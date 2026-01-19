package runtime

import (
	"fmt"

	"antistra/internal/models"
	"antistra/internal/strategy/dag"
)

// Evaluate processes a single tick through the strategy DAG
func (rt *Runtime) Evaluate(tick models.Tick) (*models.Signal, error) {
	rt.mu.Lock()
	defer rt.mu.Unlock()

	// Clear cache for this tick
	rt.nodeCache = make(map[string]NodeResult)

	// 1. Find Action Nodes (Roots)
	var actionNodes []*dag.Node
	for _, n := range rt.Graph.Nodes {
		if n.Type == dag.NodeTypeAction {
			actionNodes = append(actionNodes, n)
		}
	}

	if len(actionNodes) == 0 {
		return nil, fmt.Errorf("no action nodes found")
	}

	// 2. Execute all Action paths
	for _, actionNode := range actionNodes {
		res, err := rt.evaluateNode(actionNode.ID, tick)
		if err != nil {
			return nil, err
		}

		// 3. Process Result
		if signalType, ok := res.(string); ok && signalType != "" {
			// Only emit signal if it's different from the last one (state transition)
			if signalType != rt.lastSignal {
				rt.lastSignal = signalType
				// Valid signal generated
				return &models.Signal{
					StrategyID: rt.StrategyID,
					Symbol:     tick.Symbol,
					Action:     models.SignalAction(signalType),
					Price:      tick.Price,
					Timestamp:  tick.Timestamp,
				}, nil
			}
			// Same signal as before for this action path, move to next or return nil
			// Note: This logic assumes if one action triggers, it "consumes" the tick signal.
			// If both BUY and SELL trigger (logical error in strategy), we take the first.
			return nil, nil
		}
	}

	// No trigger for any action node - reset last signal
	rt.lastSignal = ""
	return nil, nil // No signal
}

func (rt *Runtime) evaluateNode(id string, tick models.Tick) (interface{}, error) {
	// Check Cache
	if res, ok := rt.nodeCache[id]; ok {
		if res.Err != nil {
			return nil, res.Err
		}
		return res.Value, nil
	}

	node, ok := rt.Graph.Nodes[id]
	if !ok {
		return nil, fmt.Errorf("node %s not found", id)
	}

	var result interface{}
	var err error

	// Execute based on type
	switch node.Type {
	case dag.NodeTypeInput:
		result, err = rt.evalInput(node, tick)

	case dag.NodeTypeIndicator:
		// Need input value first
		if len(node.Inputs) == 0 {
			err = fmt.Errorf("indicator %s has no input", id)
			break
		}
		// Expecting float input
		inVal, e := rt.evaluateNode(node.Inputs[0].ID, tick)
		if e != nil {
			err = e
			break
		}

		valFloat, ok := inVal.(float64)
		if !ok {
			err = fmt.Errorf("indicator input must be float")
			break
		}

		// Update Window logic!
		// We must update the window before calculating.
		// AND we must ensure we don't update it multiple times if visited multiple times.
		// Since we have `nodeCache`, we execute this block EXACTLY ONCE per tick.
		// So it's safe to Add() here.

		win := rt.windows[id]
		win.Add(valFloat)

		// Calculate
		ind := rt.inds[id]
		result, err = ind.Calculate(win)

	case dag.NodeTypeCondition:
		result, err = rt.evalCondition(node, tick)

	case dag.NodeTypeLogic:
		result, err = rt.evalLogic(node, tick)

	case dag.NodeTypeAction:
		result, err = rt.evalAction(node, tick)

	case dag.NodeTypeConstant:
		result, err = rt.evalConstant(node, tick)

	default:
		err = fmt.Errorf("unknown node type %s", node.Type)
	}

	// Cache Result
	rt.nodeCache[id] = NodeResult{Value: result, Err: err}
	return result, err
}

func (rt *Runtime) evalInput(node *dag.Node, tick models.Tick) (float64, error) {
	// Param: field (open, close, high, low, volume)
	field, _ := node.Params["field"].(string)
	switch field {
	case "price", "close", "": // Default
		return tick.Price, nil
	case "volume":
		return tick.Volume, nil
	default:
		return 0, fmt.Errorf("unknown input field: %s", field)
	}
}

func (rt *Runtime) evalCondition(node *dag.Node, tick models.Tick) (bool, error) {
	if len(node.Inputs) < 2 {
		return false, fmt.Errorf("condition needs 2 inputs")
	}

	valA, err := rt.evaluateNode(node.Inputs[0].ID, tick)
	if err != nil {
		return false, err
	}
	valB, err := rt.evaluateNode(node.Inputs[1].ID, tick)
	if err != nil {
		return false, err
	}

	a, ok1 := valA.(float64)
	b, ok2 := valB.(float64)
	if !ok1 || !ok2 {
		return false, fmt.Errorf("condition inputs must be floats")
	}

	op, _ := node.Params["operator"].(string)
	switch op {
	case ">":
		return a > b, nil
	case "<":
		return a < b, nil
	case ">=":
		return a >= b, nil
	case "<=":
		return a <= b, nil
	case "==":
		return a == b, nil
	default:
		return false, fmt.Errorf("unknown operator %s", op)
	}
}

func (rt *Runtime) evalLogic(node *dag.Node, tick models.Tick) (bool, error) {
	if len(node.Inputs) == 0 {
		return false, fmt.Errorf("logic node needs inputs")
	}

	op, _ := node.Params["operator"].(string) // AND, OR

	// Lazy evaluation?
	// For AND, if first is false, return false.
	// For OR, if first is true, return true.

	// First input
	res1, err := rt.evaluateNode(node.Inputs[0].ID, tick)
	if err != nil {
		return false, err
	}
	b1, ok := res1.(bool)
	if !ok {
		return false, fmt.Errorf("logic input must be bool")
	}

	if op == "AND" && !b1 {
		return false, nil
	}
	if op == "OR" && b1 {
		return true, nil
	}

	// If more inputs, iterate
	for i := 1; i < len(node.Inputs); i++ {
		res, err := rt.evaluateNode(node.Inputs[i].ID, tick)
		if err != nil {
			return false, err
		}
		b, ok := res.(bool)
		if !ok {
			return false, fmt.Errorf("logic input must be bool")
		}

		if op == "AND" {
			if !b {
				return false, nil
			}
		} else if op == "OR" {
			if b {
				return true, nil
			}
		}
	}

	// If we got here:
	// AND: all were true -> true
	// OR: all were false -> false
	if op == "AND" {
		return true, nil
	}
	return false, nil
}

func (rt *Runtime) evalAction(node *dag.Node, tick models.Tick) (string, error) {
	// Action takes a boolean input (Trigger)
	if len(node.Inputs) == 0 {
		return "", fmt.Errorf("action needs input")
	}

	res, err := rt.evaluateNode(node.Inputs[0].ID, tick)
	if err != nil {
		return "", err
	}
	trigger, ok := res.(bool)
	if !ok {
		return "", fmt.Errorf("action input must be bool")
	}

	if trigger {
		// Return the side (BUY/SELL)
		side, _ := node.Params["side"].(string)
		return side, nil
	}

	return "", nil
}

func (rt *Runtime) evalConstant(node *dag.Node, tick models.Tick) (float64, error) {
	// Param: value (numeric)
	val, ok := node.Params["value"]
	if !ok {
		return 0, fmt.Errorf("constant node missing value")
	}

	if f, ok := val.(float64); ok {
		return f, nil
	}
	if i, ok := val.(int); ok {
		return float64(i), nil
	}

	return 0, fmt.Errorf("invalid constant value type")
}
