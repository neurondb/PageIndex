/*-------------------------------------------------------------------------
 *
 * concurrent.go
 *    toc module implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/toc/concurrent.go
 *
 *-------------------------------------------------------------------------
 */

package toc

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/neurondb/pageindex/internal/llm"
	"github.com/neurondb/pageindex/internal/pdf"
)

// CheckTitleAppearanceInStartConcurrent checks if titles appear at the start of pages concurrently
func CheckTitleAppearanceInStartConcurrent(ctx context.Context, items []TOCItem, pages []pdf.Page, model string, client llm.Client) ([]TOCItem, error) {
	// Skip items without physical_index
	for i := range items {
		if items[i].PhysicalIndex == nil {
			// Set appear_start to "no" for items without physical_index
			// Note: We'll need to add AppearStart field to TOCItem if not present
		}
	}

	// Only process items with valid physical_index
	type workItem struct {
		index int
		item  TOCItem
		page  pdf.Page
	}

	workItems := make([]workItem, 0)
	validIndices := make([]int, 0)

	for i, item := range items {
		if item.PhysicalIndex != nil {
			pageIdx := *item.PhysicalIndex - 1
			if pageIdx >= 0 && pageIdx < len(pages) {
				workItems = append(workItems, workItem{
					index: i,
					item:  item,
					page:  pages[pageIdx],
				})
				validIndices = append(validIndices, i)
			}
		}
	}

	// Process concurrently
	var wg sync.WaitGroup
	results := make(map[int]string)
	var mu sync.Mutex

	for _, work := range workItems {
		wg.Add(1)
		go func(w workItem) {
			defer wg.Done()
			result, err := checkTitleAppearanceInStart(ctx, w.item.Title, w.page.Text, model, client)
			if err != nil {
				result = "no"
			}
			mu.Lock()
			results[w.index] = result
			mu.Unlock()
		}(work)
	}

	wg.Wait()

	// Update items with results
	result := make([]TOCItem, len(items))
	copy(result, items)

	for _, idx := range validIndices {
		if appearStart, ok := results[idx]; ok {
			result[idx].AppearStart = appearStart
		} else {
			result[idx].AppearStart = "no"
		}
	}

	return result, nil
}

// checkTitleAppearanceInStart checks if a title appears at the start of a page
func checkTitleAppearanceInStart(ctx context.Context, title, pageText string, model string, client llm.Client) (string, error) {
	prompt := fmt.Sprintf(`
You will be given the current section title and the current page_text.
Your job is to check if the current section starts in the beginning of the given page_text.
If there are other contents before the current section title, then the current section does not start in the beginning of the given page_text.
If the current section title is the first content in the given page_text, then the current section starts in the beginning of the given page_text.

Note: do fuzzy matching, ignore any space inconsistency in the page_text.

The given section title is %s.
The given page_text is %s.

reply format:
{
    "thinking": <why do you think the section appears or starts in the page_text>
    "start_begin": "yes or no" (yes if the section starts in the beginning of the page_text, no otherwise)
}
Directly return the final JSON structure. Do not output anything else.`, title, pageText)

	req := llm.NewCompletionRequest(model, prompt)
	resp, err := llm.RetryCompletion(ctx, client, req)
	if err != nil {
		return "no", err
	}

	jsonStr := extractJSONFromResponse(resp.Content)
	var result struct {
		StartBegin string `json:"start_begin"`
	}

	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return "no", err
	}

	return result.StartBegin, nil
}
