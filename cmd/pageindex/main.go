/*-------------------------------------------------------------------------
 *
 * main.go
 *    PageIndex CLI entry point for processing PDF and Markdown documents
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    cmd/pageindex/main.go
 *
 *-------------------------------------------------------------------------
 */

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/neurondb/pageindex/pkg/pageindex"
)

func main() {
	var (
		pdfPath               = flag.String("pdf_path", "", "Path to the PDF file")
		mdPath                = flag.String("md_path", "", "Path to the Markdown file")
		model                 = flag.String("model", "", "Model to use (overrides config.yaml)")
		tocCheckPages         = flag.Int("toc-check-pages", 0, "Number of pages to check for table of contents (PDF only)")
		maxPagesPerNode       = flag.Int("max-pages-per-node", 0, "Maximum number of pages per node (PDF only)")
		maxTokensPerNode      = flag.Int("max-tokens-per-node", 0, "Maximum number of tokens per node (PDF only)")
		ifAddNodeID           = flag.String("if-add-node-id", "", "Whether to add node id to the node (yes/no)")
		ifAddNodeSummary      = flag.String("if-add-node-summary", "", "Whether to add summary to the node (yes/no)")
		ifAddDocDescription   = flag.String("if-add-doc-description", "", "Whether to add doc description to the doc (yes/no)")
		ifAddNodeText         = flag.String("if-add-node-text", "", "Whether to add text to the node (yes/no)")
		ifThinning            = flag.String("if-thinning", "no", "Whether to apply tree thinning for markdown (markdown only, yes/no)")
		thinningThreshold     = flag.Int("thinning-threshold", 0, "Minimum token threshold for thinning (markdown only)")
		summaryTokenThreshold = flag.Int("summary-token-threshold", 0, "Token threshold for generating summaries (markdown only)")
		outputDir             = flag.String("output-dir", "./results", "Directory to save output files")
	)

	flag.Parse()

	// Validate that exactly one file type is specified
	if *pdfPath == "" && *mdPath == "" {
		fmt.Fprintf(os.Stderr, "Error: Either --pdf_path or --md_path must be specified\n")
		os.Exit(1)
	}
	if *pdfPath != "" && *mdPath != "" {
		fmt.Fprintf(os.Stderr, "Error: Only one of --pdf_path or --md_path can be specified\n")
		os.Exit(1)
	}

	var doc *pageindex.Document
	var err error
	var outputFile string

	if *pdfPath != "" {
		// Validate PDF file
		if !strings.HasSuffix(strings.ToLower(*pdfPath), ".pdf") {
			fmt.Fprintf(os.Stderr, "Error: PDF file must have .pdf extension\n")
			os.Exit(1)
		}
		if _, err := os.Stat(*pdfPath); err != nil {
			fmt.Fprintf(os.Stderr, "Error: PDF file not found: %s\n", *pdfPath)
			os.Exit(1)
		}

		// Build options
		var opts []pageindex.Option
		if *model != "" {
			opts = append(opts, pageindex.WithModel(*model))
		}
		if *tocCheckPages > 0 {
			opts = append(opts, pageindex.WithTOCCheckPages(*tocCheckPages))
		}
		if *maxPagesPerNode > 0 {
			opts = append(opts, pageindex.WithMaxPagesPerNode(*maxPagesPerNode))
		}
		if *maxTokensPerNode > 0 {
			opts = append(opts, pageindex.WithMaxTokensPerNode(*maxTokensPerNode))
		}
		if *ifAddNodeID != "" {
			opts = append(opts, pageindex.WithAddNodeID(*ifAddNodeID == "yes"))
		}
		if *ifAddNodeSummary != "" {
			opts = append(opts, pageindex.WithAddNodeSummary(*ifAddNodeSummary == "yes"))
		}
		if *ifAddDocDescription != "" {
			opts = append(opts, pageindex.WithAddDocDescription(*ifAddDocDescription == "yes"))
		}
		if *ifAddNodeText != "" {
			opts = append(opts, pageindex.WithAddNodeText(*ifAddNodeText == "yes"))
		}

		// Process the PDF
		doc, err = pageindex.BuildFromPDF(*pdfPath, opts...)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error processing PDF: %v\n", err)
			os.Exit(1)
		}

		// Generate output filename
		pdfName := strings.TrimSuffix(filepath.Base(*pdfPath), ".pdf")
		pdfName = strings.TrimSuffix(pdfName, ".PDF")
		outputFile = filepath.Join(*outputDir, pdfName+"_structure.json")

	} else if *mdPath != "" {
		// Validate Markdown file
		if !strings.HasSuffix(strings.ToLower(*mdPath), ".md") &&
			!strings.HasSuffix(strings.ToLower(*mdPath), ".markdown") {
			fmt.Fprintf(os.Stderr, "Error: Markdown file must have .md or .markdown extension\n")
			os.Exit(1)
		}
		if _, err := os.Stat(*mdPath); err != nil {
			fmt.Fprintf(os.Stderr, "Error: Markdown file not found: %s\n", *mdPath)
			os.Exit(1)
		}

		// Build options
		var opts []pageindex.Option
		if *model != "" {
			opts = append(opts, pageindex.WithModel(*model))
		}
		if *ifAddNodeID != "" {
			opts = append(opts, pageindex.WithAddNodeID(*ifAddNodeID == "yes"))
		}
		if *ifAddNodeSummary != "" {
			opts = append(opts, pageindex.WithAddNodeSummary(*ifAddNodeSummary == "yes"))
		}
		if *ifAddDocDescription != "" {
			opts = append(opts, pageindex.WithAddDocDescription(*ifAddDocDescription == "yes"))
		}
		if *ifAddNodeText != "" {
			opts = append(opts, pageindex.WithAddNodeText(*ifAddNodeText == "yes"))
		}
		if *ifThinning != "" {
			opts = append(opts, pageindex.WithThinning(*ifThinning == "yes"))
		}
		if *thinningThreshold > 0 {
			opts = append(opts, pageindex.WithMinTokenThreshold(*thinningThreshold))
		}
		if *summaryTokenThreshold > 0 {
			opts = append(opts, pageindex.WithSummaryTokenThreshold(*summaryTokenThreshold))
		}

		// Process the markdown
		doc, err = pageindex.BuildFromMarkdown(*mdPath, opts...)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error processing Markdown: %v\n", err)
			os.Exit(1)
		}

		// Generate output filename
		mdName := strings.TrimSuffix(filepath.Base(*mdPath), ".md")
		mdName = strings.TrimSuffix(mdName, ".markdown")
		mdName = strings.TrimSuffix(mdName, ".MD")
		mdName = strings.TrimSuffix(mdName, ".MARKDOWN")
		outputFile = filepath.Join(*outputDir, mdName+"_structure.json")
	}

	// Save results
	fmt.Println("Parsing done, saving to file...")

	// Create output directory if it doesn't exist
	if err := os.MkdirAll(*outputDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating output directory: %v\n", err)
		os.Exit(1)
	}

	// Write JSON output
	jsonData, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error marshaling JSON: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile(outputFile, jsonData, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing output file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Tree structure saved to: %s\n", outputFile)
}
