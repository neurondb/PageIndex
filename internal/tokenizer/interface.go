// Copyright © 2024–2026 PageIndex contributors.
// SPDX-License-Identifier: MIT

package tokenizer

// Tokenizer defines the interface for token counting
type Tokenizer interface {
	Count(text string, model string) (int, error)
}
