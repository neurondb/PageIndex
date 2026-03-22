/*-------------------------------------------------------------------------
 *
 * verifier_complete.go
 *    toc module implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/toc/verifier_complete.go
 *
 *-------------------------------------------------------------------------
 */

package toc

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"github.com/neurondb/pageindex/internal/llm"
	"github.com/neurondb/pageindex/internal/pdf"
)

// VerifyTOC verifies TOC accuracy with sampling
func VerifyTOC(ctx context.Context, pages []pdf.Page, tocItems []TOCItem, startIndex int, model string, client llm.Client) (float64, []VerificationResult, error) {
	if len(tocItems) == 0 {
		return 1.0, []VerificationResult{}, nil
	}

	// Sample items for verification
	N := int(math.Min(float64(len(tocItems)), 20))
	sampleSize := N
	if sampleSize > len(tocItems) {
		sampleSize = len(tocItems)
	}

	// Select evenly distributed samples
	samples := make([]int, 0, sampleSize)
	step := len(tocItems) / sampleSize
	if step == 0 {
		step = 1
	}

	for i := 0; i < len(tocItems) && len(samples) < sampleSize; i += step {
		samples = append(samples, i)
	}

	// Verify each sample
	results := make([]VerificationResult, 0, len(samples))
	correctCount := 0

	for _, idx := range samples {
		item := tocItems[idx]
		if item.PhysicalIndex == nil {
			continue
		}

		pageNum := *item.PhysicalIndex
		if pageNum < startIndex || pageNum-startIndex >= len(pages) {
			results = append(results, VerificationResult{
				ListIndex:  idx,
				Answer:     "no",
				Title:      item.Title,
				PageNumber: nil,
			})
			continue
		}

		pageText := pages[pageNum-startIndex].Text
		answer, err := checkTitleAppearance(ctx, item.Title, pageText, model, client)
		if err != nil {
			answer = "no"
		}

		isCorrect := strings.ToLower(answer) == "yes"
		if isCorrect {
			correctCount++
		}

		pageNumPtr := &pageNum
		results = append(results, VerificationResult{
			ListIndex:  idx,
			Answer:     answer,
			Title:      item.Title,
			PageNumber: pageNumPtr,
		})
	}

	accuracy := float64(correctCount) / float64(len(results))
	if len(results) == 0 {
		accuracy = 1.0
	}

	return accuracy, results, nil
}

// FixIncorrectTOCWithRetries fixes incorrect TOC items with retries
func FixIncorrectTOCWithRetries(ctx context.Context, tocItems []TOCItem, pages []pdf.Page, incorrectResults []VerificationResult, startIndex int, maxAttempts int, model string, client llm.Client) ([]TOCItem, error) {
	result := make([]TOCItem, len(tocItems))
	copy(result, tocItems)

	for attempt := 0; attempt < maxAttempts; attempt++ {
		// Fix incorrect items
		fixed, err := FixIncorrectTOC(ctx, result, pages, incorrectResults, startIndex, model, client)
		if err != nil {
			return nil, err
		}

		// Verify again
		accuracy, newIncorrect, err := VerifyTOC(ctx, pages, fixed, startIndex, model, client)
		if err != nil {
			return nil, err
		}

		if accuracy == 1.0 || len(newIncorrect) == 0 {
			return fixed, nil
		}

		if len(newIncorrect) >= len(incorrectResults) {
			// No improvement, return current result
			return fixed, nil
		}

		result = fixed
		incorrectResults = newIncorrect
	}

	return result, nil
}

// FixIncorrectTOC fixes incorrect TOC items
func FixIncorrectTOC(ctx context.Context, tocItems []TOCItem, pages []pdf.Page, incorrectResults []VerificationResult, startIndex int, model string, client llm.Client) ([]TOCItem, error) {
	result := make([]TOCItem, len(tocItems))
	copy(result, tocItems)

	incorrectIndices := make(map[int]bool)
	for _, res := range incorrectResults {
		incorrectIndices[res.ListIndex] = true
	}

	endIndex := len(pages) + startIndex - 1

	// Process each incorrect item
	for _, incorrectItem := range incorrectResults {
		listIndex := incorrectItem.ListIndex

		if listIndex < 0 || listIndex >= len(result) {
			continue
		}

		// Find previous correct physical_index
		prevCorrect := 0
		for i := listIndex - 1; i >= 0; i-- {
			if !incorrectIndices[i] && result[i].PhysicalIndex != nil {
				prevCorrect = *result[i].PhysicalIndex
				break
			}
		}
		if prevCorrect == 0 {
			prevCorrect = startIndex - 1
		}

		// Find next correct physical_index
		nextCorrect := endIndex
		for i := listIndex + 1; i < len(result); i++ {
			if !incorrectIndices[i] && result[i].PhysicalIndex != nil {
				nextCorrect = *result[i].PhysicalIndex
				break
			}
		}

		// Build content for search range
		var content strings.Builder
		searchStart := prevCorrect + 1
		searchEnd := nextCorrect
		if searchEnd > len(pages)+startIndex-1 {
			searchEnd = len(pages) + startIndex - 1
		}

		for pageIdx := searchStart; pageIdx <= searchEnd && pageIdx-startIndex < len(pages) && pageIdx-startIndex >= 0; pageIdx++ {
			content.WriteString(fmt.Sprintf("<physical_index_%d>\n%s\n<physical_index_%d>\n\n", pageIdx, pages[pageIdx-startIndex].Text, pageIdx))
		}

		// Fix this item
		physIdx, err := singleTOCItemIndexFixer(ctx, result[listIndex].Title, content.String(), model, client)
		if err == nil && physIdx > 0 {
			result[listIndex].PhysicalIndex = &physIdx
		}
	}

	return result, nil
}

// checkTitleAppearance checks if a title appears on a page
func checkTitleAppearance(ctx context.Context, title, pageText string, model string, client llm.Client) (string, error) {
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
		return "no", err
	}

	jsonStr := extractJSONFromResponse(resp.Content)
	var result struct {
		Answer string `json:"answer"`
	}

	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return "no", err
	}

	return result.Answer, nil
}

// singleTOCItemIndexFixer fixes a single TOC item's index
func singleTOCItemIndexFixer(ctx context.Context, sectionTitle, content string, model string, client llm.Client) (int, error) {
	prompt := fmt.Sprintf(`
You are given a section title and several pages of a document, your job is to find the physical index of the start page of the section in the partial document.

The provided pages contains tags like <physical_index_X> and <physical_index_X> to indicate the physical location of the page X.

Reply in a JSON format:
{
    "thinking": <explain which page, started and closed by <physical_index_X>, contains the start of this section>,
    "physical_index": "<physical_index_X>" (keep the format)
}
Directly return the final JSON structure. Do not output anything else.

Section Title:
%s

Document pages:
%s`, sectionTitle, content)

	req := llm.NewCompletionRequest(model, prompt)
	resp, err := llm.RetryCompletion(ctx, client, req)
	if err != nil {
		return 0, err
	}

	jsonStr := extractJSONFromResponse(resp.Content)
	var result struct {
		PhysicalIndex string `json:"physical_index"`
	}

	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return 0, err
	}

	return parsePhysicalIndex(result.PhysicalIndex), nil
}
