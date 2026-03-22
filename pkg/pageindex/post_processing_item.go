/*-------------------------------------------------------------------------
 *
 * post_processing_item.go
 *    Post Processing Item
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    pkg/pageindex/post_processing_item.go
 *
 *-------------------------------------------------------------------------
 */

/*-------------------------------------------------------------------------
 *
 * post_processing_item.go
 *    Post-processing item handling
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    pkg/pageindex/post_processing_item.go
 *
 *-------------------------------------------------------------------------
 */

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
