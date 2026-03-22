// Copyright © 2024–2026 PageIndex contributors.
// SPDX-License-Identifier: MIT

package pdf

import "fmt"

// NewParser creates a parser based on the parser type
func NewParser(parserType string) (Parser, error) {
	switch parserType {
	case "PyPDF2", "":
		return NewPyPDF2Parser(), nil
	default:
		return nil, fmt.Errorf("unsupported PDF parser: %s", parserType)
	}
}
