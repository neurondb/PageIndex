/*-------------------------------------------------------------------------
 *
 * parser_test.go
 *    Unit tests
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/markdown/parser_test.go
 *
 *-------------------------------------------------------------------------
 */

package markdown

import (
	"testing"
)

func TestExtractNodes(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		wantMin  int
		wantText bool
	}{
		{
			name: "simple headers",
			content: `# Title 1
Some content
## Subtitle 1.1
More content
## Subtitle 1.2
Even more content`,
			wantMin:  3,
			wantText: true,
		},
		{
			name: "no headers",
			content: `Just some regular text
with no headers at all.`,
			wantMin:  0,
			wantText: false,
		},
		{
			name:     "code blocks",
			content:  "# Title\nSome text\n```\n# This is not a header\n```\n## Real Header",
			wantMin:  2,
			wantText: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nodes, lines := ExtractNodes(tt.content)
			if len(nodes) < tt.wantMin {
				t.Errorf("ExtractNodes() returned %d nodes, want at least %d", len(nodes), tt.wantMin)
			}
			if len(lines) == 0 {
				t.Error("ExtractNodes() returned no lines")
			}

			// Test ExtractNodeText
			if tt.wantText && len(nodes) > 0 {
				nodesWithText := ExtractNodeText(nodes, lines)
				if len(nodesWithText) == 0 {
					t.Error("ExtractNodeText() returned no nodes")
				}
				if nodesWithText[0].Text == "" {
					t.Error("ExtractNodeText() returned node with empty text")
				}
			}
		})
	}
}
