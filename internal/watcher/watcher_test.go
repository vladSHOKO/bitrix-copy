package watcher

import (
	"path/filepath"
	"testing"

	"BitrixCopyChanges/internal/mapping"
)

func TestFindMappingForPathReturnsRelativePath(t *testing.T) {
	root := t.TempDir()
	sourceRoot := filepath.Join(root, "local/modules/vendor.demo/install/components")
	targetRoot := filepath.Join(root, "bitrix/components")
	sourcePath := filepath.Join(sourceRoot, "mcart/demo/class.php")

	resolved, relativePath, ok := findMappingForPath([]mapping.ResolvedMapping{
		{SourceRoot: sourceRoot, TargetRoot: targetRoot},
	}, sourcePath)
	if !ok {
		t.Fatal("expected mapping to be found")
	}

	if resolved.SourceRoot != sourceRoot || resolved.TargetRoot != targetRoot {
		t.Fatalf("unexpected mapping: %+v", resolved)
	}

	if relativePath != "mcart/demo/class.php" {
		t.Fatalf("expected relative path %q, got %q", "mcart/demo/class.php", relativePath)
	}
}

func TestFindMappingForPathRejectsOutsidePath(t *testing.T) {
	root := t.TempDir()
	sourceRoot := filepath.Join(root, "source")
	targetRoot := filepath.Join(root, "target")
	outsidePath := filepath.Join(root, "outside/class.php")

	_, _, ok := findMappingForPath([]mapping.ResolvedMapping{
		{SourceRoot: sourceRoot, TargetRoot: targetRoot},
	}, outsidePath)
	if ok {
		t.Fatal("expected mapping not to be found")
	}
}
