/*-------------------------------------------------------------------------
 *
 * client.go
 *    llm module implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/llm/client.go
 *
 *-------------------------------------------------------------------------
 */

package llm

import "context"

// Client defines the interface for LLM operations
type Client interface {
	Completion(ctx context.Context, req *CompletionRequest) (*CompletionResponse, error)
}

// CompletionRequest represents a completion request
type CompletionRequest struct {
	Model       string
	Messages    []Message
	Temperature float64
}

// Message represents a chat message
type Message struct {
	Role    string
	Content string
}

// CompletionResponse represents a completion response
type CompletionResponse struct {
	Content      string
	FinishReason string
}
