/*-------------------------------------------------------------------------
 *
 * config.go
 *    config module implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/config/config.go
 *
 *-------------------------------------------------------------------------
 */

package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Options represents all configuration options for PageIndex
type Options struct {
	Model                 string
	TOCCheckPageNum       int
	MaxPageNumEachNode    int
	MaxTokenNumEachNode   int
	IfAddNodeID           bool
	IfAddNodeSummary      bool
	IfAddDocDescription   bool
	IfAddNodeText         bool
	PDFParser             string
	IfThinning            bool
	MinTokenThreshold     int
	SummaryTokenThreshold int
}

// Loader loads configuration from YAML, environment variables, and user options
type Loader struct {
	defaults map[string]interface{}
}

// NewLoader creates a new config loader with default values
func NewLoader() *Loader {
	return &Loader{
		defaults: map[string]interface{}{
			"model":                   DefaultModel,
			"toc_check_page_num":      DefaultTOCCheckPageNum,
			"max_page_num_each_node":  DefaultMaxPageNumEachNode,
			"max_token_num_each_node": DefaultMaxTokenNumEachNode,
			"if_add_node_id":          DefaultIfAddNodeID,
			"if_add_node_summary":     DefaultIfAddNodeSummary,
			"if_add_doc_description":  DefaultIfAddDocDescription,
			"if_add_node_text":        DefaultIfAddNodeText,
			"pdf_parser":              DefaultPDFParser,
			"if_thinning":             DefaultIfThinning,
			"min_token_threshold":     DefaultMinTokenThreshold,
			"summary_token_threshold": DefaultSummaryTokenThreshold,
		},
	}
}

// LoadFromYAML loads configuration from a YAML file
func (l *Loader) LoadFromYAML(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	var yamlConfig map[string]interface{}
	if err := yaml.Unmarshal(data, &yamlConfig); err != nil {
		return fmt.Errorf("failed to parse YAML: %w", err)
	}

	// Merge with defaults
	for k, v := range yamlConfig {
		l.defaults[strings.ToLower(k)] = v
	}

	return nil
}

// LoadFromEnv loads configuration from environment variables
func (l *Loader) LoadFromEnv() {
	envMap := map[string]string{
		"PAGEINDEX_MODEL":                   "model",
		"PAGEINDEX_TOC_CHECK_PAGE_NUM":      "toc_check_page_num",
		"PAGEINDEX_MAX_PAGE_NUM_EACH_NODE":  "max_page_num_each_node",
		"PAGEINDEX_MAX_TOKEN_NUM_EACH_NODE": "max_token_num_each_node",
		"PAGEINDEX_IF_ADD_NODE_ID":          "if_add_node_id",
		"PAGEINDEX_IF_ADD_NODE_SUMMARY":     "if_add_node_summary",
		"PAGEINDEX_IF_ADD_DOC_DESCRIPTION":  "if_add_doc_description",
		"PAGEINDEX_IF_ADD_NODE_TEXT":        "if_add_node_text",
		"PAGEINDEX_PDF_PARSER":              "pdf_parser",
		"PAGEINDEX_IF_THINNING":             "if_thinning",
		"PAGEINDEX_MIN_TOKEN_THRESHOLD":     "min_token_threshold",
		"PAGEINDEX_SUMMARY_TOKEN_THRESHOLD": "summary_token_threshold",
	}

	for envKey, configKey := range envMap {
		if val := os.Getenv(envKey); val != "" {
			l.defaults[configKey] = val
		}
	}
}

// Load merges user options with defaults and returns Options
func (l *Loader) Load(userOpts map[string]interface{}) (*Options, error) {
	// Start with defaults
	merged := make(map[string]interface{})
	for k, v := range l.defaults {
		merged[k] = v
	}

	// Apply user options (normalize keys to lowercase)
	for k, v := range userOpts {
		merged[strings.ToLower(k)] = v
	}

	// Validate keys
	if err := l.validateKeys(merged); err != nil {
		return nil, err
	}

	// Convert to Options struct
	opts := &Options{
		Model:                 l.getString(merged, "model", DefaultModel),
		TOCCheckPageNum:       l.getInt(merged, "toc_check_page_num", DefaultTOCCheckPageNum),
		MaxPageNumEachNode:    l.getInt(merged, "max_page_num_each_node", DefaultMaxPageNumEachNode),
		MaxTokenNumEachNode:   l.getInt(merged, "max_token_num_each_node", DefaultMaxTokenNumEachNode),
		IfAddNodeID:           l.getBool(merged, "if_add_node_id", DefaultIfAddNodeID),
		IfAddNodeSummary:      l.getBool(merged, "if_add_node_summary", DefaultIfAddNodeSummary),
		IfAddDocDescription:   l.getBool(merged, "if_add_doc_description", DefaultIfAddDocDescription),
		IfAddNodeText:         l.getBool(merged, "if_add_node_text", DefaultIfAddNodeText),
		PDFParser:             l.getString(merged, "pdf_parser", DefaultPDFParser),
		IfThinning:            l.getBool(merged, "if_thinning", DefaultIfThinning),
		MinTokenThreshold:     l.getInt(merged, "min_token_threshold", DefaultMinTokenThreshold),
		SummaryTokenThreshold: l.getInt(merged, "summary_token_threshold", DefaultSummaryTokenThreshold),
	}

	return opts, nil
}

func (l *Loader) validateKeys(userOpts map[string]interface{}) error {
	validKeys := map[string]bool{
		"model":                   true,
		"toc_check_page_num":      true,
		"max_page_num_each_node":  true,
		"max_token_num_each_node": true,
		"if_add_node_id":          true,
		"if_add_node_summary":     true,
		"if_add_doc_description":  true,
		"if_add_node_text":        true,
		"pdf_parser":              true,
		"if_thinning":             true,
		"min_token_threshold":     true,
		"summary_token_threshold": true,
	}

	var unknownKeys []string
	for k := range userOpts {
		if !validKeys[strings.ToLower(k)] {
			unknownKeys = append(unknownKeys, k)
		}
	}

	if len(unknownKeys) > 0 {
		return fmt.Errorf("unknown config keys: %v", unknownKeys)
	}

	return nil
}

func (l *Loader) getString(m map[string]interface{}, key string, defaultVal string) string {
	val, ok := m[key]
	if !ok {
		return defaultVal
	}
	if s, ok := val.(string); ok {
		return s
	}
	return defaultVal
}

func (l *Loader) getInt(m map[string]interface{}, key string, defaultVal int) int {
	val, ok := m[key]
	if !ok {
		return defaultVal
	}

	switch v := val.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case string:
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}

	return defaultVal
}

func (l *Loader) getBool(m map[string]interface{}, key string, defaultVal bool) bool {
	val, ok := m[key]
	if !ok {
		return defaultVal
	}

	switch v := val.(type) {
	case bool:
		return v
	case string:
		lower := strings.ToLower(v)
		return lower == "yes" || lower == "true" || lower == "1"
	case int:
		return v != 0
	}

	return defaultVal
}
