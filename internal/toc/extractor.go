/*-------------------------------------------------------------------------
 *
 * extractor.go
 *    toc module implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/toc/extractor.go
 *
 *-------------------------------------------------------------------------
 */

package toc

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/neurondb/pageindex/internal/llm"
	"github.com/neurondb/pageindex/internal/pdf"
)

// Extractor implements TOC extraction
type Extractor struct{}

// NewExtractor creates a new TOC extractor
func NewExtractor() *Extractor {
	return &Extractor{}
}

// Extract extracts TOC content from specified pages
func (e *Extractor) Extract(ctx context.Context, pages []pdf.Page, tocPages []int, model string, client llm.Client) (string, bool, error) {
	var tocContent strings.Builder
	for _, pageNum := range tocPages {
		if pageNum > 0 && pageNum <= len(pages) {
			tocContent.WriteString(pages[pageNum-1].Text)
			tocContent.WriteString("\n")
		}
	}

	content := e.transformDotsToColon(tocContent.String())
	hasPageIndex, err := e.detectPageIndex(ctx, content, model, client)
	if err != nil {
		return "", false, err
	}

	return content, hasPageIndex, nil
}

// Transform converts raw TOC content to structured format
func (e *Extractor) Transform(ctx context.Context, tocContent string, model string, client llm.Client) ([]TOCItem, error) {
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
		return nil, fmt.Errorf("failed to transform TOC: %w", err)
	}

	// Extract JSON
	jsonStr := extractJSONFromResponse(resp.Content)
	var result struct {
		TableOfContents []TOCItem `json:"table_of_contents"`
	}

	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return nil, fmt.Errorf("failed to parse TOC JSON: %w", err)
	}

	// Title is already a string, no conversion needed

	return result.TableOfContents, nil
}

// ExtractIndices maps TOC items to physical page numbers
func (e *Extractor) ExtractIndices(ctx context.Context, toc []TOCItem, pages []pdf.Page, startPage int, model string, client llm.Client) ([]TOCItem, error) {
	// Build content with physical index tags
	var content strings.Builder
	for i := startPage; i < startPage+len(pages) && i <= len(pages); i++ {
		content.WriteString(fmt.Sprintf("<physical_index_%d>\n", i))
		content.WriteString(pages[i-1].Text)
		content.WriteString(fmt.Sprintf("\n<physical_index_%d>\n\n", i))
	}

	tocJSON, err := json.Marshal(toc)
	if err != nil {
		return nil, err
	}

	prompt := fmt.Sprintf(`
You are given a table of contents in a json format and several pages of a document, your job is to add the physical_index to the table of contents in the json format.

The provided pages contains tags like <physical_index_X> and <physical_index_X> to indicate the physical location of the page X.

The structure variable is the numeric system which represents the index of the hierarchy section in the table of contents. For example, the first section has structure index 1, the first subsection has structure index 1.1, the second subsection has structure index 1.2, etc.

The response should be in the following JSON format: 
[
    {
        "structure": <structure index, "x.x.x" or None> (string),
        "title": <title of the section>,
        "physical_index": "<physical_index_X>" (keep the format)
    },
    ...
]

Only add the physical_index to the sections that are in the provided pages.
If the section is not in the provided pages, do not add the physical_index to it.
Directly return the final JSON structure. Do not output anything else.

Table of contents:
%s

Document pages:
%s`, string(tocJSON), content.String())

	req := llm.NewCompletionRequest(model, prompt)
	resp, err := llm.RetryCompletion(ctx, client, req)
	if err != nil {
		return nil, fmt.Errorf("failed to extract TOC indices: %w", err)
	}

	jsonStr := extractJSONFromResponse(resp.Content)
	var result []TOCItem
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return nil, fmt.Errorf("failed to parse TOC indices JSON: %w", err)
	}

	return result, nil
}

func (e *Extractor) transformDotsToColon(text string) string {
	// Replace 5+ consecutive dots with colon
	re := regexp.MustCompile(`\.{5,}`)
	text = re.ReplaceAllString(text, ": ")
	// Handle dots separated by spaces
	re = regexp.MustCompile(`(?:\. ){5,}\.?`)
	text = re.ReplaceAllString(text, ": ")
	return text
}

func (e *Extractor) detectPageIndex(ctx context.Context, tocContent string, model string, client llm.Client) (bool, error) {
	prompt := fmt.Sprintf(`
You will be given a table of contents.

Your job is to detect if there are page numbers/indices given within the table of contents.

Given text: %s

Reply format:
{
    "thinking": <why do you think there are page numbers/indices given within the table of contents>
    "page_index_given_in_toc": "<yes or no>"
}

Directly return the final JSON structure. Do not output anything else.`, tocContent)

	req := llm.NewCompletionRequest(model, prompt)
	resp, err := llm.RetryCompletion(ctx, client, req)
	if err != nil {
		return false, err
	}

	jsonStr := extractJSONFromResponse(resp.Content)
	var result struct {
		PageIndexGivenInTOC string `json:"page_index_given_in_toc"`
	}

	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return false, err
	}

	return strings.ToLower(result.PageIndexGivenInTOC) == "yes", nil
}

// extractJSONFromResponse is defined in completeness.go
