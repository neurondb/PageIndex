/*-------------------------------------------------------------------------
 *
 * pageindex.go
 *    Public API for PageIndex library
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    pkg/pageindex/pageindex.go
 *
 *-------------------------------------------------------------------------
 */

package pageindex

import (
	"github.com/neurondb/pageindex/internal/config"
)

// BuildFromPDF processes a PDF file and returns a Document tree. It detects
// table-of-contents when present, builds a hierarchical structure, and optionally
// adds node IDs, summaries, and document description via LLM. Path must be a
// valid PDF file path.
func BuildFromPDF(path string, opts ...Option) (*Document, error) {
	// Load configuration
	loader := config.NewLoader()
	cfg, err := loader.Load(nil)
	if err != nil {
		return nil, err
	}

	// Apply user options
	options := &Options{
		Model:                 cfg.Model,
		TOCCheckPageNum:       cfg.TOCCheckPageNum,
		MaxPageNumEachNode:    cfg.MaxPageNumEachNode,
		MaxTokenNumEachNode:   cfg.MaxTokenNumEachNode,
		IfAddNodeID:           cfg.IfAddNodeID,
		IfAddNodeSummary:      cfg.IfAddNodeSummary,
		IfAddDocDescription:   cfg.IfAddDocDescription,
		IfAddNodeText:         cfg.IfAddNodeText,
		PDFParser:             cfg.PDFParser,
		IfThinning:            cfg.IfThinning,
		MinTokenThreshold:     cfg.MinTokenThreshold,
		SummaryTokenThreshold: cfg.SummaryTokenThreshold,
	}

	for _, opt := range opts {
		opt(options)
	}

	// Convert to config.Options
	cfgOpts := &config.Options{
		Model:                 options.Model,
		TOCCheckPageNum:       options.TOCCheckPageNum,
		MaxPageNumEachNode:    options.MaxPageNumEachNode,
		MaxTokenNumEachNode:   options.MaxTokenNumEachNode,
		IfAddNodeID:           options.IfAddNodeID,
		IfAddNodeSummary:      options.IfAddNodeSummary,
		IfAddDocDescription:   options.IfAddDocDescription,
		IfAddNodeText:         options.IfAddNodeText,
		PDFParser:             options.PDFParser,
		IfThinning:            options.IfThinning,
		MinTokenThreshold:     options.MinTokenThreshold,
		SummaryTokenThreshold: options.SummaryTokenThreshold,
	}

	// Create builder and process
	builder, err := NewBuilder(cfgOpts)
	if err != nil {
		return nil, err
	}

	return builder.BuildFromPDF(path)
}

// BuildFromMarkdown processes a Markdown file and returns a Document tree.
// Headings define the hierarchy; optional tree thinning and summaries are
// controlled via options.
func BuildFromMarkdown(path string, opts ...Option) (*Document, error) {
	loader := config.NewLoader()
	cfg, err := loader.Load(nil)
	if err != nil {
		return nil, err
	}

	options := &Options{
		Model:                 cfg.Model,
		IfAddNodeID:           cfg.IfAddNodeID,
		IfAddNodeSummary:      cfg.IfAddNodeSummary,
		IfAddDocDescription:   cfg.IfAddDocDescription,
		IfAddNodeText:         cfg.IfAddNodeText,
		IfThinning:            cfg.IfThinning,
		MinTokenThreshold:     cfg.MinTokenThreshold,
		SummaryTokenThreshold: cfg.SummaryTokenThreshold,
	}

	for _, opt := range opts {
		opt(options)
	}

	cfgOpts := &config.Options{
		Model:                 options.Model,
		IfAddNodeID:           options.IfAddNodeID,
		IfAddNodeSummary:      options.IfAddNodeSummary,
		IfAddDocDescription:   options.IfAddDocDescription,
		IfAddNodeText:         options.IfAddNodeText,
		IfThinning:            options.IfThinning,
		MinTokenThreshold:     options.MinTokenThreshold,
		SummaryTokenThreshold: options.SummaryTokenThreshold,
	}

	builder, err := NewBuilder(cfgOpts)
	if err != nil {
		return nil, err
	}

	return builder.BuildFromMarkdown(path)
}
