package dag

import (
	"errors"
	"fmt"
)

var (
	ErrCycleDetected = errors.New("cycle detected in DAG")
	ErrNodeNotFound  = errors.New("referenced node not found")
	ErrInvalidRef    = errors.New("invalid node reference")
	ErrOrphanNode    = errors.New("orphan node detected (not connected to output)")
	ErrMissingAction = errors.New("graph must have at least one ACTION node")
)

// Validate checks the structural and logical integrity of the DAG
func Validate(g *Graph) error {
	if len(g.Nodes) == 0 {
		return errors.New("empty graph")
	}

	// 1. Check for basic integrity (all inputs exist)
	if err := validateReferences(g); err != nil {
		return err
	}

	// 2. Check for cycles
	if err := detectCycles(g); err != nil {
		return err
	}

	// 3. Check types (simplified for now)
	// TODO: meaningful type checking requires knowing the output type of every node.

	// 4. Ensure at least one ACTION node exists
	hasAction := false
	for _, n := range g.Nodes {
		if n.Type == NodeTypeAction {
			hasAction = true
			break
		}
	}
	if !hasAction {
		return ErrMissingAction
	}

	return nil
}

func validateReferences(g *Graph) error {
	// Build map for quick lookup
	nodeMap := make(map[string]bool)
	for _, n := range g.Nodes {
		nodeMap[n.ID] = true
	}

	for _, node := range g.Nodes {
		for _, inputID := range node.InputIDs {
			if !nodeMap[inputID] {
				return fmt.Errorf("%w: node %s references missing node %s", ErrNodeNotFound, node.ID, inputID)
			}
			// Self-reference check
			if inputID == node.ID {
				return fmt.Errorf("%w: node %s references itself", ErrCycleDetected, node.ID)
			}
		}
	}
	return nil
}

func detectCycles(g *Graph) error {
	visited := make(map[string]bool)
	recursionStack := make(map[string]bool)

	var visit func(n *Node) error
	visit = func(n *Node) error {
		visited[n.ID] = true
		recursionStack[n.ID] = true

		for _, inputNode := range n.Inputs {
			if !visited[inputNode.ID] {
				if err := visit(inputNode); err != nil {
					return err
				}
			} else if recursionStack[inputNode.ID] {
				return fmt.Errorf("%w: %s -> %s", ErrCycleDetected, n.ID, inputNode.ID)
			}
		}

		recursionStack[n.ID] = false
		return nil
	}

	// Iterate all nodes
	for _, node := range g.Nodes {
		if !visited[node.ID] {
			if err := visit(node); err != nil {
				return err
			}
		}
	}

	return nil
}
