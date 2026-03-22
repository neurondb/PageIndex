/*-------------------------------------------------------------------------
 *
 * main.go
 *    Main entry point
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    examples/pdf/main.go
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
 *    examples/pdf/main.go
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
		fmt.Println("Usage: go run pdf_example.go <path-to-pdf>")
		os.Exit(1)
	}

	pdfPath := os.Args[1]

	// Process PDF with custom options
	doc, err := pageindex.BuildFromPDF(
		pdfPath,
		pageindex.WithModel("gpt-4o-2024-11-20"),
		pageindex.WithTOCCheckPages(20),
		pageindex.WithAddNodeID(true),
		pageindex.WithAddNodeSummary(true),
		pageindex.WithAddDocDescription(true),
	)
	if err != nil {
		log.Fatalf("Failed to process PDF: %v", err)
	}

	// Print document info
	fmt.Printf("Document: %s\n", doc.DocName)
	if doc.DocDescription != "" {
		fmt.Printf("Description: %s\n", doc.DocDescription)
	}
	fmt.Printf("Number of root nodes: %d\n", len(doc.Structure))

	// Print structure as JSON
	jsonData, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		log.Fatalf("Failed to marshal JSON: %v", err)
	}

	fmt.Println("\nStructure:")
	fmt.Println(string(jsonData))

	// Example: Search the tree
	if len(doc.Structure) > 0 {
		results, err := pageindex.TreeSearch(
			doc,
			"introduction or overview",
			pageindex.WithSearchModel("gpt-4o-2024-11-20"),
			pageindex.WithMaxNodes(5),
		)
		if err != nil {
			fmt.Printf("Search error: %v\n", err)
		} else {
			fmt.Printf("\nSearch results: %d nodes found\n", len(results))
			for i, node := range results {
				fmt.Printf("  %d. %s (ID: %s)\n", i+1, node.Title, node.NodeID)
			}
		}
	}
}
