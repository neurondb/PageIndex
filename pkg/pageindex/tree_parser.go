/*-------------------------------------------------------------------------
 *
 * tree_parser.go
 *    Tree Parser
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    pkg/pageindex/tree_parser.go
 *
 *-------------------------------------------------------------------------
 */

/*-------------------------------------------------------------------------
 *
 * tree_parser.go
 *    Tree parsing logic
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    pkg/pageindex/tree_parser.go
 *
 *-------------------------------------------------------------------------
 */

package pageindex

import (
	"context"
	"fmt"

	"github.com/neurondb/pageindex/internal/llm"
	"github.com/neurondb/pageindex/internal/pdf"
	"github.com/neurondb/pageindex/internal/toc"
	"github.com/neurondb/pageindex/internal/tokenizer"
)

// TreeParser orchestrates the complete tree building process
type TreeParser struct {
	config    *Config
	pages     []pdf.Page
	llmClient llm.Client
	tokenizer tokenizer.Tokenizer
}

// NewTreeParser creates a new tree parser
func NewTreeParser(config *Config, pages []pdf.Page, llmClient llm.Client, tokenizer tokenizer.Tokenizer) *TreeParser {
	return &TreeParser{
		config:    config,
		pages:     pages,
		llmClient: llmClient,
		tokenizer: tokenizer,
	}
}

// Parse builds the complete document tree
func (tp *TreeParser) Parse(ctx context.Context) ([]*Node, error) {
	// Check for TOC
	checkOpts := &toc.CheckTOCOptions{
		Model:           tp.config.Model,
		TOCCheckPageNum: tp.config.TOCCheckPageNum,
	}

	checkResult, err := toc.CheckTOC(ctx, tp.pages, checkOpts, tp.llmClient, tp.tokenizer)
	if err != nil {
		return nil, fmt.Errorf("failed to check TOC: %w", err)
	}

	var tocItems []toc.TOCItem

	if checkResult.TOCContent != "" && checkResult.PageIndexGivenInTOC {
		// Process TOC with page numbers
		metaProc := toc.NewMetaProcessor(tp.llmClient, tp.tokenizer)
		processOpts := &toc.ProcessOptions{
			Model:               tp.config.Model,
			TOCCheckPageNum:     tp.config.TOCCheckPageNum,
			MaxPageNumEachNode:  tp.config.MaxPageNumEachNode,
			MaxTokenNumEachNode: tp.config.MaxTokenNumEachNode,
		}

		tocItems, err = metaProc.Process(ctx, tp.pages, "process_toc_with_page_numbers",
			checkResult.TOCContent, checkResult.TOCPageList, 1, processOpts)
		if err != nil {
			return nil, fmt.Errorf("failed to process TOC with page numbers: %w", err)
		}
	} else {
		// Process without TOC
		metaProc := toc.NewMetaProcessor(tp.llmClient, tp.tokenizer)
		processOpts := &toc.ProcessOptions{
			Model:               tp.config.Model,
			TOCCheckPageNum:     tp.config.TOCCheckPageNum,
			MaxPageNumEachNode:  tp.config.MaxPageNumEachNode,
			MaxTokenNumEachNode: tp.config.MaxTokenNumEachNode,
		}

		tocItems, err = metaProc.Process(ctx, tp.pages, "process_no_toc", "", nil, 1, processOpts)
		if err != nil {
			return nil, fmt.Errorf("failed to process without TOC: %w", err)
		}
	}

	// Add preface if needed
	tocItems = addPrefaceToTOCItems(tocItems)

	// Check title appearance in start concurrently
	tocItems, err = toc.CheckTitleAppearanceInStartConcurrent(ctx, tocItems, tp.pages, tp.config.Model, tp.llmClient)
	if err != nil {
		return nil, fmt.Errorf("failed to check title appearance: %w", err)
	}

	// Filter valid items
	validItems := make([]toc.TOCItem, 0, len(tocItems))
	for _, item := range tocItems {
		if item.PhysicalIndex != nil {
			validItems = append(validItems, item)
		}
	}

	// Post-process to build tree
	postItems := convertTOCItemsToPostProcessingItems(validItems)
	treeNodes := PostProcessTree(postItems, len(tp.pages))

	// Process large nodes recursively
	for _, node := range treeNodes {
		err = tp.processLargeNodeRecursively(ctx, node)
		if err != nil {
			return nil, fmt.Errorf("failed to process large node: %w", err)
		}
	}

	return treeNodes, nil
}

// processLargeNodeRecursively processes large nodes by splitting them
func (tp *TreeParser) processLargeNodeRecursively(ctx context.Context, node *Node) error {
	if node.StartIndex == 0 || node.EndIndex == 0 {
		return nil
	}

	// Calculate token count for this node
	nodePages := tp.pages[node.StartIndex-1 : node.EndIndex]
	tokenNum := 0
	for _, page := range nodePages {
		tokenNum += page.TokenCount
	}

	// Check if node is too large
	if (node.EndIndex-node.StartIndex > tp.config.MaxPageNumEachNode) &&
		(tokenNum >= tp.config.MaxTokenNumEachNode) {

		// Process this node as a sub-document
		metaProc := toc.NewMetaProcessor(tp.llmClient, tp.tokenizer)
		processOpts := &toc.ProcessOptions{
			Model:               tp.config.Model,
			TOCCheckPageNum:     tp.config.TOCCheckPageNum,
			MaxPageNumEachNode:  tp.config.MaxPageNumEachNode,
			MaxTokenNumEachNode: tp.config.MaxTokenNumEachNode,
		}

		nodeTOCItems, err := metaProc.Process(ctx, nodePages, "process_no_toc", "", nil, node.StartIndex, processOpts)
		if err != nil {
			return fmt.Errorf("failed to process large node: %w", err)
		}

		// Check title appearance
		nodeTOCItems, err = toc.CheckTitleAppearanceInStartConcurrent(ctx, nodeTOCItems, tp.pages, tp.config.Model, tp.llmClient)
		if err != nil {
			return fmt.Errorf("failed to check title appearance in node: %w", err)
		}

		// Filter valid items
		validNodeItems := make([]toc.TOCItem, 0, len(nodeTOCItems))
		for _, item := range nodeTOCItems {
			if item.PhysicalIndex != nil {
				validNodeItems = append(validNodeItems, item)
			}
		}

		// Check if first item matches current node title
		if len(validNodeItems) > 0 && validNodeItems[0].Title == node.Title {
			// Skip first item and use rest as children
			if len(validNodeItems) > 1 {
				postItems := convertTOCItemsToPostProcessingItems(validNodeItems[1:])
				node.Nodes = PostProcessTree(postItems, node.EndIndex)
				if len(node.Nodes) > 0 {
					node.EndIndex = node.Nodes[0].StartIndex
				}
			}
		} else {
			// Use all items as children
			postItems := convertTOCItemsToPostProcessingItems(validNodeItems)
			node.Nodes = PostProcessTree(postItems, node.EndIndex)
			if len(node.Nodes) > 0 {
				node.EndIndex = node.Nodes[0].StartIndex
			}
		}
	}

	// Process children recursively
	for _, child := range node.Nodes {
		err := tp.processLargeNodeRecursively(ctx, child)
		if err != nil {
			return err
		}
	}

	return nil
}

// Helper functions

func addPrefaceToTOCItems(items []toc.TOCItem) []toc.TOCItem {
	if len(items) == 0 {
		return items
	}

	firstItem := items[0]
	if firstItem.PhysicalIndex != nil && *firstItem.PhysicalIndex > 1 {
		prefaceIdx := 1
		preface := toc.TOCItem{
			Structure:     "0",
			Title:         "Preface",
			PhysicalIndex: &prefaceIdx,
		}
		return append([]toc.TOCItem{preface}, items...)
	}

	return items
}

func convertTOCItemsToPostProcessingItems(items []toc.TOCItem) []PostProcessingItem {
	result := make([]PostProcessingItem, 0, len(items))
	for i, item := range items {
		postItem := PostProcessingItem{
			Structure:     item.Structure,
			Title:         item.Title,
			PhysicalIndex: item.PhysicalIndex,
			AppearStart:   item.AppearStart,
			ListIndex:     i,
		}
		result = append(result, postItem)
	}
	return result
}

// PostProcessTree converts flat TOC items to hierarchical tree (wrapper for tree.PostProcess)
func PostProcessTree(items []PostProcessingItem, endPhysicalIndex int) []*Node {
	// Import tree package functionality here to avoid cycle
	// For now, implement inline
	return postProcessTreeInternal(items, endPhysicalIndex)
}

// postProcessTreeInternal implements the post-processing logic
func postProcessTreeInternal(items []PostProcessingItem, endPhysicalIndex int) []*Node {
	// First convert physical_index to start_index
	for i := range items {
		items[i].StartIndex = items[i].PhysicalIndex
		if i < len(items)-1 {
			if items[i+1].AppearStart == "yes" {
				nextIdx := items[i+1].PhysicalIndex
				if nextIdx != nil {
					endIdx := *nextIdx - 1
					items[i].EndIndex = &endIdx
				} else {
					items[i].EndIndex = items[i].PhysicalIndex
				}
			} else {
				items[i].EndIndex = items[i+1].PhysicalIndex
			}
		} else {
			items[i].EndIndex = &endPhysicalIndex
		}
	}

	// Convert to tree
	tree := listToTreeInternal(items)

	if len(tree) != 0 {
		return tree
	}

	// If tree conversion failed, return flat structure
	nodes := make([]*Node, 0, len(items))
	for _, item := range items {
		node := &Node{
			Title: item.Title,
		}
		if item.StartIndex != nil {
			node.StartIndex = *item.StartIndex
		}
		if item.EndIndex != nil {
			node.EndIndex = *item.EndIndex
		}
		nodes = append(nodes, node)
	}

	return nodes
}

// listToTreeInternal converts flat list with structure strings to hierarchical tree
func listToTreeInternal(items []PostProcessingItem) []*Node {
	getParentStructure := func(structure string) string {
		if structure == "" {
			return ""
		}
		parts := splitStructure(structure)
		if len(parts) <= 1 {
			return ""
		}
		return joinStructure(parts[:len(parts)-1])
	}

	nodes := make(map[string]*Node)
	rootNodes := []*Node{}

	for _, item := range items {
		node := &Node{
			Title: item.Title,
		}
		if item.StartIndex != nil {
			node.StartIndex = *item.StartIndex
		}
		if item.EndIndex != nil {
			node.EndIndex = *item.EndIndex
		}
		node.Nodes = []*Node{}

		structure := item.Structure
		nodes[structure] = node

		parentStructure := getParentStructure(structure)

		if parentStructure != "" {
			if parent, exists := nodes[parentStructure]; exists {
				parent.Nodes = append(parent.Nodes, node)
			} else {
				rootNodes = append(rootNodes, node)
			}
		} else {
			rootNodes = append(rootNodes, node)
		}
	}

	var cleanNode func(*Node) *Node
	cleanNode = func(node *Node) *Node {
		if len(node.Nodes) == 0 {
			node.Nodes = nil
		} else {
			for _, child := range node.Nodes {
				cleanNode(child)
			}
		}
		return node
	}

	result := make([]*Node, 0, len(rootNodes))
	for _, node := range rootNodes {
		result = append(result, cleanNode(node))
	}

	return result
}

func splitStructure(structure string) []string {
	if structure == "" {
		return []string{}
	}
	parts := []string{}
	current := ""
	for _, char := range structure {
		if char == '.' {
			if current != "" {
				parts = append(parts, current)
				current = ""
			}
		} else {
			current += string(char)
		}
	}
	if current != "" {
		parts = append(parts, current)
	}
	return parts
}

func joinStructure(parts []string) string {
	if len(parts) == 0 {
		return ""
	}
	result := parts[0]
	for i := 1; i < len(parts); i++ {
		result += "." + parts[i]
	}
	return result
}

// Config contains configuration for tree parsing
type Config struct {
	Model               string
	TOCCheckPageNum     int
	MaxPageNumEachNode  int
	MaxTokenNumEachNode int
}
