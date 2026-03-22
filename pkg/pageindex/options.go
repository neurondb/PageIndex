// Copyright © 2024–2026 PageIndex contributors.
// SPDX-License-Identifier: MIT

package pageindex

// Option is a functional option applied to document processing (BuildFromPDF, BuildFromMarkdown).
type Option func(*Options)

// Options holds configuration for PDF and Markdown processing. Zero values
// are overridden by config file and environment; Option callbacks override those.
type Options struct {
	Model                 string
	TOCCheckPageNum       int
	MaxPageNumEachNode    int
	MaxTokenNumEachNode   int
	IfAddNodeID           bool
	IfAddNodeSummary      bool
	IfAddDocDescription   bool
	IfAddNodeText         bool
	PDFParser             string
	IfThinning            bool
	MinTokenThreshold     int
	SummaryTokenThreshold int
}

// WithModel sets the LLM model
func WithModel(model string) Option {
	return func(o *Options) {
		o.Model = model
	}
}

// WithTOCCheckPages sets the number of pages to check for TOC
func WithTOCCheckPages(num int) Option {
	return func(o *Options) {
		o.TOCCheckPageNum = num
	}
}

// WithMaxPagesPerNode sets maximum pages per node
func WithMaxPagesPerNode(num int) Option {
	return func(o *Options) {
		o.MaxPageNumEachNode = num
	}
}

// WithMaxTokensPerNode sets maximum tokens per node
func WithMaxTokensPerNode(num int) Option {
	return func(o *Options) {
		o.MaxTokenNumEachNode = num
	}
}

// WithAddNodeID enables/disables node ID generation
func WithAddNodeID(enabled bool) Option {
	return func(o *Options) {
		o.IfAddNodeID = enabled
	}
}

// WithAddNodeSummary enables/disables node summary generation
func WithAddNodeSummary(enabled bool) Option {
	return func(o *Options) {
		o.IfAddNodeSummary = enabled
	}
}

// WithAddDocDescription enables/disables document description generation
func WithAddDocDescription(enabled bool) Option {
	return func(o *Options) {
		o.IfAddDocDescription = enabled
	}
}

// WithAddNodeText enables/disables node text inclusion
func WithAddNodeText(enabled bool) Option {
	return func(o *Options) {
		o.IfAddNodeText = enabled
	}
}

// WithThinning enables/disables tree thinning for markdown
func WithThinning(enabled bool) Option {
	return func(o *Options) {
		o.IfThinning = enabled
	}
}

// WithMinTokenThreshold sets the minimum token threshold for markdown tree thinning.
func WithMinTokenThreshold(threshold int) Option {
	return func(o *Options) {
		o.MinTokenThreshold = threshold
	}
}

// WithSummaryTokenThreshold sets the token threshold below which node text is
// used directly as summary instead of calling the LLM (markdown and PDF).
func WithSummaryTokenThreshold(threshold int) Option {
	return func(o *Options) {
		o.SummaryTokenThreshold = threshold
	}
}
