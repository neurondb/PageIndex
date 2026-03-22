/*-------------------------------------------------------------------------
 *
 * checker.go
 *    toc module implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/toc/checker.go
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

// CheckTOC checks for TOC and returns result
func CheckTOC(ctx context.Context, pages []pdf.Page, opt *CheckTOCOptions, client llm.Client, tokenizer TokenCounter) (*CheckTOCResult, error) {
	// Find TOC pages starting from page 0
	findOpts := &FindTOCOptions{
		Model:    opt.Model,
		MaxPages: opt.TOCCheckPageNum,
	}

	tocPageList, err := findTOCPagesInternal(ctx, pages, 0, findOpts, client)
	if err != nil {
		return nil, err
	}

	if len(tocPageList) == 0 {
		return &CheckTOCResult{
			TOCContent:          "",
			TOCPageList:         []int{},
			PageIndexGivenInTOC: false,
		}, nil
	}

	// Extract TOC content
	tocContent, hasPageIndex, err := ExtractTOC(ctx, pages, tocPageList, opt.Model, client)
	if err != nil {
		return nil, err
	}

	if hasPageIndex {
		return &CheckTOCResult{
			TOCContent:          tocContent,
			TOCPageList:         tocPageList,
			PageIndexGivenInTOC: true,
		}, nil
	}

	// Try to find additional TOC pages with page numbers
	currentStartIndex := tocPageList[len(tocPageList)-1] + 1

	for !hasPageIndex && currentStartIndex < len(pages) && currentStartIndex < opt.TOCCheckPageNum {
		additionalTOCPages, err := findTOCPagesInternal(ctx, pages, currentStartIndex, findOpts, client)
		if err != nil {
			break
		}

		if len(additionalTOCPages) == 0 {
			break
		}

		additionalTOCContent, additionalHasPageIndex, err := ExtractTOC(ctx, pages, additionalTOCPages, opt.Model, client)
		if err != nil {
			break
		}

		if additionalHasPageIndex {
			return &CheckTOCResult{
				TOCContent:          additionalTOCContent,
				TOCPageList:         additionalTOCPages,
				PageIndexGivenInTOC: true,
			}, nil
		}

		currentStartIndex = additionalTOCPages[len(additionalTOCPages)-1] + 1
	}

	return &CheckTOCResult{
		TOCContent:          tocContent,
		TOCPageList:         tocPageList,
		PageIndexGivenInTOC: false,
	}, nil
}

// CheckTOCOptions contains options for checking TOC
type CheckTOCOptions struct {
	Model           string
	TOCCheckPageNum int
}

// CheckTOCResult contains the result of TOC checking
type CheckTOCResult struct {
	TOCContent          string
	TOCPageList         []int
	PageIndexGivenInTOC bool
}

// ExtractTOC extracts TOC content and checks for page numbers
func ExtractTOC(ctx context.Context, pages []pdf.Page, tocPages []int, model string, client llm.Client) (string, bool, error) {
	var tocContent strings.Builder
	for _, pageNum := range tocPages {
		if pageNum > 0 && pageNum <= len(pages) {
			tocContent.WriteString(pages[pageNum-1].Text)
			tocContent.WriteString("\n")
		}
	}

	content := transformDotsToColon(tocContent.String())
	hasPageIndex, err := detectPageIndex(ctx, content, model, client)
	if err != nil {
		return "", false, err
	}

	return content, hasPageIndex, nil
}

func transformDotsToColon(text string) string {
	// Replace 5+ consecutive dots with colon
	re := regexp.MustCompile(`\.{5,}`)
	text = re.ReplaceAllString(text, ": ")
	// Handle dots separated by spaces
	re = regexp.MustCompile(`(?:\. ){5,}\.?`)
	text = re.ReplaceAllString(text, ": ")
	return text
}

func detectPageIndex(ctx context.Context, tocContent string, model string, client llm.Client) (bool, error) {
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
