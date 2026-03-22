// Copyright © 2024–2026 PageIndex contributors.
// SPDX-License-Identifier: MIT

// Package pageindex provides vectorless, reasoning-based RAG with hierarchical
// tree indexing from PDF and Markdown documents. It builds a structural index
// (table-of-contents style) and supports optional LLM-powered summaries and
// document description.
//
// # Quick Start
//
//	doc, err := pageindex.BuildFromPDF("document.pdf", pageindex.WithModel("gpt-4o"))
//	if err != nil { ... }
//	// doc.Structure contains the root nodes of the tree
//
//	doc, err = pageindex.BuildFromMarkdown("readme.md", pageindex.WithAddNodeID(true))
//	if err != nil { ... }
//
// # Configuration
//
// Options are passed via functional options: WithModel, WithAddNodeSummary,
// WithTOCCheckPages, etc. Configuration can also come from a config.yaml file
// and environment variables (PAGEINDEX_*); options passed to BuildFromPDF or
// BuildFromMarkdown override those sources.
//
// # Version
//
// Release version is available as [Version] (for example `go list` / modules use git tags like v1.0.0).
//
// # API stability
//
// The following are considered stable: BuildFromPDF, BuildFromMarkdown, Document,
// Node, Option, and all With* option constructors. Other exported symbols may
// change in minor releases.
package pageindex
