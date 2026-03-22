/*-------------------------------------------------------------------------
 *
 * json.go
 *    logger module implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/logger/json.go
 *
 *-------------------------------------------------------------------------
 */

package logger

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// JSONLogger implements Logger interface with JSON output
type JSONLogger struct {
	level  Level
	output *os.File
}

// Level represents log level
type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

// NewJSONLogger creates a new JSON logger
func NewJSONLogger(level Level) *JSONLogger {
	return &JSONLogger{
		level:  level,
		output: os.Stderr,
	}
}

// SetOutput sets the output destination
func (l *JSONLogger) SetOutput(file *os.File) {
	l.output = file
}

func (l *JSONLogger) Debug(msg string, fields ...Field) {
	if l.level <= LevelDebug {
		l.log("DEBUG", msg, fields...)
	}
}

func (l *JSONLogger) Info(msg string, fields ...Field) {
	if l.level <= LevelInfo {
		l.log("INFO", msg, fields...)
	}
}

func (l *JSONLogger) Warn(msg string, fields ...Field) {
	if l.level <= LevelWarn {
		l.log("WARN", msg, fields...)
	}
}

func (l *JSONLogger) Error(msg string, fields ...Field) {
	if l.level <= LevelError {
		l.log("ERROR", msg, fields...)
	}
}

func (l *JSONLogger) log(level, msg string, fields ...Field) {
	logEntry := map[string]interface{}{
		"timestamp": time.Now().Format(time.RFC3339),
		"level":     level,
		"message":   msg,
	}

	for _, field := range fields {
		logEntry[field.Key] = field.Value
	}

	jsonData, err := json.Marshal(logEntry)
	if err != nil {
		fmt.Fprintf(l.output, `{"timestamp":"%s","level":"ERROR","message":"failed to marshal log entry: %s"}`, time.Now().Format(time.RFC3339), err.Error())
		return
	}

	fmt.Fprintln(l.output, string(jsonData))
}
