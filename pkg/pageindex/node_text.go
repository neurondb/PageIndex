/*-------------------------------------------------------------------------
 *
 * node_text.go
 *    Node Text
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    pkg/pageindex/node_text.go
 *
 *-------------------------------------------------------------------------
 */

/*-------------------------------------------------------------------------
 *
 * node_text.go
 *    Node text extraction
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    pkg/pageindex/node_text.go
 *
 *-------------------------------------------------------------------------
 */

package pageindex

import (
	"fmt"

	"github.com/neurondb/pageindex/internal/pdf"
)

// AddNodeText adds text content to nodes from pages
func AddNodeText(nodes []*Node, pages []pdf.Page) {
	for _, node := range nodes {
		if node.StartIndex > 0 && node.EndIndex > 0 {
			var text string
			start := node.StartIndex - 1
			end := node.EndIndex
			if start < 0 {
				start = 0
			}
			if end > len(pages) {
				end = len(pages)
			}
			for i := start; i < end; i++ {
				text += pages[i].Text + "\n"
			}
			node.Text = text
		}

		if node.Nodes != nil && len(node.Nodes) > 0 {
			AddNodeText(node.Nodes, pages)
		}
	}
}

// AddNodeTextWithLabels adds text content with physical index labels
func AddNodeTextWithLabels(nodes []*Node, pages []pdf.Page) {
	for _, node := range nodes {
		if node.StartIndex > 0 && node.EndIndex > 0 {
			var text string
			start := node.StartIndex - 1
			end := node.EndIndex
			if start < 0 {
				start = 0
			}
			if end > len(pages) {
				end = len(pages)
			}
			for i := start; i < end; i++ {
				pageNum := i + 1
				text += fmt.Sprintf("<physical_index_%d>\n%s\n<physical_index_%d>\n\n", pageNum, pages[i].Text, pageNum)
			}
			node.Text = text
		}

		if node.Nodes != nil && len(node.Nodes) > 0 {
			AddNodeTextWithLabels(node.Nodes, pages)
		}
	}
}

// RemoveStructureText removes text field from all nodes
func RemoveStructureText(nodes []*Node) {
	for _, node := range nodes {
		node.Text = ""
		if node.Nodes != nil && len(node.Nodes) > 0 {
			RemoveStructureText(node.Nodes)
		}
	}
}
