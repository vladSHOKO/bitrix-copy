package syncer

import (
	"io/fs"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
	"testing/fstest"

	"BitrixCopyChanges/internal/ignore"
	"BitrixCopyChanges/internal/mapping"
)

func TestWalkFilesVisitsOnlyRegularFiles(t *testing.T) {
	sourceFS := fstest.MapFS{
		"component/.description.php": {
			Data: []byte("description"),
		},
		"component/templates/.default/template.php": {
			Data: []byte("template"),
		},
		"component/link.php": {
			Mode: fs.ModeSymlink,
			Data: []byte("target.php"),
		},
	}

	var visited []string
	result := WalkFiles(sourceFS, WalkOptions{}, func(relativePath string, entry fs.DirEntry) error {
		visited = append(visited, relativePath)
		return nil
	})
	sort.Strings(visited)

	expected := []string{
		"component/.description.php",
		"component/templates/.default/template.php",
	}
	if !reflect.DeepEqual(visited, expected) {
		t.Fatalf("expected visited files %v, got %v", expected, visited)
	}

	if result.Skipped != 1 {
		t.Fatalf("expected 1 skipped file, got %d", result.Skipped)
	}

	if result.Errors != 0 {
		t.Fatalf("expected no errors, got %d: %v", result.Errors, result.Errs)
	}
}

func TestWalkFilesSkipsIgnoredFiles(t *testing.T) {
	sourceFS := fstest.MapFS{
		".git/config": {
			Data: []byte("git"),
		},
		"component/class.php": {
			Data: []byte("class"),
		},
		"component/debug.tmp": {
			Data: []byte("tmp"),
		},
		"component/template.php.swp": {
			Data: []byte("swp"),
		},
	}

	var visited []string
	var skipped []string
	result := WalkFiles(sourceFS, WalkOptions{
		IgnoreMatcher: ignore.New([]string{".git/**", "*.tmp", "*.swp"}),
		OnSkipped: func(relativePath string) {
			skipped = append(skipped, relativePath)
		},
	}, func(relativePath string, entry fs.DirEntry) error {
		visited = append(visited, relativePath)
		return nil
	})
	sort.Strings(visited)
	sort.Strings(skipped)

	expectedVisited := []string{"component/class.php"}
	if !reflect.DeepEqual(visited, expectedVisited) {
		t.Fatalf("expected visited files %v, got %v", expectedVisited, visited)
	}

	expectedSkipped := []string{
		".git/config",
		"component/debug.tmp",
		"component/template.php.swp",
	}
	if !reflect.DeepEqual(skipped, expectedSkipped) {
		t.Fatalf("expected skipped files %v, got %v", expectedSkipped, skipped)
	}

	if result.Skipped != 3 {
		t.Fatalf("expected 3 skipped files, got %d", result.Skipped)
	}
}

func TestSyncCopiesFilesWithRelativePathsAndOverwritesTarget(t *testing.T) {
	root := t.TempDir()
	sourceRoot := filepath.Join(root, "source")
	targetRoot := filepath.Join(root, "target")

	writeFile(t, filepath.Join(sourceRoot, "mcart/demo/.description.php"), []byte("description"), 0o640)
	writeFile(t, filepath.Join(sourceRoot, "mcart/demo/class.php"), []byte("source class"), 0o644)
	writeFile(t, filepath.Join(targetRoot, "mcart/demo/class.php"), []byte("old target class"), 0o600)
	writeFile(t, filepath.Join(targetRoot, "stale.php"), []byte("stale"), 0o644)

	result, err := Sync([]mapping.ResolvedMapping{
		{SourceRoot: sourceRoot, TargetRoot: targetRoot},
	}, Options{})
	if err != nil {
		t.Fatalf("Sync returned error: %v", err)
	}

	if result.Copied != 2 {
		t.Fatalf("expected 2 copied files, got %d", result.Copied)
	}

	if result.Skipped != 0 || result.Errors != 0 {
		t.Fatalf("expected no skipped files or errors, got skipped=%d errors=%d", result.Skipped, result.Errors)
	}

	assertFileContent(t, filepath.Join(targetRoot, "mcart/demo/.description.php"), []byte("description"))
	assertFileContent(t, filepath.Join(targetRoot, "mcart/demo/class.php"), []byte("source class"))
	assertFileContent(t, filepath.Join(targetRoot, "stale.php"), []byte("stale"))
	assertFileMode(t, filepath.Join(targetRoot, "mcart/demo/.description.php"), 0o640)
	assertFileMode(t, filepath.Join(targetRoot, "mcart/demo/class.php"), 0o644)
}

func TestSyncSkipsIgnoredFiles(t *testing.T) {
	root := t.TempDir()
	sourceRoot := filepath.Join(root, "source")
	targetRoot := filepath.Join(root, "target")

	writeFile(t, filepath.Join(sourceRoot, "mcart/demo/class.php"), []byte("class"), 0o644)
	writeFile(t, filepath.Join(sourceRoot, "mcart/demo/debug.tmp"), []byte("tmp"), 0o644)
	writeFile(t, filepath.Join(sourceRoot, ".idea/workspace.xml"), []byte("idea"), 0o644)

	result, err := Sync([]mapping.ResolvedMapping{
		{SourceRoot: sourceRoot, TargetRoot: targetRoot},
	}, Options{
		IgnoreMatcher: ignore.New([]string{"*.tmp", ".idea/**"}),
	})
	if err != nil {
		t.Fatalf("Sync returned error: %v", err)
	}

	if result.Copied != 1 {
		t.Fatalf("expected 1 copied file, got %d", result.Copied)
	}

	if result.Skipped != 2 {
		t.Fatalf("expected 2 skipped files, got %d", result.Skipped)
	}

	assertFileContent(t, filepath.Join(targetRoot, "mcart/demo/class.php"), []byte("class"))
	assertFileMissing(t, filepath.Join(targetRoot, "mcart/demo/debug.tmp"))
	assertFileMissing(t, filepath.Join(targetRoot, ".idea/workspace.xml"))
}
