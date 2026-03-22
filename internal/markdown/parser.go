/*-------------------------------------------------------------------------
 *
 * parser.go
 *    markdown module implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/markdown/parser.go
 *
 *-------------------------------------------------------------------------
 */

package markdown

import (
	"regexp"
	"strings"
)

// MarkdownNode represents a node extracted from markdown
type MarkdownNode struct {
	Title      string
	Level      int
	LineNum    int
	Text       string
	TokenCount int
}

// ExtractNodes extracts header nodes from markdown content
func ExtractNodes(content string) ([]MarkdownNode, []string) {
	lines := strings.Split(content, "\n")
	var nodes []MarkdownNode
	var nodeLines []string

	headerRegex := regexp.MustCompile(`^(#{1,6})\s+(.+)$`)

	for i, line := range lines {
		matches := headerRegex.FindStringSubmatch(line)
		if matches != nil {
			level := len(matches[1])
			title := strings.TrimSpace(matches[2])
			nodes = append(nodes, MarkdownNode{
				Title:   title,
				Level:   level,
				LineNum: i + 1,
			})
		}
		nodeLines = append(nodeLines, line)
	}

	return nodes, nodeLines
}

// ExtractNodeText extracts text content for each node
func ExtractNodeText(nodes []MarkdownNode, lines []string) []MarkdownNode {
	for i := range nodes {
		startLine := nodes[i].LineNum - 1
		endLine := len(lines)
		if i+1 < len(nodes) {
			endLine = nodes[i+1].LineNum - 1
		}

		var textLines []string
		for j := startLine; j < endLine; j++ {
			textLines = append(textLines, lines[j])
		}

		nodes[i].Text = strings.Join(textLines, "\n")
	}

	return nodes
}
