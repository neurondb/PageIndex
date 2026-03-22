/*-------------------------------------------------------------------------
 *
 * json_logger.go
 *    logger module implementation
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/logger/json_logger.go
 *
 *-------------------------------------------------------------------------
 */

package logger

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// JsonLogger implements file-based JSON logging matching Python version
type JsonLogger struct {
	filename string
	logData  []map[string]interface{}
	filePath string
}

// NewJsonLogger creates a new JSON logger for a document
func NewJsonLogger(docPath interface{}) *JsonLogger {
	// Extract PDF name for logger name
	pdfName := getPDFName(docPath)

	currentTime := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("%s_%s.json", pdfName, currentTime)

	// Create logs directory
	logsDir := "./logs"
	if err := os.MkdirAll(logsDir, 0755); err != nil {
		// If we can't create logs dir, use current directory
		logsDir = "."
	}

	filePath := filepath.Join(logsDir, filename)

	return &JsonLogger{
		filename: filename,
		logData:  make([]map[string]interface{}, 0),
		filePath: filePath,
	}
}

// Log logs a message at the specified level
func (jl *JsonLogger) Log(level string, message interface{}, kwargs map[string]interface{}) {
	var logEntry map[string]interface{}

	if msgMap, ok := message.(map[string]interface{}); ok {
		logEntry = msgMap
	} else {
		logEntry = map[string]interface{}{
			"message": message,
		}
	}

	// Add level and timestamp
	logEntry["level"] = level
	logEntry["timestamp"] = time.Now().Format(time.RFC3339)

	// Add any additional fields from kwargs
	for k, v := range kwargs {
		logEntry[k] = v
	}

	jl.logData = append(jl.logData, logEntry)

	// Write entire log data to file
	jl.writeToFile()
}

// Info logs an info message
func (jl *JsonLogger) Info(message interface{}, kwargs ...map[string]interface{}) {
	kwargsMap := make(map[string]interface{})
	if len(kwargs) > 0 {
		kwargsMap = kwargs[0]
	}
	jl.Log("INFO", message, kwargsMap)
}

// Error logs an error message
func (jl *JsonLogger) Error(message interface{}, kwargs ...map[string]interface{}) {
	kwargsMap := make(map[string]interface{})
	if len(kwargs) > 0 {
		kwargsMap = kwargs[0]
	}
	jl.Log("ERROR", message, kwargsMap)
}

// Debug logs a debug message
func (jl *JsonLogger) Debug(message interface{}, kwargs ...map[string]interface{}) {
	kwargsMap := make(map[string]interface{})
	if len(kwargs) > 0 {
		kwargsMap = kwargs[0]
	}
	jl.Log("DEBUG", message, kwargsMap)
}

// Exception logs an exception message
func (jl *JsonLogger) Exception(message interface{}, kwargs ...map[string]interface{}) {
	kwargsMap := make(map[string]interface{})
	if len(kwargs) > 0 {
		kwargsMap = kwargs[0]
	}
	kwargsMap["exception"] = true
	jl.Log("ERROR", message, kwargsMap)
}

// writeToFile writes the entire log data to file
func (jl *JsonLogger) writeToFile() {
	file, err := os.OpenFile(jl.filePath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		// If we can't write, silently fail (matching Python behavior)
		return
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	encoder.Encode(jl.logData)
}

// getPDFName extracts PDF name from path or returns default
func getPDFName(docPath interface{}) string {
	switch v := docPath.(type) {
	case string:
		if _, err := os.Stat(v); err == nil {
			name := filepath.Base(v)
			name = strings.TrimSuffix(name, ".pdf")
			name = strings.TrimSuffix(name, ".PDF")
			// Sanitize filename
			name = strings.ReplaceAll(name, "/", "-")
			return name
		}
		return strings.ReplaceAll(filepath.Base(v), "/", "-")
	}
	return "Untitled"
}
