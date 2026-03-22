/*-------------------------------------------------------------------------
 *
 * factory.go
 *    Factory pattern implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/logger/factory.go
 *
 *-------------------------------------------------------------------------
 */

package logger

// NewLogger creates a logger based on configuration
func NewLogger(level string) Logger {
	var logLevel Level
	switch level {
	case "DEBUG":
		logLevel = LevelDebug
	case "INFO":
		logLevel = LevelInfo
	case "WARN":
		logLevel = LevelWarn
	case "ERROR":
		logLevel = LevelError
	default:
		logLevel = LevelInfo
	}

	return NewJSONLogger(logLevel)
}

// NewNullLogger creates a logger that discards all output (for testing)
func NewNullLogger() Logger {
	return &nullLogger{}
}

type nullLogger struct{}

func (n *nullLogger) Debug(msg string, fields ...Field) {}
func (n *nullLogger) Info(msg string, fields ...Field)  {}
func (n *nullLogger) Warn(msg string, fields ...Field)  {}
func (n *nullLogger) Error(msg string, fields ...Field) {}
