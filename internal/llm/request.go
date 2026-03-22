/*-------------------------------------------------------------------------
 *
 * request.go
 *    llm module implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/llm/request.go
 *
 *-------------------------------------------------------------------------
 */

package llm

// NewCompletionRequest creates a new completion request
func NewCompletionRequest(model string, prompt string) *CompletionRequest {
	return &CompletionRequest{
		Model: model,
		Messages: []Message{
			{
				Role:    "user",
				Content: prompt,
			},
		},
		Temperature: 0,
	}
}

// WithChatHistory adds chat history to the request
func (r *CompletionRequest) WithChatHistory(history []Message) *CompletionRequest {
	r.Messages = append(history, r.Messages...)
	return r
}
