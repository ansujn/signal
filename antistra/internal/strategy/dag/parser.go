package dag

import (
	"encoding/json"
	"fmt"
)

// Parse parses a JSON byte slice into a Strategy Graph
func Parse(data []byte) (*Graph, error) {
	var graph Graph
	if err := json.Unmarshal(data, &graph); err != nil {
		return nil, fmt.Errorf("failed to parse strategy DAG: %w", err)
	}

	if err := graph.ResolveLinks(); err != nil {
		return nil, err
	}

	return &graph, nil
}
