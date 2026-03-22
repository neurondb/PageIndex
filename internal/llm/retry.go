/*-------------------------------------------------------------------------
 *
 * retry.go
 *    llm module implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/llm/retry.go
 *
 *-------------------------------------------------------------------------
 */

package llm

import (
	"context"
	"fmt"
	"time"
)

const (
	maxRetries = 10
	retryDelay = 1 * time.Second
)

// RetryCompletion retries a completion request with exponential backoff
func RetryCompletion(ctx context.Context, client Client, req *CompletionRequest) (*CompletionResponse, error) {
	var lastErr error

	for i := 0; i < maxRetries; i++ {
		resp, err := client.Completion(ctx, req)
		if err == nil {
			return resp, nil
		}

		lastErr = err

		// Don't retry on last attempt
		if i < maxRetries-1 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(retryDelay):
				// Continue retry
			}
		}
	}

	return nil, fmt.Errorf("max retries reached: %w", lastErr)
}
