// Copyright © 2024–2026 PageIndex contributors.
// SPDX-License-Identifier: MIT

package pageindex

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/neurondb/pageindex/internal/llm"
	"github.com/neurondb/pageindex/internal/tokenizer"
)

// BuildFromMarkdown processes a Markdown file and returns a Document tree
func (b *Builder) BuildFromMarkdown(path string) (*Document, error) {
	ctx := context.Background()

	// Read markdown file
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read markdown file: %w", err)
	}

	// Extract nodes from markdown
	nodes, lines := extractNodesFromMarkdown(string(content))

	// Extract text content for each node
	nodesWithContent := extractNodeTextContent(nodes, lines)

	// Apply thinning if requested
	if b.config.IfThinning {
		// Update token counts
		nodesWithContent = updateNodeTokenCounts(nodesWithContent, b.config.Model, b.tokenizer)
		// Apply thinning
		nodesWithContent = treeThinning(nodesWithContent, b.config.MinTokenThreshold, b.config.Model, b.tokenizer)
	}

	// Build tree from nodes
	treeStructure := buildTreeFromMarkdownNodes(nodesWithContent)

	// Add node IDs if requested
	if b.config.IfAddNodeID {
		writeNodeIDs(treeStructure, 1)
	}

	// Format structure and add summaries if requested
	if b.config.IfAddNodeSummary {
		if _, err = b.getLLMClient(); err != nil {
			return nil, fmt.Errorf("LLM required for summaries: %w", err)
		}
		// Format structure with text included for summary generation
		formatStructureOrder(treeStructure, []string{"title", "node_id", "summary", "prefix_summary", "text", "line_num", "nodes"})

		// Generate summaries
		err = b.addMarkdownSummaries(ctx, treeStructure)
		if err != nil {
			return nil, fmt.Errorf("failed to add summaries: %w", err)
		}

		// Remove text if not requested, and reformat
		if !b.config.IfAddNodeText {
			removeTextFromNodes(treeStructure)
			formatStructureOrder(treeStructure, []string{"title", "node_id", "summary", "prefix_summary", "line_num", "nodes"})
		} else {
			formatStructureOrder(treeStructure, []string{"title", "node_id", "summary", "prefix_summary", "text", "line_num", "nodes"})
		}
	} else {
		// No summaries, format based on text preference
		if b.config.IfAddNodeText {
			formatStructureOrder(treeStructure, []string{"title", "node_id", "summary", "prefix_summary", "text", "line_num", "nodes"})
		} else {
			formatStructureOrder(treeStructure, []string{"title", "node_id", "summary", "prefix_summary", "line_num", "nodes"})
		}
	}

	// Build document
	title := filepath.Base(path)
	title = strings.TrimSuffix(title, ".md")
	title = strings.TrimSuffix(title, ".markdown")

	doc := &Document{
		DocName:   title,
		Structure: treeStructure,
	}

	// Add document description if requested
	if b.config.IfAddDocDescription {
		if _, err = b.getLLMClient(); err != nil {
			return nil, fmt.Errorf("LLM required for doc description: %w", err)
		}
		desc, err := b.generateDocDescription(ctx, treeStructure)
		if err != nil {
			return nil, fmt.Errorf("failed to generate document description: %w", err)
		}
		doc.DocDescription = desc
	}

	return doc, nil
}

// MarkdownNode represents a node extracted from markdown
type markdownNode struct {
	Title          string
	Level          int
	LineNum        int
	Text           string
	TextTokenCount int
}

// extractNodesFromMarkdown extracts header nodes from markdown content
func extractNodesFromMarkdown(content string) ([]markdownNode, []string) {
	lines := strings.Split(content, "\n")
	var nodes []markdownNode
	headerRegex := regexp.MustCompile(`^(#{1,6})\s+(.+)$`)
	codeBlockRegex := regexp.MustCompile("^```")
	inCodeBlock := false

	for i, line := range lines {
		stripped := strings.TrimSpace(line)

		// Check for code block delimiters
		if codeBlockRegex.MatchString(stripped) {
			inCodeBlock = !inCodeBlock
			continue
		}

		// Skip empty lines or code blocks
		if stripped == "" || inCodeBlock {
			continue
		}

		// Match headers
		matches := headerRegex.FindStringSubmatch(line)
		if matches != nil {
			level := len(matches[1])
			title := strings.TrimSpace(matches[2])
			nodes = append(nodes, markdownNode{
				Title:   title,
				Level:   level,
				LineNum: i + 1,
			})
		}
	}

	return nodes, lines
}

// extractNodeTextContent extracts text content for each node
// This matches Python extract_node_text_content function
func extractNodeTextContent(nodes []markdownNode, lines []string) []markdownNode {
	headerRegexLocal := regexp.MustCompile(`^(#{1,6})`)

	// First pass: validate and set level
	allNodes := make([]markdownNode, 0, len(nodes))
	for _, node := range nodes {
		if node.LineNum > 0 && node.LineNum <= len(lines) {
			lineContent := lines[node.LineNum-1]
			headerMatch := headerRegexLocal.FindStringSubmatch(lineContent)
			if headerMatch == nil {
				// Warning: line doesn't contain valid header
				continue
			}
			// Update level from actual line content
			node.Level = len(headerMatch[1])
			allNodes = append(allNodes, node)
		}
	}

	// Second pass: extract text content
	for i := range allNodes {
		startLine := allNodes[i].LineNum - 1
		endLine := len(lines)
		if i+1 < len(allNodes) {
			endLine = allNodes[i+1].LineNum - 1
		}

		var textLines []string
		for j := startLine; j < endLine && j < len(lines); j++ {
			textLines = append(textLines, lines[j])
		}

		allNodes[i].Text = strings.TrimSpace(strings.Join(textLines, "\n"))
	}

	return allNodes
}

// updateNodeTokenCounts updates token counts for nodes including children
func updateNodeTokenCounts(nodes []markdownNode, model string, tok tokenizer.Tokenizer) []markdownNode {
	result := make([]markdownNode, len(nodes))
	copy(result, nodes)

	// Process from end to beginning
	for i := len(result) - 1; i >= 0; i-- {
		currentNode := result[i]
		currentLevel := currentNode.Level

		// Find all children
		var childrenText strings.Builder
		childrenText.WriteString(currentNode.Text)

		for j := i + 1; j < len(result); j++ {
			if result[j].Level <= currentLevel {
				break
			}
			childrenText.WriteString("\n")
			childrenText.WriteString(result[j].Text)
		}

		// Count tokens
		tokenCount, _ := tok.Count(childrenText.String(), model)
		result[i].TextTokenCount = tokenCount
	}

	return result
}

// treeThinning merges small nodes with their parents
func treeThinning(nodes []markdownNode, minTokens int, model string, tok tokenizer.Tokenizer) []markdownNode {
	result := make([]markdownNode, 0, len(nodes))
	nodesToRemove := make(map[int]bool)

	for i := len(nodes) - 1; i >= 0; i-- {
		if nodesToRemove[i] {
			continue
		}

		currentNode := nodes[i]
		currentLevel := currentNode.Level

		if currentNode.TextTokenCount < minTokens {
			// Find parent
			parentIdx := -1
			for j := i - 1; j >= 0; j-- {
				if nodes[j].Level < currentLevel {
					parentIdx = j
					break
				}
			}

			if parentIdx >= 0 {
				// Merge with parent
				parent := &result[parentIdx]
				if parent.Text != "" && !strings.HasSuffix(parent.Text, "\n") {
					parent.Text += "\n\n"
				}
				parent.Text += currentNode.Text

				// Add children text
				for j := i + 1; j < len(nodes); j++ {
					if nodes[j].Level <= currentLevel {
						break
					}
					if !nodesToRemove[j] {
						parent.Text += "\n\n" + nodes[j].Text
						nodesToRemove[j] = true
					}
				}

				// Recalculate token count
				tokenCount, _ := tok.Count(parent.Text, model)
				parent.TextTokenCount = tokenCount
				nodesToRemove[i] = true
			}
		}
	}

	// Build result excluding removed nodes
	for i, node := range nodes {
		if !nodesToRemove[i] {
			result = append(result, node)
		}
	}

	return result
}

// buildTreeFromMarkdownNodes builds hierarchical tree from flat node list
// This matches the Python build_tree_from_nodes function
func buildTreeFromMarkdownNodes(nodes []markdownNode) []*Node {
	if len(nodes) == 0 {
		return nil
	}

	type nodeWithLevel struct {
		node  *Node
		level int
	}

	var rootNodes []*Node
	stack := []nodeWithLevel{}
	nodeCounter := 1

	for _, mdNode := range nodes {
		currentLevel := mdNode.Level

		treeNode := &Node{
			Title:   mdNode.Title,
			NodeID:  fmt.Sprintf("%04d", nodeCounter),
			Text:    mdNode.Text,
			LineNum: mdNode.LineNum,
			Nodes:   []*Node{},
		}
		nodeCounter++

		// Pop stack until we find parent (parent level < current level)
		for len(stack) > 0 && stack[len(stack)-1].level >= currentLevel {
			stack = stack[:len(stack)-1]
		}

		if len(stack) == 0 {
			// Root node
			rootNodes = append(rootNodes, treeNode)
		} else {
			// Child node
			parent := stack[len(stack)-1].node
			parent.Nodes = append(parent.Nodes, treeNode)
		}

		// Push current node to stack
		stack = append(stack, nodeWithLevel{node: treeNode, level: currentLevel})
	}

	return rootNodes
}

// addMarkdownSummaries adds summaries to markdown nodes concurrently
// This matches Python generate_summaries_for_structure_md function
func (b *Builder) addMarkdownSummaries(ctx context.Context, nodes []*Node) error {
	// Get all nodes as flat list
	allNodes := structureToList(nodes)

	// Generate summaries concurrently
	type summaryResult struct {
		node    *Node
		summary string
		err     error
	}

	results := make(chan summaryResult, len(allNodes))

	// Process all nodes concurrently
	for _, node := range allNodes {
		go func(n *Node) {
			summary, err := b.getNodeSummary(ctx, n, b.config.SummaryTokenThreshold)
			results <- summaryResult{node: n, summary: summary, err: err}
		}(node)
	}

	// Collect results
	for i := 0; i < len(allNodes); i++ {
		result := <-results
		if result.err != nil {
			continue
		}

		// Assign summary based on whether node has children
		// Python: if not node.get('nodes'): node['summary'] else: node['prefix_summary']
		if result.node.Nodes == nil || len(result.node.Nodes) == 0 {
			result.node.Summary = result.summary
		} else {
			result.node.PrefixSummary = result.summary
		}
	}

	return nil
}

// getNodeSummary gets summary for a node, matching Python get_node_summary
func (b *Builder) getNodeSummary(ctx context.Context, node *Node, summaryTokenThreshold int) (string, error) {
	if node.Text == "" {
		return "", nil
	}

	// Count tokens
	tokens, err := b.tokenizer.Count(node.Text, b.config.Model)
	if err != nil {
		return "", err
	}

	// If below threshold, return text directly
	if tokens < summaryTokenThreshold {
		return node.Text, nil
	}

	// Otherwise generate summary
	return b.generateNodeSummaryForMarkdown(ctx, node)
}

// generateNodeSummaryForMarkdown generates a summary for a single node (markdown-specific)
func (b *Builder) generateNodeSummaryForMarkdown(ctx context.Context, node *Node) (string, error) {
	if node.Text == "" {
		return "", nil
	}

	prompt := fmt.Sprintf(`You are given a part of a document, your task is to generate a description of the partial document about what are main points covered in the partial document.

Partial Document Text: %s

Directly return the description, do not include any other text.`, node.Text)

	req := llm.NewCompletionRequest(b.config.Model, prompt)
	resp, err := llm.RetryCompletion(ctx, b.llmClient, req)
	if err != nil {
		return "", err
	}

	return resp.Content, nil
}

// structureToList converts tree structure to flat list
func structureToList(nodes []*Node) []*Node {
	var result []*Node
	for _, node := range nodes {
		result = append(result, node)
		if node.Nodes != nil && len(node.Nodes) > 0 {
			result = append(result, structureToList(node.Nodes)...)
		}
	}
	return result
}

// removeTextFromNodes removes text fields from nodes
func removeTextFromNodes(nodes []*Node) {
	for _, node := range nodes {
		node.Text = ""
		if node.Nodes != nil && len(node.Nodes) > 0 {
			removeTextFromNodes(node.Nodes)
		}
	}
}

// formatStructureOrder formats structure with specified field order
// This matches Python format_structure function
func formatStructureOrder(nodes []*Node, order []string) {
	if len(order) == 0 {
		return
	}

	for _, node := range nodes {
		// Recursively format children
		if node.Nodes != nil && len(node.Nodes) > 0 {
			formatStructureOrder(node.Nodes, order)
			// Remove empty nodes arrays
			if len(node.Nodes) == 0 {
				node.Nodes = nil
			}
		} else {
			// Remove empty nodes field
			node.Nodes = nil
		}

		// Note: In Go, struct field order is determined by struct definition
		// JSON marshaling will use json tags, so field order in struct matters
		// We can't reorder struct fields at runtime, but JSON output will be ordered
		// by the json tags in the Node struct definition
	}
}
