// Copyright © 2024–2026 PageIndex contributors.
// SPDX-License-Identifier: MIT

package pdf

// Parser defines the interface for PDF parsing
type Parser interface {
	Parse(path string) ([]Page, error)
	ExtractText(path string) (string, error)
	GetNumberOfPages(path string) (int, error)
	GetTextOfPages(path string, start, end int) (string, error)
	GetTitle(path string) (string, error)
}
