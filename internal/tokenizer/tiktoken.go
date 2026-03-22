/*-------------------------------------------------------------------------
 *
 * tiktoken.go
 *    Tiktoken
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/tokenizer/tiktoken.go
 *
 *-------------------------------------------------------------------------
 */

/*-------------------------------------------------------------------------
 *
 * tiktoken.go
 *    TikToken tokenizer implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/tokenizer/tiktoken.go
 *
 *-------------------------------------------------------------------------
 */

package tokenizer

import (
	"fmt"

	"github.com/pkoukk/tiktoken-go"
)

// TiktokenTokenizer implements Tokenizer using tiktoken-go
type TiktokenTokenizer struct {
	encoders map[string]*tiktoken.Tiktoken
}

// NewTiktokenTokenizer creates a new Tiktoken tokenizer
func NewTiktokenTokenizer() *TiktokenTokenizer {
	return &TiktokenTokenizer{
		encoders: make(map[string]*tiktoken.Tiktoken),
	}
}

// Count counts tokens in text for the given model
func (t *TiktokenTokenizer) Count(text string, model string) (int, error) {
	if text == "" {
		return 0, nil
	}

	// Get encoding for model
	tiktok, err := t.getEncoding(model)
	if err != nil {
		return 0, fmt.Errorf("failed to get encoding for model %s: %w", model, err)
	}

	// Count tokens
	tokens := tiktok.Encode(text, nil, nil)
	return len(tokens), nil
}

// getEncoding returns the encoding for a model, caching it
func (t *TiktokenTokenizer) getEncoding(model string) (*tiktoken.Tiktoken, error) {
	// Check cache
	if enc, ok := t.encoders[model]; ok {
		return enc, nil
	}

	// Try to get encoding for model first
	var tiktok *tiktoken.Tiktoken
	var err error

	// Try EncodingForModel first
	tiktok, err = tiktoken.EncodingForModel(model)
	if err != nil {
		// Fallback to GetEncoding with encoding name
		encodingName := t.modelToEncoding(model)
		tiktok, err = tiktoken.GetEncoding(encodingName)
		if err != nil {
			return nil, fmt.Errorf("failed to get encoding for model %s: %w", model, err)
		}
	}

	// Cache it
	t.encoders[model] = tiktok

	return tiktok, nil
}

// modelToEncoding maps model names to tiktoken encoding names
func (t *TiktokenTokenizer) modelToEncoding(model string) string {
	// Default to cl100k_base for OpenAI models
	if model == "" {
		return "cl100k_base"
	}

	// OpenAI models
	if contains(model, []string{"gpt-4", "gpt-3.5", "gpt-4o"}) {
		return "cl100k_base"
	}

	// Anthropic models (approximate, may need adjustment)
	if contains(model, []string{"claude", "anthropic"}) {
		// Anthropic uses a different tokenizer, but we'll approximate with cl100k_base
		// In production, you might want to use a different library for Anthropic
		return "cl100k_base"
	}

	// Default
	return "cl100k_base"
}

func contains(s string, substrs []string) bool {
	for _, substr := range substrs {
		if len(s) >= len(substr) && s[:len(substr)] == substr {
			return true
		}
	}
	return false
}
