/*-------------------------------------------------------------------------
 *
 * meta_processor.go
 *    toc module implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/toc/meta_processor.go
 *
 *-------------------------------------------------------------------------
 */

package toc

import (
	"context"
	"fmt"

	"github.com/neurondb/pageindex/internal/llm"
	"github.com/neurondb/pageindex/internal/pdf"
)

// MetaProcessor orchestrates TOC processing with verification and retry logic
type MetaProcessor struct {
	client    llm.Client
	tokenizer TokenCounter
}

// NewMetaProcessor creates a new meta processor
func NewMetaProcessor(client llm.Client, tokenizer TokenCounter) *MetaProcessor {
	return &MetaProcessor{
		client:    client,
		tokenizer: tokenizer,
	}
}

// ProcessOptions contains options for meta processing
type ProcessOptions struct {
	Model               string
	TOCCheckPageNum     int
	MaxPageNumEachNode  int
	MaxTokenNumEachNode int
}

// Process processes TOC with the specified mode
func (mp *MetaProcessor) Process(ctx context.Context, pages []pdf.Page, mode string, tocContent string, tocPageList []int, startIndex int, opt *ProcessOptions) ([]TOCItem, error) {
	var tocWithPageNumber []TOCItem
	var err error

	switch mode {
	case "process_toc_with_page_numbers":
		tocWithPageNumber, err = ProcessTOCWithPageNumbers(ctx, tocContent, tocPageList, pages, opt.TOCCheckPageNum, opt.Model, mp.client)
	case "process_toc_no_page_numbers":
		tocWithPageNumber, err = ProcessTOCNoPageNumbers(ctx, tocContent, tocPageList, pages, startIndex, opt.Model, 20000, mp.client, mp.tokenizer)
	default:
		tocWithPageNumber, err = ProcessNoTOC(ctx, pages, startIndex, opt.Model, 20000, mp.client, mp.tokenizer)
	}

	if err != nil {
		return nil, err
	}

	// Filter out items without physical_index
	filtered := make([]TOCItem, 0, len(tocWithPageNumber))
	for _, item := range tocWithPageNumber {
		if item.PhysicalIndex != nil {
			filtered = append(filtered, item)
		}
	}
	tocWithPageNumber = filtered

	// Validate and truncate physical indices
	tocWithPageNumber = validateAndTruncatePhysicalIndices(tocWithPageNumber, len(pages), startIndex)

	// Verify TOC accuracy
	accuracy, incorrectResults, err := VerifyTOC(ctx, pages, tocWithPageNumber, startIndex, opt.Model, mp.client)
	if err != nil {
		return nil, err
	}

	if accuracy == 1.0 && len(incorrectResults) == 0 {
		return tocWithPageNumber, nil
	}

	if accuracy > 0.6 && len(incorrectResults) > 0 {
		// Fix incorrect TOC items
		tocWithPageNumber, err = FixIncorrectTOCWithRetries(ctx, tocWithPageNumber, pages, incorrectResults, startIndex, 3, opt.Model, mp.client)
		if err != nil {
			return nil, err
		}
		return tocWithPageNumber, nil
	}

	// Fallback to different mode
	if mode == "process_toc_with_page_numbers" {
		return mp.Process(ctx, pages, "process_toc_no_page_numbers", tocContent, tocPageList, startIndex, opt)
	} else if mode == "process_toc_no_page_numbers" {
		return mp.Process(ctx, pages, "process_no_toc", "", nil, startIndex, opt)
	}

	return nil, fmt.Errorf("processing failed")
}

// validateAndTruncatePhysicalIndices validates and truncates physical indices
func validateAndTruncatePhysicalIndices(items []TOCItem, pageListLength, startIndex int) []TOCItem {
	maxAllowedPage := pageListLength + startIndex - 1
	result := make([]TOCItem, 0, len(items))

	for _, item := range items {
		if item.PhysicalIndex != nil && *item.PhysicalIndex > maxAllowedPage {
			// Set to nil instead of truncating
			item.PhysicalIndex = nil
		}
		if item.PhysicalIndex != nil {
			result = append(result, item)
		}
	}

	return result
}
