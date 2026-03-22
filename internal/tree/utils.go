/*-------------------------------------------------------------------------
 *
 * utils.go
 *    Utils
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/tree/utils.go
 *
 *-------------------------------------------------------------------------
 */

/*-------------------------------------------------------------------------
 *
 * utils.go
 *    Utility functions
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/tree/utils.go
 *
 *-------------------------------------------------------------------------
 */

package tree

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/neurondb/pageindex/pkg/pageindex"
)

// WriteNodeID assigns sequential node IDs to all nodes in the tree
func WriteNodeID(tree []*pageindex.Node, startID int) int {
	currentID := startID
	for _, node := range tree {
		node.NodeID = formatNodeID(currentID)
		currentID++
		if node.Nodes != nil && len(node.Nodes) > 0 {
			currentID = WriteNodeID(node.Nodes, currentID)
		}
	}
	return currentID
}

func formatNodeID(id int) string {
	// Format as 4-digit zero-padded string (e.g., "0001", "0002")
	idStr := fmt.Sprintf("%d", id)
	if len(idStr) < 4 {
		return strings.Repeat("0", 4-len(idStr)) + idStr
	}
	return idStr
}

// RemoveStructureText removes text fields from all nodes
func RemoveStructureText(tree []*pageindex.Node) {
	for _, node := range tree {
		node.Text = ""
		if node.Nodes != nil && len(node.Nodes) > 0 {
			RemoveStructureText(node.Nodes)
		}
	}
}

// RemoveFields removes specified fields from all nodes
func RemoveFields(tree []*pageindex.Node, fields []string) {
	fieldMap := make(map[string]bool)
	for _, f := range fields {
		fieldMap[f] = true
	}

	for _, node := range tree {
		if fieldMap["text"] {
			node.Text = ""
		}
		if fieldMap["summary"] {
			node.Summary = ""
		}
		if fieldMap["prefix_summary"] {
			node.PrefixSummary = ""
		}
		// Note: We can't remove struct fields in Go, but we can clear their values

		if node.Nodes != nil && len(node.Nodes) > 0 {
			RemoveFields(node.Nodes, fields)
		}
	}
}

// FindByTitle searches for nodes by title pattern
func FindByTitle(tree []*pageindex.Node, pattern string, useRegex bool) []*pageindex.Node {
	var results []*pageindex.Node
	var matcher func(string) bool

	if useRegex {
		re, err := regexp.Compile(pattern)
		if err != nil {
			return results
		}
		matcher = func(s string) bool {
			return re.MatchString(s)
		}
	} else {
		matcher = func(s string) bool {
			return strings.Contains(strings.ToLower(s), strings.ToLower(pattern))
		}
	}

	for _, node := range tree {
		if matcher(node.Title) {
			results = append(results, node)
		}
		if node.Nodes != nil && len(node.Nodes) > 0 {
			results = append(results, FindByTitle(node.Nodes, pattern, useRegex)...)
		}
	}

	return results
}

// PrintTOC formats the tree as a table of contents string
func PrintTOC(tree []*pageindex.Node, indent int) string {
	var sb strings.Builder
	prefix := strings.Repeat("  ", indent)

	for _, node := range tree {
		sb.WriteString(prefix)
		sb.WriteString(node.Title)
		sb.WriteString("\n")
		if node.Nodes != nil && len(node.Nodes) > 0 {
			sb.WriteString(PrintTOC(node.Nodes, indent+1))
		}
	}

	return sb.String()
}
