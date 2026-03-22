/*-------------------------------------------------------------------------
 *
 * finder.go
 *    toc module implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/toc/finder.go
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

// FindTOCOptions contains options for finding TOC
type FindTOCOptions struct {
	Model    string
	MaxPages int
}

// findTOCPagesInternal finds all pages containing TOC (internal function)
func findTOCPagesInternal(ctx context.Context, pages []pdf.Page, startPageIndex int, opt *FindTOCOptions, client llm.Client) ([]int, error) {
	var tocPageList []int
	lastPageIsYes := false
	i := startPageIndex

	for i < len(pages) {
		// Only check beyond max_pages if we're still finding TOC pages
		if i >= opt.MaxPages && !lastPageIsYes {
			break
		}

		detected, err := detectTOCSinglePage(ctx, pages[i].Text, opt.Model, client)
		if err != nil {
			return nil, err
		}

		if detected {
			tocPageList = append(tocPageList, i)
			lastPageIsYes = true
		} else if !detected && lastPageIsYes {
			// Found the last page with TOC
			break
		}

		i++
	}

	return tocPageList, nil
}

// detectTOCSinglePage detects if a single page contains TOC
func detectTOCSinglePage(ctx context.Context, content string, model string, client llm.Client) (bool, error) {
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
		return false, err
	}

	jsonStr := extractJSONFromResponse(resp.Content)
	var result struct {
		TOCDetected string `json:"toc_detected"`
	}

	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return false, err
	}

	return strings.ToLower(result.TOCDetected) == "yes", nil
}
