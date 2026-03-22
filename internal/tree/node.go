/*-------------------------------------------------------------------------
 *
 * node.go
 *    Node
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/tree/node.go
 *
 *-------------------------------------------------------------------------
 */

/*-------------------------------------------------------------------------
 *
 * node.go
 *    Node data structure and operations
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/tree/node.go
 *
 *-------------------------------------------------------------------------
 */

package tree

import "github.com/neurondb/pageindex/pkg/pageindex"

// GetNodes flattens a tree structure into a list of all nodes
func GetNodes(tree []*pageindex.Node) []*pageindex.Node {
	var nodes []*pageindex.Node
	for _, node := range tree {
		nodes = append(nodes, node)
		if node.Nodes != nil && len(node.Nodes) > 0 {
			nodes = append(nodes, GetNodes(node.Nodes)...)
		}
	}
	return nodes
}

// StructureToList converts a tree structure to a flat list
func StructureToList(structure []*pageindex.Node) []*pageindex.Node {
	var result []*pageindex.Node
	for _, node := range structure {
		result = append(result, node)
		if node.Nodes != nil && len(node.Nodes) > 0 {
			result = append(result, StructureToList(node.Nodes)...)
		}
	}
	return result
}

// GetLeafNodes returns only leaf nodes (nodes without children)
func GetLeafNodes(tree []*pageindex.Node) []*pageindex.Node {
	var leaves []*pageindex.Node
	for _, node := range tree {
		if node.Nodes == nil || len(node.Nodes) == 0 {
			leaves = append(leaves, node)
		} else {
			leaves = append(leaves, GetLeafNodes(node.Nodes)...)
		}
	}
	return leaves
}

// IsLeafNode checks if a node with the given ID is a leaf node
func IsLeafNode(tree []*pageindex.Node, nodeID string) bool {
	for _, node := range tree {
		if node.NodeID == nodeID {
			return node.Nodes == nil || len(node.Nodes) == 0
		}
		if node.Nodes != nil && len(node.Nodes) > 0 {
			if IsLeafNode(node.Nodes, nodeID) {
				return true
			}
		}
	}
	return false
}

// GetNodeByID finds a node by its ID
func GetNodeByID(tree []*pageindex.Node, nodeID string) *pageindex.Node {
	for _, node := range tree {
		if node.NodeID == nodeID {
			return node
		}
		if node.Nodes != nil && len(node.Nodes) > 0 {
			if found := GetNodeByID(node.Nodes, nodeID); found != nil {
				return found
			}
		}
	}
	return nil
}
