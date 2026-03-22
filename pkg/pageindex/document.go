// Copyright © 2024–2026 PageIndex contributors.
// SPDX-License-Identifier: MIT

package pageindex

// Document is the result of BuildFromPDF or BuildFromMarkdown. It holds the
// document name, optional description, and the root nodes of the structure tree.
type Document struct {
	DocName        string  `json:"doc_name"`
	DocDescription string  `json:"doc_description,omitempty"`
	Structure      []*Node `json:"structure"`
}
