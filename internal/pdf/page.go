/*-------------------------------------------------------------------------
 *
 * page.go
 *    pdf module implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/pdf/page.go
 *
 *-------------------------------------------------------------------------
 */

package pdf

// Page represents a single PDF page with its text and token count
type Page struct {
	Text       string
	TokenCount int
}

// PageToken represents a page with its token count
type PageToken struct {
	Page   Page
	Tokens int
}
