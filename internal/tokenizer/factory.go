// Copyright © 2024–2026 PageIndex contributors.
// SPDX-License-Identifier: MIT

package tokenizer

// NewTokenizer creates a tokenizer instance
func NewTokenizer() Tokenizer {
	return NewTiktokenTokenizer()
}
