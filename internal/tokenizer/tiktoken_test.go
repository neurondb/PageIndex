/*-------------------------------------------------------------------------
 *
 * tiktoken_test.go
 *    Tiktoken Test
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/tokenizer/tiktoken_test.go
 *
 *-------------------------------------------------------------------------
 */

/*-------------------------------------------------------------------------
 *
 * tiktoken_test.go
 *    TikToken tokenizer unit tests
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/tokenizer/tiktoken_test.go
 *
 *-------------------------------------------------------------------------
 */

package tokenizer

import (
	"testing"
)

func TestTiktokenTokenizer_Count(t *testing.T) {
	tok := NewTiktokenTokenizer()

	tests := []struct {
		name    string
		text    string
		model   string
		wantErr bool
		wantMin int
	}{
		{
			name:    "empty text",
			text:    "",
			model:   "gpt-4o-2024-11-20",
			wantErr: false,
			wantMin: 0,
		},
		{
			name:    "simple text",
			text:    "Hello world",
			model:   "gpt-4o-2024-11-20",
			wantErr: false,
			wantMin: 1,
		},
		{
			name:    "longer text",
			text:    "This is a longer piece of text that should have more tokens.",
			model:   "gpt-4o-2024-11-20",
			wantErr: false,
			wantMin: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tok.Count(tt.text, tt.model)
			if (err != nil) != tt.wantErr {
				t.Errorf("Count() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got < tt.wantMin {
				t.Errorf("Count() = %v, want at least %v", got, tt.wantMin)
			}
		})
	}
}
