/*-------------------------------------------------------------------------
 *
 * types.go
 *    toc module implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/toc/types.go
 *
 *-------------------------------------------------------------------------
 */

package toc

import (
	"encoding/json"
)

// TOCItem represents a single item in the table of contents
type TOCItem struct {
	Structure     string      `json:"structure,omitempty"`
	Title         string      `json:"title"`
	Page          interface{} `json:"page,omitempty"` // Can be string or int
	ListIndex     int         `json:"-"`
	PhysicalIndex *int        `json:"physical_index,omitempty"` // Page number where the section appears
	AppearStart   string      `json:"appear_start,omitempty"`   // "yes" or "no" - whether title appears at start of page
}

// UnmarshalJSON custom unmarshaler to handle page as string or int
func (t *TOCItem) UnmarshalJSON(data []byte) error {
	type Alias TOCItem
	aux := &struct {
		Page json.RawMessage `json:"page,omitempty"`
		*Alias
	}{
		Alias: (*Alias)(t),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	if aux.Page != nil {
		// Try to unmarshal as int first
		var pageInt int
		if err := json.Unmarshal(aux.Page, &pageInt); err == nil {
			t.Page = pageInt
		} else {
			// Try as string
			var pageStr string
			if err := json.Unmarshal(aux.Page, &pageStr); err == nil {
				t.Page = pageStr
			} else {
				t.Page = nil
			}
		}
	}

	return nil
}

// VerificationResult contains TOC verification results
type VerificationResult struct {
	ListIndex  int
	Answer     string
	Title      string
	PageNumber *int
}
