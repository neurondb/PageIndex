/*-------------------------------------------------------------------------
 *
 * factory.go
 *    Factory pattern implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/llm/factory.go
 *
 *-------------------------------------------------------------------------
 */

package llm

import (
	"fmt"
	"os"
	"strings"
)

// NewClient creates a client based on model name
func NewClient(model string) (Client, error) {
	modelLower := strings.ToLower(model)

	// Check for OpenAI models
	if strings.Contains(modelLower, "gpt") || strings.Contains(modelLower, "openai") {
		return NewOpenAIClient()
	}

	// Check for Anthropic models
	if strings.Contains(modelLower, "claude") || strings.Contains(modelLower, "anthropic") {
		return NewAnthropicClient()
	}

	// Default to OpenAI
	return NewOpenAIClient()
}

// NewClientFromEnv creates a client from environment variables
func NewClientFromEnv() (Client, error) {
	// Try OpenAI first
	if apiKey := os.Getenv("OPENAI_API_KEY"); apiKey != "" {
		return NewOpenAIClient()
	}

	// Try Anthropic
	if apiKey := os.Getenv("ANTHROPIC_API_KEY"); apiKey != "" {
		return NewAnthropicClient()
	}

	return nil, fmt.Errorf("no API key found in environment variables")
}
