/*-------------------------------------------------------------------------
 *
 * main.go
 *    Main entry point
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    examples/markdown/main.go
 *
 *-------------------------------------------------------------------------
 */

/*-------------------------------------------------------------------------
 *
 * main.go
 *    Main entry point
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    examples/markdown/main.go
 *
 *-------------------------------------------------------------------------
 */

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/neurondb/pageindex/pkg/pageindex"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run markdown_example.go <path-to-markdown>")
		os.Exit(1)
	}

	mdPath := os.Args[1]

	// Process Markdown with thinning
	doc, err := pageindex.BuildFromMarkdown(
		mdPath,
		pageindex.WithModel("gpt-4o-2024-11-20"),
		pageindex.WithThinning(true),
		pageindex.WithMinTokenThreshold(5000),
		pageindex.WithAddNodeID(true),
		pageindex.WithAddNodeSummary(true),
		pageindex.WithAddNodeText(false),
	)
	if err != nil {
		log.Fatalf("Failed to process Markdown: %v", err)
	}

	// Print document info
	fmt.Printf("Document: %s\n", doc.DocName)
	fmt.Printf("Number of root nodes: %d\n", len(doc.Structure))

	// Print structure as JSON
	jsonData, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		log.Fatalf("Failed to marshal JSON: %v", err)
	}

	fmt.Println("\nStructure:")
	fmt.Println(string(jsonData))
}
