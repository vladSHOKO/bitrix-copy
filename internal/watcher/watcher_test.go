package watcher

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"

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

func TestProcessFileEventSkipsMissingFile(t *testing.T) {
	root := t.TempDir()
	sourceRoot := filepath.Join(root, "source")
	targetRoot := filepath.Join(root, "target")
	missingPath := filepath.Join(sourceRoot, "temporary.php")
	var output bytes.Buffer

	processFileEvent([]mapping.ResolvedMapping{
		{SourceRoot: sourceRoot, TargetRoot: targetRoot},
	}, missingPath, Options{
		Writer: &output,
	})

	if !strings.Contains(output.String(), "event skipped") {
		t.Fatalf("expected missing file to be logged as skipped, got %q", output.String())
	}
}

func TestPathDebouncerGroupsEventsByPath(t *testing.T) {
	processed := make(chan string, 3)
	debouncer := newPathDebouncer(20*time.Millisecond, func(path string) {
		processed <- path
	})
	defer debouncer.Stop()

	debouncer.Add("same.php")
	debouncer.Add("same.php")
	debouncer.Add("same.php")

	got := waitForProcessedPath(t, processed)
	if got != "same.php" {
		t.Fatalf("expected %q, got %q", "same.php", got)
	}

	assertNoProcessedPath(t, processed)
}

func TestPathDebouncerKeepsDifferentPathsSeparate(t *testing.T) {
	processed := make(chan string, 3)
	debouncer := newPathDebouncer(20*time.Millisecond, func(path string) {
		processed <- path
	})
	defer debouncer.Stop()

	debouncer.Add("first.php")
	debouncer.Add("second.php")

	first := waitForProcessedPath(t, processed)
	second := waitForProcessedPath(t, processed)
	got := map[string]bool{first: true, second: true}

	if !got["first.php"] || !got["second.php"] {
		t.Fatalf("expected both paths to be processed, got %v and %v", first, second)
	}
}

func waitForProcessedPath(t *testing.T, processed <-chan string) string {
	t.Helper()

	select {
	case path := <-processed:
		return path
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for processed path")
		return ""
	}
}

func assertNoProcessedPath(t *testing.T, processed <-chan string) {
	t.Helper()

	select {
	case path := <-processed:
		t.Fatalf("expected no more processed paths, got %q", path)
	case <-time.After(60 * time.Millisecond):
	}
}
