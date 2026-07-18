package watcher

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/fsnotify/fsnotify"

	"BitrixCopyChanges/internal/ignore"
	"BitrixCopyChanges/internal/mapping"
	"BitrixCopyChanges/internal/syncer"
)

type Options struct {
	IgnoreMatcher ignore.Matcher
	Writer        io.Writer
}

func Watch(ctx context.Context, mappings []mapping.ResolvedMapping, options Options) error {
	fileWatcher, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("create watcher: %w", err)
	}
	defer fileWatcher.Close()

	if err := addSourceDirectories(fileWatcher, mappings); err != nil {
		return err
	}

	logf(options, "watch started\n")
	for {
		select {
		case <-ctx.Done():
			return nil
		case err, ok := <-fileWatcher.Errors:
			if !ok {
				return nil
			}
			logf(options, "watcher error: %v\n", err)
		case event, ok := <-fileWatcher.Events:
			if !ok {
				return nil
			}
			handleEvent(fileWatcher, mappings, event, options)
		}
	}
}

func addSourceDirectories(fileWatcher *fsnotify.Watcher, mappings []mapping.ResolvedMapping) error {
	for _, resolved := range mappings {
		if err := addDirectories(fileWatcher, resolved.SourceRoot); err != nil {
			return fmt.Errorf("watch %s: %w", resolved.SourceRoot, err)
		}
	}

	return nil
}

func addDirectories(fileWatcher *fsnotify.Watcher, root string) error {
	return filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if !entry.IsDir() {
			return nil
		}

		if entry.Type()&fs.ModeSymlink != 0 {
			return fs.SkipDir
		}

		return fileWatcher.Add(path)
	})
}

func handleEvent(fileWatcher *fsnotify.Watcher, mappings []mapping.ResolvedMapping, event fsnotify.Event, options Options) {
	if event.Op&fsnotify.Remove != 0 {
		return
	}

	if event.Op&(fsnotify.Create|fsnotify.Write|fsnotify.Rename) == 0 {
		return
	}

	info, err := os.Stat(event.Name)
	if err != nil {
		logf(options, "event skipped %s: %v\n", event.Name, err)
		return
	}

	if info.IsDir() {
		if event.Op&fsnotify.Create != 0 {
			if err := addDirectories(fileWatcher, event.Name); err != nil {
				logf(options, "watch directory error %s: %v\n", event.Name, err)
			}
		}
		return
	}

	if info.Mode()&os.ModeSymlink != 0 {
		logf(options, "skipped %s\n", event.Name)
		return
	}

	resolved, relativePath, ok := findMappingForPath(mappings, event.Name)
	if !ok {
		return
	}

	if options.IgnoreMatcher.Match(relativePath) {
		logf(options, "skipped %s\n", event.Name)
		return
	}

	targetPath := filepath.Join(resolved.TargetRoot, filepath.FromSlash(relativePath))
	if err := syncer.CopyFile(event.Name, targetPath); err != nil {
		logf(options, "error %s -> %s: %v\n", event.Name, targetPath, err)
		return
	}

	logf(options, "copied %s -> %s\n", event.Name, targetPath)
}

func findMappingForPath(mappings []mapping.ResolvedMapping, sourcePath string) (mapping.ResolvedMapping, string, bool) {
	for _, resolved := range mappings {
		relativePath, err := filepath.Rel(resolved.SourceRoot, sourcePath)
		if err != nil {
			continue
		}

		if relativePath == "." || strings.HasPrefix(relativePath, ".."+string(filepath.Separator)) || relativePath == ".." {
			continue
		}

		return resolved, filepath.ToSlash(relativePath), true
	}

	return mapping.ResolvedMapping{}, "", false
}

func logf(options Options, format string, args ...any) {
	if options.Writer == nil {
		return
	}

	fmt.Fprintf(options.Writer, format, args...)
}
