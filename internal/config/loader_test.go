package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadValidConfig(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, ".bitrix-copy.yaml")
	writeConfig(t, configPath, `
mappings:
  - from: local/modules/*/install/components
    to: bitrix/components

ignore:
  - ".git/**"
  - "*.tmp"

debounceMs: 350
`)

	loaded, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if loaded.Path != configPath {
		t.Fatalf("expected config path %q, got %q", configPath, loaded.Path)
	}

	if loaded.ProjectRoot != root {
		t.Fatalf("expected project root %q, got %q", root, loaded.ProjectRoot)
	}

	if loaded.Config.DebounceMs != 350 {
		t.Fatalf("expected debounceMs 350, got %d", loaded.Config.DebounceMs)
	}

	if len(loaded.Config.Mappings) != 1 {
		t.Fatalf("expected 1 mapping, got %d", len(loaded.Config.Mappings))
	}

	mapping := loaded.Config.Mappings[0]
	if mapping.From != "local/modules/*/install/components" || mapping.To != "bitrix/components" {
		t.Fatalf("unexpected mapping: %+v", mapping)
	}

	if len(loaded.Config.Ignore) != 2 {
		t.Fatalf("expected 2 ignore rules, got %d", len(loaded.Config.Ignore))
	}
}

func TestLoadUsesDefaultConfigName(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)

	writeConfig(t, filepath.Join(root, DefaultConfigName), `
mappings:
  - from: local/components
    to: bitrix/components
`)

	loaded, err := Load("")
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	expectedPath := filepath.Join(root, DefaultConfigName)
	if loaded.Path != expectedPath {
		t.Fatalf("expected config path %q, got %q", expectedPath, loaded.Path)
	}
}

func TestLoadUsesDefaultDebounceMs(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, ".bitrix-copy.yaml")
	writeConfig(t, configPath, `
mappings:
  - from: local/components
    to: bitrix/components
`)

	loaded, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if loaded.Config.DebounceMs != DefaultDebounceMs {
		t.Fatalf("expected default debounceMs %d, got %d", DefaultDebounceMs, loaded.Config.DebounceMs)
	}
}

func TestValidateRejectsInvalidMappings(t *testing.T) {
	tests := []struct {
		name      string
		config    Config
		wantError string
	}{
		{
			name:      "empty mappings",
			config:    Config{},
			wantError: "mappings must not be empty",
		},
		{
			name: "empty from",
			config: Config{Mappings: []Mapping{
				{From: " ", To: "bitrix/components"},
			}},
			wantError: "from must not be empty",
		},
		{
			name: "empty to",
			config: Config{Mappings: []Mapping{
				{From: "local/components", To: " "},
			}},
			wantError: "to must not be empty",
		},
		{
			name: "wildcard in to",
			config: Config{Mappings: []Mapping{
				{From: "local/components", To: "bitrix/*/components"},
			}},
			wantError: "to must not contain wildcard",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(tt.config)
			if err == nil {
				t.Fatal("expected error")
			}

			if !strings.Contains(err.Error(), tt.wantError) {
				t.Fatalf("expected error containing %q, got %v", tt.wantError, err)
			}
		})
	}
}

func writeConfig(t *testing.T, path string, data string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(strings.TrimSpace(data)+"\n"), 0o644); err != nil {
		t.Fatalf("write config %s: %v", path, err)
	}
}
