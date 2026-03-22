/*-------------------------------------------------------------------------
 *
 * utils.go
 *    Utility functions
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/pdf/utils.go
 *
 *-------------------------------------------------------------------------
 */

package pdf

import (
	"fmt"
	"strings"

	"github.com/neurondb/pageindex/internal/tokenizer"
)

// GetPageTokens counts tokens for each page
func GetPageTokens(pages []Page, model string, tok tokenizer.Tokenizer) []Page {
	result := make([]Page, len(pages))
	for i, page := range pages {
		tokenCount, err := tok.Count(page.Text, model)
		if err != nil {
			// On error, set to 0
			tokenCount = 0
		}
		result[i] = Page{
			Text:       page.Text,
			TokenCount: tokenCount,
		}
	}
	return result
}

// GetTextOfPagesWithLabels extracts text from pages with physical index labels
func GetTextOfPagesWithLabels(pages []Page, startPage, endPage int) string {
	var sb strings.Builder
	for i := startPage - 1; i < endPage && i < len(pages); i++ {
		sb.WriteString(fmt.Sprintf("<physical_index_%d>\n", i+1))
		sb.WriteString(pages[i].Text)
		sb.WriteString(fmt.Sprintf("\n<physical_index_%d>\n", i+1))
	}
	return sb.String()
}
