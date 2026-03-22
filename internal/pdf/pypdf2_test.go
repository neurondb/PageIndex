/*-------------------------------------------------------------------------
 *
 * pypdf2_test.go
 *    Unit tests
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/pdf/pypdf2_test.go
 *
 *-------------------------------------------------------------------------
 */

package pdf

import (
	"os"
	"testing"
)

func TestPyPDF2Parser_GetTitle(t *testing.T) {
	parser := NewPyPDF2Parser()

	tests := []struct {
		name    string
		path    string
		wantErr bool
		checkFn func(string) bool
	}{
		{
			name:    "valid path",
			path:    "/tmp/test.pdf",
			wantErr: false,
			checkFn: func(s string) bool { return s != "" },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a dummy file for testing
			if _, err := os.Stat(tt.path); os.IsNotExist(err) {
				// Skip test if file doesn't exist
				t.Skipf("Test file %s does not exist", tt.path)
				return
			}

			got, err := parser.GetTitle(tt.path)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetTitle() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.checkFn(got) {
				t.Errorf("GetTitle() = %v, does not meet check function", got)
			}
		})
	}
}
