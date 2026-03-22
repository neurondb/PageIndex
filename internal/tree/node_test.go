/*-------------------------------------------------------------------------
 *
 * node_test.go
 *    Node Test
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/tree/node_test.go
 *
 *-------------------------------------------------------------------------
 */

/*-------------------------------------------------------------------------
 *
 * node_test.go
 *    Node unit tests
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/tree/node_test.go
 *
 *-------------------------------------------------------------------------
 */

package tree

import (
	"testing"

	"github.com/neurondb/pageindex/pkg/pageindex"
)

func TestGetNodes(t *testing.T) {
	tree := []*pageindex.Node{
		{
			Title: "Root 1",
			Nodes: []*pageindex.Node{
				{Title: "Child 1"},
				{Title: "Child 2"},
			},
		},
		{Title: "Root 2"},
	}

	nodes := GetNodes(tree)
	if len(nodes) != 4 {
		t.Errorf("GetNodes() returned %d nodes, want 4", len(nodes))
	}
}

func TestGetLeafNodes(t *testing.T) {
	tree := []*pageindex.Node{
		{
			Title: "Root",
			Nodes: []*pageindex.Node{
				{Title: "Leaf 1"},
				{Title: "Leaf 2"},
			},
		},
	}

	leaves := GetLeafNodes(tree)
	if len(leaves) != 2 {
		t.Errorf("GetLeafNodes() returned %d leaves, want 2", len(leaves))
	}
}

func TestGetNodeByID(t *testing.T) {
	tree := []*pageindex.Node{
		{
			Title:  "Root",
			NodeID: "0001",
			Nodes: []*pageindex.Node{
				{Title: "Child", NodeID: "0002"},
			},
		},
	}

	tests := []struct {
		name   string
		nodeID string
		want   string
	}{
		{"find root", "0001", "Root"},
		{"find child", "0002", "Child"},
		{"not found", "9999", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := GetNodeByID(tree, tt.nodeID)
			if tt.want == "" {
				if node != nil {
					t.Errorf("GetNodeByID() = %v, want nil", node)
				}
			} else {
				if node == nil || node.Title != tt.want {
					t.Errorf("GetNodeByID() = %v, want title %s", node, tt.want)
				}
			}
		})
	}
}
