/*-------------------------------------------------------------------------
 *
 * search.go
 *    Search
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    pkg/pageindex/search.go
 *
 *-------------------------------------------------------------------------
 */

/*-------------------------------------------------------------------------
 *
 * search.go
 *    Search functionality
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    pkg/pageindex/search.go
 *
 *-------------------------------------------------------------------------
 */

package pageindex

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/neurondb/pageindex/internal/llm"
)

// SearchOptions configures tree search
type SearchOptions struct {
	Model    string
	MaxNodes int
}

// SearchOption configures search behavior
type SearchOption func(*SearchOptions)

// WithSearchModel sets the model for search
func WithSearchModel(model string) SearchOption {
	return func(o *SearchOptions) {
		o.Model = model
	}
}

// WithMaxNodes sets maximum number of nodes to return
func WithMaxNodes(max int) SearchOption {
	return func(o *SearchOptions) {
		o.MaxNodes = max
	}
}

// TreeSearch performs reasoning-based search on the document tree
func TreeSearch(doc *Document, query string, opts ...SearchOption) ([]*Node, error) {
	searchOpts := &SearchOptions{
		Model:    "gpt-4o-2024-11-20",
		MaxNodes: 10,
	}

	for _, opt := range opts {
		opt(searchOpts)
	}

	// Create client
	client, err := llm.NewClient(searchOpts.Model)
	if err != nil {
		return nil, fmt.Errorf("failed to create LLM client: %w", err)
	}

	ctx := context.Background()

	// Build search prompt
	structureJSON, err := json.Marshal(doc.Structure)
	if err != nil {
		return nil, err
	}

	prompt := fmt.Sprintf(`
You are an expert at finding relevant sections in a document structure based on a query.

Given the following document structure and a query, identify the most relevant sections.

Document Structure:
%s

Query: %s

Return a JSON array of node IDs (node_id field) that are most relevant to the query, ordered by relevance.
Format: ["0001", "0002", ...]

Directly return the JSON array. Do not output anything else.`, string(structureJSON), query)

	req := llm.NewCompletionRequest(searchOpts.Model, prompt)
	resp, err := llm.RetryCompletion(ctx, client, req)
	if err != nil {
		return nil, err
	}

	// Parse response
	jsonStr := extractJSON(resp.Content)
	var nodeIDs []string
	if err := json.Unmarshal([]byte(jsonStr), &nodeIDs); err != nil {
		return nil, fmt.Errorf("failed to parse search results: %w", err)
	}

	// Limit results
	if len(nodeIDs) > searchOpts.MaxNodes {
		nodeIDs = nodeIDs[:searchOpts.MaxNodes]
	}

	// Find nodes by ID
	results := make([]*Node, 0, len(nodeIDs))
	for _, id := range nodeIDs {
		node := findNodeByID(doc.Structure, id)
		if node != nil {
			results = append(results, node)
		}
	}

	return results, nil
}

// TreeSearchWithPreference performs search with expert knowledge/preference
func TreeSearchWithPreference(doc *Document, query, preference string, opts ...SearchOption) ([]*Node, error) {
	searchOpts := &SearchOptions{
		Model:    "gpt-4o-2024-11-20",
		MaxNodes: 10,
	}

	for _, opt := range opts {
		opt(searchOpts)
	}

	client, err := llm.NewClient(searchOpts.Model)
	if err != nil {
		return nil, fmt.Errorf("failed to create LLM client: %w", err)
	}

	ctx := context.Background()

	structureJSON, err := json.Marshal(doc.Structure)
	if err != nil {
		return nil, err
	}

	prompt := fmt.Sprintf(`
You are an expert at finding relevant sections in a document structure based on a query and expert knowledge.

Given the following document structure, a query, and expert knowledge/preference, identify the most relevant sections.

Document Structure:
%s

Query: %s

Expert Knowledge/Preference: %s

Return a JSON array of node IDs (node_id field) that are most relevant to the query considering the expert knowledge, ordered by relevance.
Format: ["0001", "0002", ...]

Directly return the JSON array. Do not output anything else.`, string(structureJSON), query, preference)

	req := llm.NewCompletionRequest(searchOpts.Model, prompt)
	resp, err := llm.RetryCompletion(ctx, client, req)
	if err != nil {
		return nil, err
	}

	jsonStr := extractJSON(resp.Content)
	var nodeIDs []string
	if err := json.Unmarshal([]byte(jsonStr), &nodeIDs); err != nil {
		return nil, fmt.Errorf("failed to parse search results: %w", err)
	}

	if len(nodeIDs) > searchOpts.MaxNodes {
		nodeIDs = nodeIDs[:searchOpts.MaxNodes]
	}

	results := make([]*Node, 0, len(nodeIDs))
	for _, id := range nodeIDs {
		node := findNodeByID(doc.Structure, id)
		if node != nil {
			results = append(results, node)
		}
	}

	return results, nil
}

// findNodeByID finds a node by its ID in the tree
func findNodeByID(nodes []*Node, id string) *Node {
	for _, node := range nodes {
		if node.NodeID == id {
			return node
		}
		if node.Nodes != nil && len(node.Nodes) > 0 {
			if found := findNodeByID(node.Nodes, id); found != nil {
				return found
			}
		}
	}
	return nil
}
