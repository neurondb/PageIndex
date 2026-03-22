/*-------------------------------------------------------------------------
 *
 * verifier.go
 *    toc module implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/toc/verifier.go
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

// Verifier implements TOC verification
type Verifier struct{}

// NewVerifier creates a new TOC verifier
func NewVerifier() *Verifier {
	return &Verifier{}
}

// Verify verifies TOC accuracy by checking if titles appear on expected pages
func (v *Verifier) Verify(ctx context.Context, pages []pdf.Page, items []TOCItem, startIndex int, model string, client llm.Client) (VerificationResult, error) {
	var correct []TOCItem
	var incorrect []TOCItem

	for _, item := range items {
		if item.PhysicalIndex == nil {
			incorrect = append(incorrect, item)
			continue
		}

		pageNum := *item.PhysicalIndex
		if pageNum < startIndex || pageNum > startIndex+len(pages) {
			incorrect = append(incorrect, item)
			continue
		}

		pageText := pages[pageNum-startIndex].Text
		appears, err := v.CheckTitleAppearance(ctx, item.Title, pageText, model, client)
		if err != nil {
			incorrect = append(incorrect, item)
			continue
		}

		if appears {
			correct = append(correct, item)
		} else {
			incorrect = append(incorrect, item)
		}
	}

	// Convert to new VerificationResult format
	if len(incorrect) > 0 {
		firstIncorrect := incorrect[0]
		return VerificationResult{
			ListIndex:  firstIncorrect.ListIndex,
			Answer:     "no",
			Title:      firstIncorrect.Title,
			PageNumber: firstIncorrect.PhysicalIndex,
		}, nil
	}

	// Return empty result if all correct
	return VerificationResult{}, nil
}

// CheckTitleAppearance checks if a title appears in page text
func (v *Verifier) CheckTitleAppearance(ctx context.Context, title, pageText string, model string, client llm.Client) (bool, error) {
	prompt := fmt.Sprintf(`
Your job is to check if the given section appears or starts in the given page_text.

Note: do fuzzy matching, ignore any space inconsistency in the page_text.

The given section title is %s.
The given page_text is %s.

Reply format:
{
    "thinking": <why do you think the section appears or starts in the page_text>
    "answer": "yes or no" (yes if the section appears or starts in the page_text, no otherwise)
}
Directly return the final JSON structure. Do not output anything else.`, title, pageText)

	req := llm.NewCompletionRequest(model, prompt)
	resp, err := llm.RetryCompletion(ctx, client, req)
	if err != nil {
		return false, err
	}

	jsonStr := extractJSONFromResponse(resp.Content)
	var result struct {
		Answer string `json:"answer"`
	}

	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return false, err
	}

	return strings.ToLower(result.Answer) == "yes", nil
}

// extractJSONFromResponse is defined in completeness.go
