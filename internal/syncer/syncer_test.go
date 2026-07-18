package syncer

import (
	"io/fs"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
	"testing/fstest"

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
	result := WalkFiles(sourceFS, func(relativePath string, entry fs.DirEntry) error {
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
