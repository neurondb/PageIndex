/*-------------------------------------------------------------------------
 *
 * defaults.go
 *    config module implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/config/defaults.go
 *
 *-------------------------------------------------------------------------
 */

package config

// Default values matching Python PageIndex config.yaml
const (
	DefaultModel                 = "gpt-4o-2024-11-20"
	DefaultTOCCheckPageNum       = 20
	DefaultMaxPageNumEachNode    = 10
	DefaultMaxTokenNumEachNode   = 20000
	DefaultIfAddNodeID           = true
	DefaultIfAddNodeSummary      = true
	DefaultIfAddDocDescription   = false
	DefaultIfAddNodeText         = false
	DefaultPDFParser             = "PyPDF2"
	DefaultIfThinning            = false
	DefaultMinTokenThreshold     = 5000
	DefaultSummaryTokenThreshold = 200
)
