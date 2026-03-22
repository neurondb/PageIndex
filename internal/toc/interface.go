/*-------------------------------------------------------------------------
 *
 * interface.go
 *    toc module implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/toc/interface.go
 *
 *-------------------------------------------------------------------------
 */

package toc

import (
	"context"

	"github.com/neurondb/pageindex/internal/llm"
	"github.com/neurondb/pageindex/internal/pdf"
)

// Processor defines the interface for TOC processing
type Processor interface {
	Detect(ctx context.Context, pages []pdf.Page, startPage, maxPages int, model string, client llm.Client) ([]int, error)
	Extract(ctx context.Context, pages []pdf.Page, tocPages []int, model string, client llm.Client) ([]TOCItem, error)
	Verify(ctx context.Context, pages []pdf.Page, items []TOCItem, startIndex int, model string, client llm.Client) (VerificationResult, error)
}
