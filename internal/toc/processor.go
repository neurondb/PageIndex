/*-------------------------------------------------------------------------
 *
 * processor.go
 *    toc module implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/toc/processor.go
 *
 *-------------------------------------------------------------------------
 */

package toc

import (
	"context"

	"github.com/neurondb/pageindex/internal/llm"
	"github.com/neurondb/pageindex/internal/pdf"
)

// ProcessorImpl implements the Processor interface
type ProcessorImpl struct {
	detector  *Detector
	extractor *Extractor
	verifier  *Verifier
}

// NewProcessor creates a new TOC processor
func NewProcessor() Processor {
	return &ProcessorImpl{
		detector:  NewDetector(),
		extractor: NewExtractor(),
		verifier:  NewVerifier(),
	}
}

// Detect finds pages that contain table of contents
func (p *ProcessorImpl) Detect(ctx context.Context, pages []pdf.Page, startPage, maxPages int, model string, client llm.Client) ([]int, error) {
	return p.detector.Detect(ctx, pages, startPage, maxPages, model, client)
}

// Extract extracts TOC content and converts it to structured format
func (p *ProcessorImpl) Extract(ctx context.Context, pages []pdf.Page, tocPages []int, model string, client llm.Client) ([]TOCItem, error) {
	// Extract raw TOC content
	content, hasPageIndex, err := p.extractor.Extract(ctx, pages, tocPages, model, client)
	if err != nil {
		return nil, err
	}

	// Transform to structured format
	items, err := p.extractor.Transform(ctx, content, model, client)
	if err != nil {
		return nil, err
	}

	// If TOC has page numbers, extract physical indices
	if hasPageIndex {
		startPage := tocPages[len(tocPages)-1] + 1
		items, err = p.extractor.ExtractIndices(ctx, items, pages, startPage, model, client)
		if err != nil {
			return nil, err
		}
	}

	return items, nil
}

// Verify verifies TOC accuracy
func (p *ProcessorImpl) Verify(ctx context.Context, pages []pdf.Page, items []TOCItem, startIndex int, model string, client llm.Client) (VerificationResult, error) {
	return p.verifier.Verify(ctx, pages, items, startIndex, model, client)
}
