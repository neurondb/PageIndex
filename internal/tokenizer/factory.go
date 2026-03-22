/*-------------------------------------------------------------------------
 *
 * factory.go
 *    Factory
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/tokenizer/factory.go
 *
 *-------------------------------------------------------------------------
 */

/*-------------------------------------------------------------------------
 *
 * factory.go
 *    Factory pattern implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/tokenizer/factory.go
 *
 *-------------------------------------------------------------------------
 */

package tokenizer

// NewTokenizer creates a tokenizer instance
func NewTokenizer() Tokenizer {
	return NewTiktokenTokenizer()
}
