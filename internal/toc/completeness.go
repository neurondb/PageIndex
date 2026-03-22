/*-------------------------------------------------------------------------
 *
 * completeness.go
 *    toc module implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/toc/completeness.go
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
)

// CheckIfExtractionComplete checks if TOC extraction is complete
func CheckIfExtractionComplete(ctx context.Context, content, toc string, model string, client llm.Client) (bool, error) {
	prompt := fmt.Sprintf(`
You are given a partial document and a table of contents.
Your job is to check if the table of contents is complete, which it contains all the main sections in the partial document.

Reply format:
{
    "thinking": <why do you think the table of contents is complete or not>
    "completed": "yes" or "no"
}
Directly return the final JSON structure. Do not output anything else.

Document:
%s

Table of contents:
%s`, content, toc)

	req := llm.NewCompletionRequest(model, prompt)
	resp, err := llm.RetryCompletion(ctx, client, req)
	if err != nil {
		return false, err
	}

	jsonStr := extractJSONFromResponse(resp.Content)
	var result struct {
		Completed string `json:"completed"`
	}

	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return false, err
	}

	return strings.ToLower(result.Completed) == "yes", nil
}

// CheckIfTransformationComplete checks if TOC transformation is complete
func CheckIfTransformationComplete(ctx context.Context, rawTOC, transformedTOC string, model string, client llm.Client) (bool, error) {
	prompt := fmt.Sprintf(`
You are given a raw table of contents and a transformed table of contents.
Your job is to check if the transformed table of contents is complete.

Reply format:
{
    "thinking": <why do you think the cleaned table of contents is complete or not>
    "completed": "yes" or "no"
}
Directly return the final JSON structure. Do not output anything else.

Raw table of contents:
%s

Transformed table of contents:
%s`, rawTOC, transformedTOC)

	req := llm.NewCompletionRequest(model, prompt)
	resp, err := llm.RetryCompletion(ctx, client, req)
	if err != nil {
		return false, err
	}

	jsonStr := extractJSONFromResponse(resp.Content)
	var result struct {
		Completed string `json:"completed"`
	}

	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return false, err
	}

	return strings.ToLower(result.Completed) == "yes", nil
}

// ExtractTOCContent extracts TOC content from pages
func ExtractTOCContent(ctx context.Context, pages []string, model string, client llm.Client) (string, error) {
	content := strings.Join(pages, "\n")

	prompt := fmt.Sprintf(`
Extract the table of contents from the following text.
Return only the table of contents content, nothing else.

Text:
%s`, content)

	req := llm.NewCompletionRequest(model, prompt)
	resp, err := llm.RetryCompletion(ctx, client, req)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(resp.Content), nil
}

// extractJSONFromResponse extracts JSON from LLM response
func extractJSONFromResponse(content string) string {
	startIdx := strings.Index(content, "```json")
	if startIdx != -1 {
		startIdx += 7
		content = content[startIdx:]
	}

	endIdx := strings.LastIndex(content, "```")
	if endIdx != -1 {
		content = content[:endIdx]
	}

	content = strings.ReplaceAll(content, "None", "null")
	content = strings.ReplaceAll(content, "\n", " ")
	content = strings.TrimSpace(content)

	return content
}
