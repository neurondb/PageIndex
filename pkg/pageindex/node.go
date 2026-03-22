// Copyright © 2024–2026 PageIndex contributors.
// SPDX-License-Identifier: MIT

package pageindex

// Node is one node in the document structure tree. It can have child Nodes.
// StartIndex/EndIndex are 1-based page ranges for PDF; LineNum is used for Markdown.
type Node struct {
	Title         string  `json:"title"`
	NodeID        string  `json:"node_id,omitempty"`
	StartIndex    int     `json:"start_index,omitempty"`
	EndIndex      int     `json:"end_index,omitempty"`
	Summary       string  `json:"summary,omitempty"`
	PrefixSummary string  `json:"prefix_summary,omitempty"`
	Text          string  `json:"text,omitempty"`
	LineNum       int     `json:"line_num,omitempty"`
	Nodes         []*Node `json:"nodes,omitempty"`
}
