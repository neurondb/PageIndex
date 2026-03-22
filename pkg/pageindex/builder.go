/*-------------------------------------------------------------------------
 *
 * builder.go
 *    Document builder for processing PDF and Markdown files into hierarchical trees
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    pkg/pageindex/builder.go
 *
 *-------------------------------------------------------------------------
 */

package pageindex

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/neurondb/pageindex/internal/config"
	"github.com/neurondb/pageindex/internal/llm"
	"github.com/neurondb/pageindex/internal/pdf"
	"github.com/neurondb/pageindex/internal/toc"
	"github.com/neurondb/pageindex/internal/tokenizer"
)

// Builder builds documents from PDF or Markdown
type Builder struct {
	config       *config.Options
	pdfParser    pdf.Parser
	llmClient    llm.Client
	tokenizer    tokenizer.Tokenizer
	tocProcessor toc.Processor
}

// NewBuilder creates a new document builder. The LLM client is created lazily
// when needed (PDF processing or markdown with summaries/description), so
// Markdown without summaries works without an API key.
func NewBuilder(cfg *config.Options) (*Builder, error) {
	parser, err := pdf.NewParser(cfg.PDFParser)
	if err != nil {
		return nil, fmt.Errorf("failed to create PDF parser: %w", err)
	}

	tok := tokenizer.NewTokenizer()
	tocProc := toc.NewProcessor()

	return &Builder{
		config:       cfg,
		pdfParser:    parser,
		llmClient:    nil, // created on first use via getLLMClient()
		tokenizer:    tok,
		tocProcessor: tocProc,
	}, nil
}

// getLLMClient returns the LLM client, creating it on first use. Call this only
// when an LLM is required (PDF, or markdown with summaries/doc description).
func (b *Builder) getLLMClient() (llm.Client, error) {
	if b.llmClient != nil {
		return b.llmClient, nil
	}
	client, err := llm.NewClient(b.config.Model)
	if err != nil {
		return nil, fmt.Errorf("failed to create LLM client: %w", err)
	}
	b.llmClient = client
	return client, nil
}

// BuildFromPDF processes a PDF and returns a Document tree
func (b *Builder) BuildFromPDF(path string) (*Document, error) {
	ctx := context.Background()

	client, err := b.getLLMClient()
	if err != nil {
		return nil, err
	}

	// Extract title
	title, err := b.pdfParser.GetTitle(path)
	if err != nil {
		// Fallback to filename
		title = filepath.Base(path)
		title = strings.TrimSuffix(title, ".pdf")
		title = strings.TrimSuffix(title, ".PDF")
	}

	// Parse PDF to get pages
	pages, err := b.pdfParser.Parse(path)
	if err != nil {
		return nil, fmt.Errorf("failed to parse PDF: %w", err)
	}

	// Count tokens for each page
	pagesWithTokens := pdf.GetPageTokens(pages, b.config.Model, b.tokenizer)

	// Use tree parser for complete processing flow
	treeParserConfig := &Config{
		Model:               b.config.Model,
		TOCCheckPageNum:     b.config.TOCCheckPageNum,
		MaxPageNumEachNode:  b.config.MaxPageNumEachNode,
		MaxTokenNumEachNode: b.config.MaxTokenNumEachNode,
	}

	treeParser := NewTreeParser(treeParserConfig, pagesWithTokens, client, b.tokenizer)
	structure, err := treeParser.Parse(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to parse tree: %w", err)
	}

	// Add node IDs if requested
	if b.config.IfAddNodeID {
		writeNodeIDs(structure, 1)
	}

	// Add node text if requested
	if b.config.IfAddNodeText {
		AddNodeText(structure, pagesWithTokens)
	}

	// Add summaries if requested
	if b.config.IfAddNodeSummary {
		// Add text temporarily if not already added
		if !b.config.IfAddNodeText {
			AddNodeText(structure, pagesWithTokens)
		}
		err = GenerateSummariesForStructure(ctx, structure, b.config.Model, client)
		if err != nil {
			return nil, fmt.Errorf("failed to add summaries: %w", err)
		}
		// Remove text if it wasn't requested
		if !b.config.IfAddNodeText {
			RemoveStructureText(structure)
		}
	}

	// Build document
	doc := &Document{
		DocName:   title,
		Structure: structure,
	}

	// Add document description if requested
	if b.config.IfAddDocDescription {
		cleanStructure := CreateCleanStructureForDescription(structure)
		desc, err := GenerateDocDescription(ctx, cleanStructure, b.config.Model, client)
		if err != nil {
			return nil, fmt.Errorf("failed to generate document description: %w", err)
		}
		doc.DocDescription = desc
	}

	return doc, nil
}

// buildFromNoTOC builds structure when no TOC is found
func (b *Builder) buildFromNoTOC(ctx context.Context, pages []pdf.Page) ([]*Node, error) {
	// Group pages by token limits
	groups := b.groupPagesByTokens(pages)

	// Generate structure from each group
	var allNodes []*Node
	for i, group := range groups {
		nodes, err := b.generateStructureFromText(ctx, group, i == 0)
		if err != nil {
			return nil, err
		}
		if i == 0 {
			allNodes = nodes
		} else {
			// Continue structure from previous
			allNodes = append(allNodes, nodes...)
		}
	}

	return allNodes, nil
}

// groupPagesByTokens groups pages respecting token limits
func (b *Builder) groupPagesByTokens(pages []pdf.Page) [][]pdf.Page {
	var groups [][]pdf.Page
	var currentGroup []pdf.Page
	currentTokens := 0

	for _, page := range pages {
		if currentTokens+page.TokenCount > b.config.MaxTokenNumEachNode && len(currentGroup) > 0 {
			groups = append(groups, currentGroup)
			currentGroup = []pdf.Page{page}
			currentTokens = page.TokenCount
		} else {
			currentGroup = append(currentGroup, page)
			currentTokens += page.TokenCount
		}
	}

	if len(currentGroup) > 0 {
		groups = append(groups, currentGroup)
	}

	return groups
}

// generateStructureFromText generates tree structure from text using LLM
func (b *Builder) generateStructureFromText(ctx context.Context, pages []pdf.Page, isFirst bool) ([]*Node, error) {
	// Build text with physical index tags
	var text strings.Builder
	for i, page := range pages {
		text.WriteString(fmt.Sprintf("<physical_index_%d>\n", i+1))
		text.WriteString(page.Text)
		text.WriteString(fmt.Sprintf("\n<physical_index_%d>\n\n", i+1))
	}

	var prompt string
	if isFirst {
		prompt = fmt.Sprintf(`
You are an expert in extracting hierarchical tree structure, your task is to generate the tree structure of the document.

The structure variable is the numeric system which represents the index of the hierarchy section in the table of contents. For example, the first section has structure index 1, the first subsection has structure index 1.1, the second subsection has structure index 1.2, etc.

For the title, you need to extract the original title from the text, only fix the space inconsistency.

The provided text contains tags like <physical_index_X> and <physical_index_X> to indicate the start and end of page X.

For the physical_index, you need to extract the physical index of the start of the section from the text. Keep the <physical_index_X> format.

The response should be in the following format. 
[
    {
        "structure": <structure index, "x.x.x"> (string),
        "title": <title of the section, keep the original title>,
        "physical_index": "<physical_index_X>" (keep the format)
    },
]

Directly return the final JSON structure. Do not output anything else.

Given text:
%s`, text.String())
	} else {
		// Continuation prompt would go here
		prompt = fmt.Sprintf(`
Continue the tree structure from the previous part. The response should be in the same JSON format as before.

Given text:
%s`, text.String())
	}

	req := llm.NewCompletionRequest(b.config.Model, prompt)
	resp, err := llm.RetryCompletion(ctx, b.llmClient, req)
	if err != nil {
		return nil, err
	}

	// Parse JSON response
	jsonStr := extractJSON(resp.Content)
	var items []struct {
		Structure     string `json:"structure"`
		Title         string `json:"title"`
		PhysicalIndex string `json:"physical_index"`
	}

	if err := json.Unmarshal([]byte(jsonStr), &items); err != nil {
		return nil, fmt.Errorf("failed to parse structure JSON: %w", err)
	}

	// Convert to nodes
	nodes := make([]*Node, len(items))
	for i, item := range items {
		// Parse physical index
		physIdx := parsePhysicalIndex(item.PhysicalIndex)
		nodes[i] = &Node{
			Title:      item.Title,
			StartIndex: physIdx,
			EndIndex:   physIdx, // Will be updated later
		}
	}

	return nodes, nil
}

// buildFromTOC builds a tree structure from TOC items
func (b *Builder) buildFromTOC(ctx context.Context, items []toc.TOCItem, pages []pdf.Page) ([]*Node, error) {
	// Convert TOC items to nodes
	nodes := make([]*Node, 0, len(items))

	for i, item := range items {
		node := &Node{
			Title:      item.Title,
			StartIndex: 0,
			EndIndex:   0,
		}

		// Set physical index if available
		if item.PhysicalIndex != nil {
			node.StartIndex = *item.PhysicalIndex
		}

		// Set end index to next item's start index, or last page
		if i+1 < len(items) && items[i+1].PhysicalIndex != nil {
			node.EndIndex = *items[i+1].PhysicalIndex - 1
		} else {
			node.EndIndex = len(pages)
		}

		nodes = append(nodes, node)
	}

	// Build hierarchical tree from flat list
	return b.buildHierarchicalTree(nodes), nil
}

// buildHierarchicalTree converts flat list to hierarchical tree
func (b *Builder) buildHierarchicalTree(nodes []*Node) []*Node {
	if len(nodes) == 0 {
		return nil
	}

	// For now, return flat structure
	// Full implementation would parse structure strings to build hierarchy
	return nodes
}

// addNodeText adds text content to nodes from pages
func (b *Builder) addNodeText(nodes []*Node, pages []pdf.Page) {
	for _, node := range nodes {
		if node.StartIndex > 0 && node.EndIndex > 0 {
			var text strings.Builder
			start := node.StartIndex - 1
			end := node.EndIndex
			if start < 0 {
				start = 0
			}
			if end > len(pages) {
				end = len(pages)
			}
			for i := start; i < end; i++ {
				text.WriteString(pages[i].Text)
				text.WriteString("\n")
			}
			node.Text = text.String()
		}

		if node.Nodes != nil && len(node.Nodes) > 0 {
			b.addNodeText(node.Nodes, pages)
		}
	}
}

// writeNodeIDs assigns sequential node IDs
func writeNodeIDs(nodes []*Node, startID int) int {
	currentID := startID
	for _, node := range nodes {
		node.NodeID = fmt.Sprintf("%04d", currentID)
		currentID++
		if node.Nodes != nil && len(node.Nodes) > 0 {
			currentID = writeNodeIDs(node.Nodes, currentID)
		}
	}
	return currentID
}

// addSummaries adds summaries to nodes
func (b *Builder) addSummaries(ctx context.Context, nodes []*Node) error {
	// TODO: Implement concurrent summary generation
	for _, node := range nodes {
		if node.Text != "" {
			tokens, err := b.tokenizer.Count(node.Text, b.config.Model)
			if err != nil {
				continue
			}

			if tokens < b.config.SummaryTokenThreshold {
				node.Summary = node.Text
			} else {
				summary, err := b.generateNodeSummary(ctx, node)
				if err != nil {
					continue
				}
				if len(node.Nodes) > 0 {
					node.PrefixSummary = summary
				} else {
					node.Summary = summary
				}
			}
		}

		if node.Nodes != nil && len(node.Nodes) > 0 {
			if err := b.addSummaries(ctx, node.Nodes); err != nil {
				return err
			}
		}
	}
	return nil
}

// generateNodeSummary generates a summary for a node
func (b *Builder) generateNodeSummary(ctx context.Context, node *Node) (string, error) {
	prompt := fmt.Sprintf(`You are given a part of a document, your task is to generate a description of the partial document about what are main points covered in the partial document.

Partial Document Text: %s

Directly return the description, do not include any other text.`, node.Text)

	req := llm.NewCompletionRequest(b.config.Model, prompt)
	resp, err := llm.RetryCompletion(ctx, b.llmClient, req)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(resp.Content), nil
}

// generateDocDescription generates a document description
func (b *Builder) generateDocDescription(ctx context.Context, structure []*Node) (string, error) {
	// Create clean structure for description
	cleanStruct := createCleanStructureForDescription(structure)
	structJSON, err := json.Marshal(cleanStruct)
	if err != nil {
		return "", err
	}

	prompt := fmt.Sprintf(`Your are an expert in generating descriptions for a document.
You are given a structure of a document. Your task is to generate a one-sentence description for the document, which makes it easy to distinguish the document from other documents.

Document Structure: %s

Directly return the description, do not include any other text.`, string(structJSON))

	req := llm.NewCompletionRequest(b.config.Model, prompt)
	resp, err := llm.RetryCompletion(ctx, b.llmClient, req)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(resp.Content), nil
}

// Helper functions
func extractJSON(content string) string {
	startIdx := strings.Index(content, "```json")
	if startIdx != -1 {
		startIdx += 7
		content = content[startIdx:]
	}

	endIdx := strings.LastIndex(content, "```")
	if endIdx != -1 {
		content = content[:endIdx]
	}

	content = strings.ReplaceAll(content, "None", "null")
	content = strings.ReplaceAll(content, "\n", " ")
	content = strings.TrimSpace(content)

	return content
}

func parsePhysicalIndex(physIdx string) int {
	// Parse "<physical_index_X>" format
	physIdx = strings.TrimPrefix(physIdx, "<physical_index_")
	physIdx = strings.TrimSuffix(physIdx, ">")
	physIdx = strings.TrimSpace(physIdx)

	var result int
	fmt.Sscanf(physIdx, "%d", &result)
	return result
}

func createCleanStructureForDescription(nodes []*Node) []map[string]interface{} {
	result := make([]map[string]interface{}, len(nodes))
	for i, node := range nodes {
		clean := map[string]interface{}{
			"title": node.Title,
		}
		if node.NodeID != "" {
			clean["node_id"] = node.NodeID
		}
		if node.Summary != "" {
			clean["summary"] = node.Summary
		}
		if node.PrefixSummary != "" {
			clean["prefix_summary"] = node.PrefixSummary
		}
		if node.Nodes != nil && len(node.Nodes) > 0 {
			clean["nodes"] = createCleanStructureForDescription(node.Nodes)
		}
		result[i] = clean
	}
	return result
}
