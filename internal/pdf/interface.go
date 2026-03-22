/*-------------------------------------------------------------------------
 *
 * interface.go
 *    pdf module implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/pdf/interface.go
 *
 *-------------------------------------------------------------------------
 */

package pdf

// Parser defines the interface for PDF parsing
type Parser interface {
	Parse(path string) ([]Page, error)
	ExtractText(path string) (string, error)
	GetNumberOfPages(path string) (int, error)
	GetTextOfPages(path string, start, end int) (string, error)
	GetTitle(path string) (string, error)
}
