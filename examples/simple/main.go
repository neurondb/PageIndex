/*-------------------------------------------------------------------------
 *
 * main.go
 *    Minimal example: build a document tree from a Markdown file using the pageindex library
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    examples/simple/main.go
 *
 *-------------------------------------------------------------------------
 */

package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/neurondb/pageindex/pkg/pageindex"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: go run main.go <path-to-markdown>\n")
		os.Exit(1)
	}
	path := os.Args[1]

	doc, err := pageindex.BuildFromMarkdown(path,
		pageindex.WithAddNodeID(true),
		pageindex.WithAddNodeText(false),
		pageindex.WithAddNodeSummary(false),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("DocName: %s\n", doc.DocName)
	fmt.Printf("Root nodes: %d\n", len(doc.Structure))
	out, _ := json.MarshalIndent(doc, "", "  ")
	fmt.Println(string(out))
}
