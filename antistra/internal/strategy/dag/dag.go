package dag

import "encoding/json"

// NodeType defines the type of a node in the strategy DAG
type NodeType string

const (
	NodeTypeInput     NodeType = "INPUT"     // Market data (OHLCV)
	NodeTypeIndicator NodeType = "INDICATOR" // Technical Indicator (RSI, SMA)
	NodeTypeCondition NodeType = "CONDITION" // Comparison (>, <, ==)
	NodeTypeLogic     NodeType = "LOGIC"     // Boolean Logic (AND, OR)
	NodeTypeAction    NodeType = "ACTION"    // Buy/Sell signal
	NodeTypeConstant  NodeType = "CONSTANT"  // Constant numeric value
)

// DataType defines the type of data a node outputs
type DataType string

const (
	DataTypeFloat   DataType = "FLOAT"
	DataTypeBool    DataType = "BOOL"
	DataTypeSignal  DataType = "SIGNAL"
	DataTypeUnknown DataType = "UNKNOWN"
)

// NodeRequest represents the structure for creating or updating a node, typically from an API request.
type NodeRequest struct {
	ID        string                 `json:"id"`
	Type      NodeType               `json:"type"`
	Params    map[string]interface{} `json:"params"`
	Inputs    []string               `json:"inputs"`              // IDs of input nodes
	Timeframe string                 `json:"timeframe,omitempty"` // e.g., "1m", "5m", "1h"
}

// Node represents a single unit of computation in the strategy
type Node struct {
	ID        string                 `json:"id"`
	Type      NodeType               `json:"type"`
	Params    map[string]interface{} `json:"params"`              // Configuration (e.g. Period=14, Threshold=30)
	Inputs    []*Node                `json:"-"`                   // Resolved pointers to parent nodes
	InputIDs  []string               `json:"inputs"`              // For serialization/deserialization of parent node IDs
	Timeframe string                 `json:"timeframe,omitempty"` // e.g., "1m", "5m", "1h"
}

// Graph represents the full strategy DAG
type Graph struct {
	Nodes map[string]*Node `json:"nodes"`
	Root  string           `json:"root"` // ID of the final action node (optional, but useful for traversal)
}

// UnmarshalJSON custom unmarshaler to handle list-to-map conversion if needed,
// but for now assuming the standard format matches.
// We might receive a list of nodes from FE, so let's handle that.
type rawGraph struct {
	Nodes []*Node `json:"nodes"`
}

func (g *Graph) UnmarshalJSON(data []byte) error {
	// First, try to unmarshal into a structure where Nodes is a map (standard DB format)
	// We use a local type to avoid infinite recursion
	type graphMap struct {
		Nodes map[string]*Node `json:"nodes"`
		Root  string           `json:"root"`
	}
	var rawMap graphMap
	if err := json.Unmarshal(data, &rawMap); err == nil && rawMap.Nodes != nil {
		g.Nodes = rawMap.Nodes
		g.Root = rawMap.Root
		return nil
	}

	// If that failed or was empty, try array format (Frontend might send this)
	type graphList struct {
		Nodes []*Node `json:"nodes"`
		Root  string  `json:"root"`
	}
	var rawList graphList
	if err := json.Unmarshal(data, &rawList); err != nil {
		return err // Return error if both fail
	}

	g.Nodes = make(map[string]*Node)
	for _, n := range rawList.Nodes {
		g.Nodes[n.ID] = n
	}
	g.Root = rawList.Root

	return nil
}

// ResolveLinks resolves InputIDs to actual Node pointers
func (g *Graph) ResolveLinks() error {
	for _, n := range g.Nodes {
		n.Inputs = make([]*Node, 0, len(n.InputIDs))
		for _, inputID := range n.InputIDs {
			if inputNode, exists := g.Nodes[inputID]; exists {
				n.Inputs = append(n.Inputs, inputNode)
			} else {
				// We don't error here validation usually handles missing nodes,
				// but for runtime safety we might want to warn or just leave it.
				// Validation will catch it.
			}
		}
	}
	return nil
}
