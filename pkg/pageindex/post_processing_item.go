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
	Structure     string
	Title         string
	PhysicalIndex *int
	AppearStart   string
	StartIndex    *int
	EndIndex      *int
	ListIndex     int
}
