// Copyright © 2024–2026 PageIndex contributors.
// SPDX-License-Identifier: MIT

package pageindex

// PostProcessingItem represents a flat TOC item before tree conversion
type PostProcessingItem struct {
	Structure     string `json:"structure"`
	Title         string `json:"title"`
	PhysicalIndex *int   `json:"physical_index,omitempty"`
	AppearStart   string `json:"appear_start"`
	StartIndex    *int   `json:"start_index,omitempty"`
	EndIndex      *int   `json:"end_index,omitempty"`
	ListIndex     int    `json:"list_index"`
}
