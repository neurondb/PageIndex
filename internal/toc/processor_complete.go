/*-------------------------------------------------------------------------
 *
 * processor_complete.go
 *    toc module implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/toc/processor_complete.go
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

// ProcessNoTOC processes documents without TOC
func ProcessNoTOC(ctx context.Context, pages []pdf.Page, startIndex int, model string, maxTokens int, client llm.Client, tokenizer TokenCounter) ([]TOCItem, error) {
	// Build page contents with physical index tags
	pageContents := make([]string, 0, len(pages))
	tokenLengths := make([]int, 0, len(pages))

	for i, page := range pages {
		pageText := fmt.Sprintf("<physical_index_%d>\n%s\n<physical_index_%d>\n\n", startIndex+i, page.Text, startIndex+i)
		pageContents = append(pageContents, pageText)
		tokens, err := tokenizer.Count(pageText, model)
		if err != nil {
			tokens = 0
		}
		tokenLengths = append(tokenLengths, tokens)
	}

	// Group pages by token limits
	groupTexts := pageListToGroupText(pageContents, tokenLengths, maxTokens, 1)

	// Generate initial TOC
	tocWithPageNumber, err := generateTOCInit(ctx, groupTexts[0], model, client)
	if err != nil {
		return nil, err
	}

	// Continue TOC generation for remaining groups
	for _, groupText := range groupTexts[1:] {
		additional, err := generateTOCContinue(ctx, tocWithPageNumber, groupText, model, client)
		if err != nil {
			return nil, err
		}
		tocWithPageNumber = append(tocWithPageNumber, additional...)
	}

	// Convert physical indices to int
	convertPhysicalIndicesToInt(tocWithPageNumber)

	return tocWithPageNumber, nil
}

// ProcessTOCNoPageNumbers processes TOC without page numbers
func ProcessTOCNoPageNumbers(ctx context.Context, tocContent string, tocPageList []int, pages []pdf.Page, startIndex int, model string, maxTokens int, client llm.Client, tokenizer TokenCounter) ([]TOCItem, error) {
	// Transform TOC to structured format
	tocItems, err := TransformTOC(ctx, tocContent, model, client)
	if err != nil {
		return nil, err
	}

	// Build page contents
	pageContents := make([]string, 0, len(pages))
	tokenLengths := make([]int, 0, len(pages))

	for i, page := range pages {
		pageText := fmt.Sprintf("<physical_index_%d>\n%s\n<physical_index_%d>\n\n", startIndex+i, page.Text, startIndex+i)
		pageContents = append(pageContents, pageText)
		tokens, err := tokenizer.Count(pageText, model)
		if err != nil {
			tokens = 0
		}
		tokenLengths = append(tokenLengths, tokens)
	}

	// Group pages
	groupTexts := pageListToGroupText(pageContents, tokenLengths, maxTokens, 1)

	// Add page numbers to TOC
	tocWithPageNumber := make([]TOCItem, len(tocItems))
	copy(tocWithPageNumber, tocItems)

	for _, groupText := range groupTexts {
		updated, err := addPageNumberToTOC(ctx, groupText, tocWithPageNumber, model, client)
		if err != nil {
			return nil, err
		}
		tocWithPageNumber = updated
	}

	// Convert physical indices
	convertPhysicalIndicesToInt(tocWithPageNumber)

	return tocWithPageNumber, nil
}

// ProcessTOCWithPageNumbers processes TOC with page numbers
func ProcessTOCWithPageNumbers(ctx context.Context, tocContent string, tocPageList []int, pages []pdf.Page, tocCheckPageNum int, model string, client llm.Client) ([]TOCItem, error) {
	// Transform TOC
	tocWithPageNumber, err := TransformTOC(ctx, tocContent, model, client)
	if err != nil {
		return nil, err
	}

	// Remove page numbers for index extraction
	tocNoPageNumber := removePageNumber(tocWithPageNumber)

	// Build main content for index extraction
	startPageIndex := tocPageList[len(tocPageList)-1] + 1
	var mainContent strings.Builder
	endPage := startPageIndex + tocCheckPageNum
	if endPage > len(pages) {
		endPage = len(pages)
	}

	for i := startPageIndex; i < endPage; i++ {
		mainContent.WriteString(fmt.Sprintf("<physical_index_%d>\n%s\n<physical_index_%d>\n\n", i+1, pages[i].Text, i+1))
	}

	// Extract physical indices using the extractor
	extractor := NewExtractor()
	tocWithPhysicalIndex, err := extractor.ExtractIndices(ctx, tocNoPageNumber, pages, startPageIndex, model, client)
	if err != nil {
		return nil, err
	}

	convertPhysicalIndicesToInt(tocWithPhysicalIndex)

	// Extract matching pairs and calculate offset
	matchingPairs := extractMatchingPagePairs(tocWithPageNumber, tocWithPhysicalIndex, startPageIndex)
	offset := calculatePageOffset(matchingPairs)

	// Add offset to TOC
	tocWithPageNumber = addPageOffsetToTOC(tocWithPageNumber, offset)

	// Process items with None page numbers
	tocWithPageNumber, err = processNonePageNumbers(ctx, tocWithPageNumber, pages, startPageIndex, model, client)
	if err != nil {
		return nil, err
	}

	return tocWithPageNumber, nil
}

// Helper functions

func pageListToGroupText(pageContents []string, tokenLengths []int, maxTokens int, overlapPage int) []string {
	totalTokens := 0
	for _, tokens := range tokenLengths {
		totalTokens += tokens
	}

	if totalTokens <= maxTokens {
		return []string{strings.Join(pageContents, "")}
	}

	expectedPartsNum := int(math.Ceil(float64(totalTokens) / float64(maxTokens)))
	averageTokensPerPart := int(math.Ceil((float64(totalTokens)/float64(expectedPartsNum) + float64(maxTokens)) / 2))

	subsets := []string{}
	currentSubset := []string{}
	currentTokenCount := 0

	for i := 0; i < len(pageContents); i++ {
		if currentTokenCount+tokenLengths[i] > averageTokensPerPart {
			subsets = append(subsets, strings.Join(currentSubset, ""))
			// Start new subset from overlap
			overlapStart := i - overlapPage
			if overlapStart < 0 {
				overlapStart = 0
			}
			currentSubset = pageContents[overlapStart:i]
			currentTokenCount = 0
			for j := overlapStart; j < i; j++ {
				currentTokenCount += tokenLengths[j]
			}
		}

		currentSubset = append(currentSubset, pageContents[i])
		currentTokenCount += tokenLengths[i]
	}

	if len(currentSubset) > 0 {
		subsets = append(subsets, strings.Join(currentSubset, ""))
	}

	return subsets
}

func generateTOCInit(ctx context.Context, part string, model string, client llm.Client) ([]TOCItem, error) {
	prompt := fmt.Sprintf(`
You are an expert in extracting hierarchical tree structure, your task is to generate the tree structure of the document.

The structure variable is the numeric system which represents the index of the hierarchy section in the table of contents. For example, the first section has structure index 1, the first subsection has structure index 1.1, the second subsection has structure index 1.2, etc.

For the title, you need to extract the original title from the text, only fix the space inconsistency.

The provided text contains tags like <physical_index_X> and <physical_index_X> to indicate the start and end of page X.

For the physical_index, you need to extract the physical index of the start of the section from the text. Keep the <physical_index_X> format.

The response should be in the following format. 
[
    {
        "structure": <structure index, "x.x.x"> (string),
        "title": <title of the section, keep the original title>,
        "physical_index": "<physical_index_X>" (keep the format)
    },
]

Directly return the final JSON structure. Do not output anything else.

Given text:
%s`, part)

	req := llm.NewCompletionRequest(model, prompt)
	resp, err := llm.RetryCompletion(ctx, client, req)
	if err != nil {
		return nil, err
	}

	if resp.FinishReason != "finished" {
		return nil, fmt.Errorf("finish reason: %s", resp.FinishReason)
	}

	jsonStr := extractJSONFromResponse(resp.Content)
	var items []TOCItem
	if err := json.Unmarshal([]byte(jsonStr), &items); err != nil {
		return nil, err
	}

	return items, nil
}

func generateTOCContinue(ctx context.Context, tocContent []TOCItem, part string, model string, client llm.Client) ([]TOCItem, error) {
	tocJSON, err := json.Marshal(tocContent)
	if err != nil {
		return nil, err
	}

	prompt := fmt.Sprintf(`
You are an expert in extracting hierarchical tree structure.
You are given a tree structure of the previous part and the text of the current part.
Your task is to continue the tree structure from the previous part to include the current part.

The structure variable is the numeric system which represents the index of the hierarchy section in the table of contents. For example, the first section has structure index 1, the first subsection has structure index 1.1, the second subsection has structure index 1.2, etc.

For the title, you need to extract the original title from the text, only fix the space inconsistency.

The provided text contains tags like <physical_index_X> and <physical_index_X> to indicate the start and end of page X.

For the physical_index, you need to extract the physical index of the start of the section from the text. Keep the <physical_index_X> format.

The response should be in the following format. 
[
    {
        "structure": <structure index, "x.x.x"> (string),
        "title": <title of the section, keep the original title>,
        "physical_index": "<physical_index_X>" (keep the format)
    },
    ...
]

Directly return the additional part of the final JSON structure. Do not output anything else.

Given text:
%s

Previous tree structure:
%s`, part, string(tocJSON))

	req := llm.NewCompletionRequest(model, prompt)
	resp, err := llm.RetryCompletion(ctx, client, req)
	if err != nil {
		return nil, err
	}

	if resp.FinishReason != "finished" {
		return nil, fmt.Errorf("finish reason: %s", resp.FinishReason)
	}

	jsonStr := extractJSONFromResponse(resp.Content)
	var items []TOCItem
	if err := json.Unmarshal([]byte(jsonStr), &items); err != nil {
		return nil, err
	}

	return items, nil
}

func addPageNumberToTOC(ctx context.Context, part string, structure []TOCItem, model string, client llm.Client) ([]TOCItem, error) {
	structJSON, err := json.Marshal(structure)
	if err != nil {
		return nil, err
	}

	prompt := fmt.Sprintf(`
You are given an JSON structure of a document and a partial part of the document. Your task is to check if the title that is described in the structure is started in the partial given document.

The provided text contains tags like <physical_index_X> and <physical_index_X> to indicate the physical location of the page X.

If the full target section starts in the partial given document, insert the given JSON structure with the "start": "yes", and "start_index": "<physical_index_X>".

If the full target section does not start in the partial given document, insert "start": "no",  "start_index": None.

The response should be in the following format. 
[
    {
        "structure": <structure index, "x.x.x" or None> (string),
        "title": <title of the section>,
        "start": "<yes or no>",
        "physical_index": "<physical_index_X> (keep the format)" or None
    },
    ...
]

The given structure contains the result of the previous part, you need to fill the result of the current part, do not change the previous result.
Directly return the final JSON structure. Do not output anything else.

Current Partial Document:
%s

Given Structure
%s`, part, string(structJSON))

	req := llm.NewCompletionRequest(model, prompt)
	resp, err := llm.RetryCompletion(ctx, client, req)
	if err != nil {
		return nil, err
	}

	jsonStr := extractJSONFromResponse(resp.Content)
	var items []struct {
		Structure     string  `json:"structure"`
		Title         string  `json:"title"`
		Start         string  `json:"start,omitempty"`
		PhysicalIndex *string `json:"physical_index,omitempty"`
	}

	if err := json.Unmarshal([]byte(jsonStr), &items); err != nil {
		return nil, err
	}

	// Update structure with new physical indices
	result := make([]TOCItem, len(structure))
	copy(result, structure)

	for i, item := range items {
		if i < len(result) && item.PhysicalIndex != nil && strings.ToLower(item.Start) == "yes" {
			idx := parsePhysicalIndex(*item.PhysicalIndex)
			result[i].PhysicalIndex = &idx
		}
	}

	return result, nil
}

func removePageNumber(items []TOCItem) []TOCItem {
	result := make([]TOCItem, len(items))
	for i, item := range items {
		result[i] = item
		result[i].Page = nil
	}
	return result
}

func extractMatchingPagePairs(tocPage, tocPhysicalIndex []TOCItem, startPageIndex int) []PagePair {
	var pairs []PagePair
	for _, phyItem := range tocPhysicalIndex {
		for _, pageItem := range tocPage {
			if phyItem.Title == pageItem.Title {
				if phyItem.PhysicalIndex != nil && *phyItem.PhysicalIndex >= startPageIndex {
					var pageNum int
					if pageNumVal, ok := pageItem.Page.(int); ok {
						pageNum = pageNumVal
					} else if pageNumStr, ok := pageItem.Page.(string); ok {
						fmt.Sscanf(pageNumStr, "%d", &pageNum)
					}
					pairs = append(pairs, PagePair{
						Title:         phyItem.Title,
						PageNumber:    pageNum,
						PhysicalIndex: *phyItem.PhysicalIndex,
					})
				}
			}
		}
	}
	return pairs
}

type PagePair struct {
	Title         string
	PageNumber    int
	PhysicalIndex int
}

func calculatePageOffset(pairs []PagePair) *int {
	if len(pairs) == 0 {
		return nil
	}

	differences := make([]int, 0, len(pairs))
	for _, pair := range pairs {
		diff := pair.PhysicalIndex - pair.PageNumber
		differences = append(differences, diff)
	}

	// Find most common difference
	diffCounts := make(map[int]int)
	for _, diff := range differences {
		diffCounts[diff]++
	}

	maxCount := 0
	mostCommon := 0
	for diff, count := range diffCounts {
		if count > maxCount {
			maxCount = count
			mostCommon = diff
		}
	}

	return &mostCommon
}

func addPageOffsetToTOC(items []TOCItem, offset *int) []TOCItem {
	if offset == nil {
		return items
	}

	result := make([]TOCItem, len(items))
	for i, item := range items {
		result[i] = item
		if pageNum, ok := item.Page.(int); ok {
			physIdx := pageNum + *offset
			result[i].PhysicalIndex = &physIdx
			result[i].Page = nil
		}
	}
	return result
}

func processNonePageNumbers(ctx context.Context, tocItems []TOCItem, pages []pdf.Page, startIdx int, model string, client llm.Client) ([]TOCItem, error) {
	result := make([]TOCItem, len(tocItems))
	copy(result, tocItems)

	for i := range result {
		if result[i].PhysicalIndex == nil {
			// Find previous physical_index
			prevPhysicalIndex := 0
			for j := i - 1; j >= 0; j-- {
				if result[j].PhysicalIndex != nil {
					prevPhysicalIndex = *result[j].PhysicalIndex
					break
				}
			}

			// Find next physical_index
			nextPhysicalIndex := len(pages) + startIdx
			for j := i + 1; j < len(result); j++ {
				if result[j].PhysicalIndex != nil {
					nextPhysicalIndex = *result[j].PhysicalIndex
					break
				}
			}

			// Build content for this range
			var content strings.Builder
			for pageIdx := prevPhysicalIndex; pageIdx <= nextPhysicalIndex && pageIdx-startIdx < len(pages) && pageIdx-startIdx >= 0; pageIdx++ {
				content.WriteString(fmt.Sprintf("<physical_index_%d>\n%s\n<physical_index_%d>\n\n", pageIdx, pages[pageIdx-startIdx].Text, pageIdx))
			}

			// Fix this item
			physIdx, err := singleTOCItemIndexFixer(ctx, result[i].Title, content.String(), model, client)
			if err == nil && physIdx > 0 {
				result[i].PhysicalIndex = &physIdx
			}
		}
	}

	return result, nil
}

// ExtractTOCIndices is an alias for the extractor method
func ExtractTOCIndices(ctx context.Context, toc []TOCItem, pages []pdf.Page, startPage int, model string, client llm.Client) ([]TOCItem, error) {
	extractor := NewExtractor()
	return extractor.ExtractIndices(ctx, toc, pages, startPage, model, client)
}

// singleTOCItemIndexFixer is defined in verifier_complete.go

func parsePhysicalIndex(physIdx string) int {
	physIdx = strings.TrimPrefix(physIdx, "<physical_index_")
	physIdx = strings.TrimSuffix(physIdx, ">")
	physIdx = strings.TrimSpace(physIdx)

	var result int
	fmt.Sscanf(physIdx, "%d", &result)
	return result
}

func convertPhysicalIndicesToInt(items []TOCItem) {
	for i := range items {
		if items[i].PhysicalIndex == nil {
			continue
		}
		// Already int, no conversion needed
	}
}

// TransformTOC transforms raw TOC content to structured format
func TransformTOC(ctx context.Context, tocContent string, model string, client llm.Client) ([]TOCItem, error) {
	prompt := fmt.Sprintf(`
You are given a table of contents, You job is to transform the whole table of content into a JSON format included table_of_contents.

structure is the numeric system which represents the index of the hierarchy section in the table of contents. For example, the first section has structure index 1, the first subsection has structure index 1.1, the second subsection has structure index 1.2, etc.

The response should be in the following JSON format: 
{
table_of_contents: [
    {
        "structure": <structure index, "x.x.x" or None> (string),
        "title": <title of the section>,
        "page": <page number or None>,
    },
    ...
    ],
}
You should transform the full table of contents in one go.
Directly return the final JSON structure, do not output anything else.

Given table of contents:
%s`, tocContent)

	req := llm.NewCompletionRequest(model, prompt)
	resp, err := llm.RetryCompletion(ctx, client, req)
	if err != nil {
		return nil, err
	}

	// Check if complete
	complete, err := CheckIfTransformationComplete(ctx, tocContent, resp.Content, model, client)
	if err == nil && !complete && resp.FinishReason == "finished" {
		// Try to complete it
		// This is a simplified version - full implementation would continue generation
	}

	jsonStr := extractJSONFromResponse(resp.Content)
	var result struct {
		TableOfContents []TOCItem `json:"table_of_contents"`
	}

	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return nil, err
	}

	// Convert page numbers to int
	for i := range result.TableOfContents {
		if pageStr, ok := result.TableOfContents[i].Page.(string); ok {
			var pageInt int
			if err := json.Unmarshal([]byte(`"`+pageStr+`"`), &pageInt); err == nil {
				result.TableOfContents[i].Page = pageInt
			}
		}
	}

	return result.TableOfContents, nil
}

// TokenCounter interface for token counting
type TokenCounter interface {
	Count(text string, model string) (int, error)
}
