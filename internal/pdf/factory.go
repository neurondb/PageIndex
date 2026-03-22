/*-------------------------------------------------------------------------
 *
 * factory.go
 *    Factory pattern implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/pdf/factory.go
 *
 *-------------------------------------------------------------------------
 */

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
