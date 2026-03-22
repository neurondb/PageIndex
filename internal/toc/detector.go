/*-------------------------------------------------------------------------
 *
 * detector.go
 *    toc module implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/toc/detector.go
 *
 *-------------------------------------------------------------------------
 */

package toc

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/neurondb/pageindex/internal/llm"
	"github.com/neurondb/pageindex/internal/pdf"
)

// Detector implements TOC detection
type Detector struct{}

// NewDetector creates a new TOC detector
func NewDetector() *Detector {
	return &Detector{}
}

// Detect finds pages that contain table of contents
func (d *Detector) Detect(ctx context.Context, pages []pdf.Page, startPage, maxPages int, model string, client llm.Client) ([]int, error) {
	if startPage < 1 || startPage > len(pages) {
		return nil, fmt.Errorf("invalid start page: %d", startPage)
	}

	endPage := startPage + maxPages
	if endPage > len(pages) {
		endPage = len(pages)
	}

	var tocPages []int

	for i := startPage - 1; i < endPage; i++ {
		content := pages[i].Text
		if d.detectTOCSinglePage(ctx, content, model, client) {
			tocPages = append(tocPages, i+1) // Convert to 1-indexed
		}
	}

	return tocPages, nil
}

// detectTOCSinglePage checks if a single page contains a TOC
func (d *Detector) detectTOCSinglePage(ctx context.Context, content string, model string, client llm.Client) bool {
	prompt := fmt.Sprintf(`
Your job is to detect if there is a table of content provided in the given text.

Given text: %s

return the following JSON format:
{
    "thinking": <why do you think there is a table of content in the given text>
    "toc_detected": "<yes or no>",
}

Directly return the final JSON structure. Do not output anything else.
Please note: abstract,summary, notation list, figure list, table list, etc. are not table of contents.`, content)

	req := llm.NewCompletionRequest(model, prompt)
	resp, err := llm.RetryCompletion(ctx, client, req)
	if err != nil {
		return false
	}

	// Extract JSON and check toc_detected field
	jsonStr := extractJSONFromResponse(resp.Content)
	var result struct {
		TOCDetected string `json:"toc_detected"`
	}
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return false
	}
	return strings.ToLower(result.TOCDetected) == "yes"
}
