/*-------------------------------------------------------------------------
 *
 * config_test.go
 *    Unit tests
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    internal/config/config_test.go
 *
 *-------------------------------------------------------------------------
 */

package config

import (
	"testing"
)

func TestLoader_Load(t *testing.T) {
	loader := NewLoader()

	tests := []struct {
		name     string
		userOpts map[string]interface{}
		wantErr  bool
	}{
		{
			name:     "default values",
			userOpts: nil,
			wantErr:  false,
		},
		{
			name: "custom model",
			userOpts: map[string]interface{}{
				"model": "gpt-4",
			},
			wantErr: false,
		},
		{
			name: "invalid key",
			userOpts: map[string]interface{}{
				"invalid_key": "value",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts, err := loader.Load(tt.userOpts)
			if (err != nil) != tt.wantErr {
				t.Errorf("Load() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && opts == nil {
				t.Error("Load() returned nil options")
			}
		})
	}
}

func TestLoader_getBool(t *testing.T) {
	loader := NewLoader()

	tests := []struct {
		name       string
		value      interface{}
		defaultVal bool
		want       bool
	}{
		{"bool true", true, false, true},
		{"bool false", false, true, false},
		{"string yes", "yes", false, true},
		{"string no", "no", true, false},
		{"string true", "true", false, true},
		{"int 1", 1, false, true},
		{"int 0", 0, true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := map[string]interface{}{"key": tt.value}
			got := loader.getBool(m, "key", tt.defaultVal)
			if got != tt.want {
				t.Errorf("getBool() = %v, want %v", got, tt.want)
			}
		})
	}
}
