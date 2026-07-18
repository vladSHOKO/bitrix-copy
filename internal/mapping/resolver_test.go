package mapping

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"BitrixCopyChanges/internal/config"
)

func TestResolveWildcardMapping(t *testing.T) {
	root := t.TempDir()
	mustMkdirAll(t, filepath.Join(root, "local/modules/vendor.demo/install/components"))

	resolution, err := Resolve(root, []config.Mapping{
		{From: "local/modules/*/install/components", To: "bitrix/components"},
	})
	if err != nil {
		t.Fatalf("Resolve returned error: %v", err)
	}

	if len(resolution.Warnings) != 0 {
		t.Fatalf("expected no warnings, got %v", resolution.Warnings)
	}

	if len(resolution.Mappings) != 1 {
		t.Fatalf("expected 1 mapping, got %d", len(resolution.Mappings))
	}

	expectedSource := filepath.Join(root, "local/modules/vendor.demo/install/components")
	expectedTarget := filepath.Join(root, "bitrix/components")
	assertResolvedMapping(t, resolution.Mappings[0], expectedSource, expectedTarget)
}

func TestResolveExplicitMapping(t *testing.T) {
	root := t.TempDir()
	mustMkdirAll(t, filepath.Join(root, "local/components"))

	resolution, err := Resolve(root, []config.Mapping{
		{From: "local/components", To: "bitrix/components"},
	})
	if err != nil {
		t.Fatalf("Resolve returned error: %v", err)
	}

	if len(resolution.Mappings) != 1 {
		t.Fatalf("expected 1 mapping, got %d", len(resolution.Mappings))
	}

	assertResolvedMapping(
		t,
		resolution.Mappings[0],
		filepath.Join(root, "local/components"),
		filepath.Join(root, "bitrix/components"),
	)
}

func TestResolveWildcardWithoutMatchesReturnsWarning(t *testing.T) {
	root := t.TempDir()

	resolution, err := Resolve(root, []config.Mapping{
		{From: "local/modules/*/install/components", To: "bitrix/components"},
	})
	if err != nil {
		t.Fatalf("Resolve returned error: %v", err)
	}

	if len(resolution.Mappings) != 0 {
		t.Fatalf("expected no mappings, got %d", len(resolution.Mappings))
	}

	if len(resolution.Warnings) != 1 {
		t.Fatalf("expected 1 warning, got %d", len(resolution.Warnings))
	}
}

func TestResolveRejectsMultipleWildcards(t *testing.T) {
	root := t.TempDir()

	_, err := Resolve(root, []config.Mapping{
		{From: "local/*/*/install/components", To: "bitrix/components"},
	})
	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "more than one wildcard") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestResolveRejectsPathOutsideProjectRoot(t *testing.T) {
	root := t.TempDir()

	tests := []struct {
		name    string
		mapping config.Mapping
	}{
		{
			name:    "from outside project root",
			mapping: config.Mapping{From: "../outside", To: "bitrix/components"},
		},
		{
			name:    "to outside project root",
			mapping: config.Mapping{From: "local/components", To: "../outside"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mustMkdirAll(t, filepath.Join(root, "local/components"))

			_, err := Resolve(root, []config.Mapping{tt.mapping})
			if err == nil {
				t.Fatal("expected error")
			}

			if !strings.Contains(err.Error(), "outside project root") {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestResolveRejectsExplicitFileSource(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "local/file.php")
	mustMkdirAll(t, filepath.Dir(source))

	if err := os.WriteFile(source, []byte("<?php"), 0o644); err != nil {
		t.Fatalf("write source file: %v", err)
	}

	_, err := Resolve(root, []config.Mapping{
		{From: "local/file.php", To: "bitrix/components"},
	})
	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "source is not a directory") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func assertResolvedMapping(t *testing.T, actual ResolvedMapping, expectedSource string, expectedTarget string) {
	t.Helper()

	if actual.SourceRoot != expectedSource {
		t.Fatalf("expected source %q, got %q", expectedSource, actual.SourceRoot)
	}

	if actual.TargetRoot != expectedTarget {
		t.Fatalf("expected target %q, got %q", expectedTarget, actual.TargetRoot)
	}
}

func mustMkdirAll(t *testing.T, path string) {
	t.Helper()

	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
}
