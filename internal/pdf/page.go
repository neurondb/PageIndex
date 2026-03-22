// Copyright © 2024–2026 PageIndex contributors.
// SPDX-License-Identifier: MIT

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
