/*-------------------------------------------------------------------------
 *
 * builder.go
 *    Document builder for processing PDF and Markdown files
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/tree/builder.go
 *
 *-------------------------------------------------------------------------
 */

/*-------------------------------------------------------------------------
 *
 * builder.go
 *    Tree/document builder implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/tree/builder.go
 *
 *-------------------------------------------------------------------------
 */

package tree

import (
	"context"
	"fmt"
	"strings"

	"github.com/neurondb/pageindex/internal/config"
	"github.com/neurondb/pageindex/internal/llm"
	"github.com/neurondb/pageindex/internal/pdf"
	"github.com/neurondb/pageindex/internal/toc"
	"github.com/neurondb/pageindex/pkg/pageindex"
)

// TreeBuilder builds document trees from PDFs
type TreeBuilder struct {
	config       *config.Options
	pdfParser    pdf.Parser
	llmClient    llm.Client
	tocProcessor toc.Processor
}

// NewTreeBuilder creates a new tree builder
func NewTreeBuilder(cfg *config.Options, parser pdf.Parser, client llm.Client, tocProc toc.Processor) *TreeBuilder {
	return &TreeBuilder{
		config:       cfg,
		pdfParser:    parser,
		llmClient:    client,
		tocProcessor: tocProc,
	}
}

// BuildFromTOC builds a tree structure from TOC items
func (tb *TreeBuilder) BuildFromTOC(ctx context.Context, items []toc.TOCItem, pages []pdf.Page) ([]*pageindex.Node, error) {
	// Convert TOC items to nodes
	nodes := make([]*pageindex.Node, 0, len(items))

	for i, item := range items {
		node := &pageindex.Node{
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
	return tb.buildHierarchicalTree(nodes), nil
}

// buildHierarchicalTree converts flat list to hierarchical tree based on structure field
func (tb *TreeBuilder) buildHierarchicalTree(nodes []*pageindex.Node) []*pageindex.Node {
	if len(nodes) == 0 {
		return nil
	}

	// Parse structure strings to determine hierarchy
	type nodeWithLevel struct {
		node  *pageindex.Node
		level int
		parts []int // Structure parts like [1, 2, 3] for "1.2.3"
	}

	nodeLevels := make([]nodeWithLevel, len(nodes))
	for i, node := range nodes {
		// For now, assume flat structure - will be enhanced with structure parsing
		nodeLevels[i] = nodeWithLevel{
			node:  node,
			level: 1,
			parts: []int{1},
		}
	}

	// Build tree using stack
	var rootNodes []*pageindex.Node
	stack := []*pageindex.Node{}

	for i, nl := range nodeLevels {
		currentNode := nl.node

		// Pop stack until we find the parent
		// For now, simple flat structure
		// In full implementation, compare structure parts to determine hierarchy
		for len(stack) > 1 {
			stack = stack[:len(stack)-1]
		}

		if len(stack) == 0 {
			// Root node
			rootNodes = append(rootNodes, currentNode)
		} else {
			// Child node
			parent := stack[len(stack)-1]
			if parent.Nodes == nil {
				parent.Nodes = []*pageindex.Node{}
			}
			parent.Nodes = append(parent.Nodes, currentNode)
		}

		// Push current node to stack
		stack = append(stack, currentNode)

		// Clean up empty nodes arrays
		if i == len(nodeLevels)-1 {
			// Last node, clean up all
			tb.cleanEmptyNodes(rootNodes)
		}
	}

	return rootNodes
}

func (tb *TreeBuilder) cleanEmptyNodes(nodes []*pageindex.Node) {
	for _, node := range nodes {
		if node.Nodes != nil && len(node.Nodes) == 0 {
			node.Nodes = nil
		} else if node.Nodes != nil {
			tb.cleanEmptyNodes(node.Nodes)
		}
	}
}

// ProcessLargeNodeRecursively processes nodes that exceed token limits
func (tb *TreeBuilder) ProcessLargeNodeRecursively(ctx context.Context, node *pageindex.Node, pages []pdf.Page) error {
	if node.StartIndex == 0 || node.EndIndex == 0 {
		return nil
	}

	// Calculate token count for this node
	nodePages := pages[node.StartIndex-1 : node.EndIndex]
	tokenNum := 0
	for _, page := range nodePages {
		tokenNum += page.TokenCount
	}

	// Check if node is too large
	if (node.EndIndex-node.StartIndex > tb.config.MaxPageNumEachNode) &&
		(tokenNum >= tb.config.MaxTokenNumEachNode) {

		// Process this node as a sub-document using meta_processor
		metaProc := toc.NewMetaProcessor(tb.llmClient, nil) // Tokenizer would be passed if needed
		processOpts := &toc.ProcessOptions{
			Model:               tb.config.Model,
			TOCCheckPageNum:     tb.config.TOCCheckPageNum,
			MaxPageNumEachNode:  tb.config.MaxPageNumEachNode,
			MaxTokenNumEachNode: tb.config.MaxTokenNumEachNode,
		}

		nodeTOCItems, err := metaProc.Process(ctx, nodePages, "process_no_toc", "", nil, node.StartIndex, processOpts)
		if err != nil {
			return fmt.Errorf("failed to process large node: %w", err)
		}

		// Check title appearance
		nodeTOCItems, err = toc.CheckTitleAppearanceInStartConcurrent(ctx, nodeTOCItems, pages, tb.config.Model, tb.llmClient)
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

		// Convert to nodes and set as children
		if len(validNodeItems) > 0 {
			// Check if first item matches current node title
			if validNodeItems[0].Title == node.Title {
				// Skip first item and use rest as children
				if len(validNodeItems) > 1 {
					childNodes := convertTOCItemsToNodes(validNodeItems[1:], pages, node.EndIndex)
					node.Nodes = childNodes
					if len(childNodes) > 0 {
						node.EndIndex = childNodes[0].StartIndex
					}
				}
			} else {
				// Use all items as children
				childNodes := convertTOCItemsToNodes(validNodeItems, pages, node.EndIndex)
				node.Nodes = childNodes
				if len(childNodes) > 0 {
					node.EndIndex = childNodes[0].StartIndex
				}
			}
		}
	}

	// Process children recursively
	if node.Nodes != nil && len(node.Nodes) > 0 {
		for _, child := range node.Nodes {
			if err := tb.ProcessLargeNodeRecursively(ctx, child, pages); err != nil {
				return err
			}
		}
	}

	return nil
}

// convertTOCItemsToNodes converts TOC items to nodes
func convertTOCItemsToNodes(items []toc.TOCItem, pages []pdf.Page, defaultEndIndex int) []*pageindex.Node {
	nodes := make([]*pageindex.Node, 0, len(items))
	for i, item := range items {
		node := &pageindex.Node{
			Title: item.Title,
		}
		if item.PhysicalIndex != nil {
			node.StartIndex = *item.PhysicalIndex
		}
		if i+1 < len(items) && items[i+1].PhysicalIndex != nil {
			node.EndIndex = *items[i+1].PhysicalIndex - 1
		} else {
			node.EndIndex = defaultEndIndex
		}
		nodes = append(nodes, node)
	}
	return nodes
}

// AddNodeText adds text content to nodes from pages
func (tb *TreeBuilder) AddNodeText(nodes []*pageindex.Node, pages []pdf.Page) {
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
			tb.AddNodeText(node.Nodes, pages)
		}
	}
}
