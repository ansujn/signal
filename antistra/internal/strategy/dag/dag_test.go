package dag_test

import (
	"testing"

	"antistra/internal/strategy/dag"
)

func TestGraphParsing(t *testing.T) {
	jsonBody := []byte(`{
		"nodes": [
			{ "id": "1", "type": "INPUT", "params": {"symbol": "BTC"} },
			{ "id": "2", "type": "INDICATOR", "params": {"period": 14}, "inputs": ["1"] },
			{ "id": "3", "type": "ACTION", "inputs": ["2"] }
		]
	}`)

	g, err := dag.Parse(jsonBody)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(g.Nodes) != 3 {
		t.Errorf("Expected 3 nodes, got %d", len(g.Nodes))
	}

	node2, ok := g.Nodes["2"]
	if !ok {
		t.Fatal("Node 2 missing")
	}
	if len(node2.Inputs) != 1 || node2.Inputs[0].ID != "1" {
		t.Errorf("Node 2 inputs mismatch: %v", node2.Inputs)
	}
}

func TestValidation_Cycle(t *testing.T) {
	// 1 -> 2 -> 1 (Cycle)
	g := &dag.Graph{
		Nodes: map[string]*dag.Node{
			"1": {ID: "1", Type: dag.NodeTypeInput, InputIDs: []string{"2"}},
			"2": {ID: "2", Type: dag.NodeTypeIndicator, InputIDs: []string{"1"}},
			"3": {ID: "3", Type: dag.NodeTypeAction, InputIDs: []string{"2"}},
		},
	}
	g.ResolveLinks()

	err := dag.Validate(g)
	if err == nil {
		t.Error("Expected error for cycle, got nil")
	}
}

func TestValidation_MissingRef(t *testing.T) {
	g := &dag.Graph{
		Nodes: map[string]*dag.Node{
			"2": {ID: "2", Type: dag.NodeTypeAction, InputIDs: []string{"1"}}, // 1 is missing
		},
	}
	g.ResolveLinks()

	err := dag.Validate(g)
	if err == nil {
		t.Error("Expected error for missing ref, got nil")
	}
}

func TestValidation_Valid(t *testing.T) {
	g := &dag.Graph{
		Nodes: map[string]*dag.Node{
			"1": {ID: "1", Type: dag.NodeTypeInput},
			"2": {ID: "2", Type: dag.NodeTypeIndicator, InputIDs: []string{"1"}},
			"3": {ID: "3", Type: dag.NodeTypeAction, InputIDs: []string{"2"}},
		},
	}
	g.ResolveLinks()

	err := dag.Validate(g)
	if err != nil {
		t.Errorf("Expected valid graph, got error: %v", err)
	}
}
