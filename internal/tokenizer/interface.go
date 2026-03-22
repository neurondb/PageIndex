/*-------------------------------------------------------------------------
 *
 * interface.go
 *    Interface
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/tokenizer/interface.go
 *
 *-------------------------------------------------------------------------
 */

/*-------------------------------------------------------------------------
 *
 * interface.go
 *    tokenizer module implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/tokenizer/interface.go
 *
 *-------------------------------------------------------------------------
 */

package tokenizer

// Tokenizer defines the interface for token counting
type Tokenizer interface {
	Count(text string, model string) (int, error)
}
