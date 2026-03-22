/*-------------------------------------------------------------------------
 *
 * summaries.go
 *    Summaries
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    pkg/pageindex/summaries.go
 *
 *-------------------------------------------------------------------------
 */

/*-------------------------------------------------------------------------
 *
 * summaries.go
 *    Summary generation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    pkg/pageindex/summaries.go
 *
 *-------------------------------------------------------------------------
 */

package pageindex

import (
	"context"
	"fmt"
	"sync"

	"github.com/neurondb/pageindex/internal/llm"
)

// GenerateSummariesForStructure generates summaries for all nodes concurrently
func GenerateSummariesForStructure(ctx context.Context, nodes []*Node, model string, client llm.Client) error {
	// Get all nodes as flat list
	allNodes := StructureToList(nodes)

	// Generate summaries concurrently
	var wg sync.WaitGroup
	var mu sync.Mutex
	errChan := make(chan error, len(allNodes))

	for _, node := range allNodes {
		wg.Add(1)
		go func(n *Node) {
			defer wg.Done()
			summary, err := generateNodeSummary(ctx, n, model, client)
			if err != nil {
				errChan <- err
				return
			}
			mu.Lock()
			n.Summary = summary
			mu.Unlock()
		}(node)
	}

	wg.Wait()
	close(errChan)

	// Check for errors
	select {
	case err := <-errChan:
		return err
	default:
		return nil
	}
}

// generateNodeSummary generates a summary for a single node
func generateNodeSummary(ctx context.Context, node *Node, model string, client llm.Client) (string, error) {
	if node.Text == "" {
		return "", nil
	}

	prompt := fmt.Sprintf(`You are given a part of a document, your task is to generate a description of the partial document about what are main points covered in the partial document.

Partial Document Text: %s

Directly return the description, do not include any other text.`, node.Text)

	req := llm.NewCompletionRequest(model, prompt)
	resp, err := llm.RetryCompletion(ctx, client, req)
	if err != nil {
		return "", err
	}

	return resp.Content, nil
}

// StructureToList converts tree structure to flat list
func StructureToList(nodes []*Node) []*Node {
	var result []*Node
	for _, node := range nodes {
		result = append(result, node)
		if node.Nodes != nil && len(node.Nodes) > 0 {
			result = append(result, StructureToList(node.Nodes)...)
		}
	}
	return result
}

// CreateCleanStructureForDescription creates a clean structure without text fields
func CreateCleanStructureForDescription(nodes []*Node) []*Node {
	result := make([]*Node, 0, len(nodes))
	for _, node := range nodes {
		cleanNode := &Node{
			Title:         node.Title,
			NodeID:        node.NodeID,
			Summary:       node.Summary,
			PrefixSummary: node.PrefixSummary,
		}
		if node.Nodes != nil && len(node.Nodes) > 0 {
			cleanNode.Nodes = CreateCleanStructureForDescription(node.Nodes)
		}
		result = append(result, cleanNode)
	}
	return result
}

// GenerateDocDescription generates a document description from structure
func GenerateDocDescription(ctx context.Context, nodes []*Node, model string, client llm.Client) (string, error) {
	// Convert nodes to JSON-like string representation
	structureStr := formatStructureForDescription(nodes)

	prompt := fmt.Sprintf(`You are an expert in generating descriptions for a document.
You are given a structure of a document. Your task is to generate a one-sentence description for the document, which makes it easy to distinguish the document from other documents.

Document Structure: %s

Directly return the description, do not include any other text.`, structureStr)

	req := llm.NewCompletionRequest(model, prompt)
	resp, err := llm.RetryCompletion(ctx, client, req)
	if err != nil {
		return "", err
	}

	return resp.Content, nil
}

func formatStructureForDescription(nodes []*Node) string {
	// Simple string representation - could be enhanced with JSON
	var result string
	for _, node := range nodes {
		result += fmt.Sprintf("Title: %s", node.Title)
		if node.Summary != "" {
			result += fmt.Sprintf(", Summary: %s", node.Summary)
		}
		if node.Nodes != nil && len(node.Nodes) > 0 {
			result += " [Children: " + formatStructureForDescription(node.Nodes) + "]"
		}
		result += "; "
	}
	return result
}

// GenerateSummariesForStructureWithModel runs GenerateSummariesForStructure using an LLM client
// constructed from model. Intended for callers outside this module that cannot import internal/llm
// (for example a c-shared bridge).
func GenerateSummariesForStructureWithModel(nodes []*Node, model string) error {
	ctx := context.Background()
	client, err := llm.NewClient(model)
	if err != nil {
		return err
	}
	return GenerateSummariesForStructure(ctx, nodes, model, client)
}

// GenerateDocDescriptionWithModel runs GenerateDocDescription using an LLM client constructed from model.
func GenerateDocDescriptionWithModel(nodes []*Node, model string) (string, error) {
	ctx := context.Background()
	client, err := llm.NewClient(model)
	if err != nil {
		return "", err
	}
	return GenerateDocDescription(ctx, nodes, model, client)
}
