/*-------------------------------------------------------------------------
 *
 * config_integration_test.go
 *    Unit tests
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/config/config_integration_test.go
 *
 *-------------------------------------------------------------------------
 */

package config

import (
	"os"
	"testing"
)

func TestLoader_LoadFromEnv(t *testing.T) {
	loader := NewLoader()

	// Set environment variables
	os.Setenv("PAGEINDEX_MODEL", "test-model")
	os.Setenv("PAGEINDEX_TOC_CHECK_PAGE_NUM", "25")
	defer func() {
		os.Unsetenv("PAGEINDEX_MODEL")
		os.Unsetenv("PAGEINDEX_TOC_CHECK_PAGE_NUM")
	}()

	loader.LoadFromEnv()

	opts, err := loader.Load(nil)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if opts.Model != "test-model" {
		t.Errorf("Model = %v, want test-model", opts.Model)
	}

	if opts.TOCCheckPageNum != 25 {
		t.Errorf("TOCCheckPageNum = %v, want 25", opts.TOCCheckPageNum)
	}
}
