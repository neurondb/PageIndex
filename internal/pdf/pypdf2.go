/*-------------------------------------------------------------------------
 *
 * pypdf2.go
 *    pdf module implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/pdf/pypdf2.go
 *
 *-------------------------------------------------------------------------
 */

package pdf

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/gen2brain/go-fitz"
)

// PyPDF2Parser implements Parser using go-fitz (MuPDF wrapper, similar to PyMuPDF)
type PyPDF2Parser struct{}

// NewPyPDF2Parser creates a new PyPDF2-style parser
func NewPyPDF2Parser() *PyPDF2Parser {
	return &PyPDF2Parser{}
}

// Parse extracts all pages from a PDF
func (p *PyPDF2Parser) Parse(path string) ([]Page, error) {
	doc, err := fitz.New(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open PDF: %w", err)
	}
	defer doc.Close()

	numPages := doc.NumPage()
	pages := make([]Page, 0, numPages)

	for i := 0; i < numPages; i++ {
		text, err := doc.Text(i)
		if err != nil {
			// Continue with empty text if extraction fails for a page
			text = ""
		}
		pages = append(pages, Page{
			Text:       text,
			TokenCount: 0, // Will be set later by tokenizer
		})
	}

	return pages, nil
}

// ExtractText extracts all text from the PDF
func (p *PyPDF2Parser) ExtractText(path string) (string, error) {
	pages, err := p.Parse(path)
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	for _, page := range pages {
		sb.WriteString(page.Text)
		sb.WriteString("\n")
	}

	return sb.String(), nil
}

// GetNumberOfPages returns the number of pages in the PDF
func (p *PyPDF2Parser) GetNumberOfPages(path string) (int, error) {
	doc, err := fitz.New(path)
	if err != nil {
		return 0, fmt.Errorf("failed to open PDF: %w", err)
	}
	defer doc.Close()

	return doc.NumPage(), nil
}

// GetTextOfPages extracts text from a range of pages (1-indexed)
func (p *PyPDF2Parser) GetTextOfPages(path string, start, end int) (string, error) {
	pages, err := p.Parse(path)
	if err != nil {
		return "", err
	}

	if start < 1 || end > len(pages) || start > end {
		return "", fmt.Errorf("invalid page range: %d-%d (PDF has %d pages)", start, end, len(pages))
	}

	var sb strings.Builder
	for i := start - 1; i < end; i++ {
		sb.WriteString(pages[i].Text)
		sb.WriteString("\n")
	}

	return sb.String(), nil
}

// GetTitle extracts the PDF title from metadata
func (p *PyPDF2Parser) GetTitle(path string) (string, error) {
	doc, err := fitz.New(path)
	if err != nil {
		// Fallback to filename
		baseName := filepath.Base(path)
		baseName = strings.TrimSuffix(baseName, ".pdf")
		baseName = strings.TrimSuffix(baseName, ".PDF")
		return baseName, nil
	}
	defer doc.Close()

	// Try to get metadata
	metadata := doc.Metadata()
	if title, ok := metadata["title"]; ok && title != "" {
		return title, nil
	}

	// Fallback to filename without extension
	baseName := filepath.Base(path)
	baseName = strings.TrimSuffix(baseName, ".pdf")
	baseName = strings.TrimSuffix(baseName, ".PDF")
	return baseName, nil
}
