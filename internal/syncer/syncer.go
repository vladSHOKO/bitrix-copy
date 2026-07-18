package syncer

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"BitrixCopyChanges/internal/ignore"
	"BitrixCopyChanges/internal/mapping"
)

type Options struct {
	IgnoreMatcher ignore.Matcher
	Verbose       bool
	Writer        io.Writer
}

type Result struct {
	Copied  int
	Skipped int
	Errors  int
}

func Sync(mappings []mapping.ResolvedMapping, options Options) (Result, error) {
	var result Result
	var syncErrors []error

	for _, resolved := range mappings {
		mappingResult, err := syncMapping(resolved, options)
		result.Copied += mappingResult.Copied
		result.Skipped += mappingResult.Skipped
		result.Errors += mappingResult.Errors

		if err != nil {
			syncErrors = append(syncErrors, err)
		}
	}

	if len(syncErrors) > 0 {
		return result, errors.Join(syncErrors...)
	}

	return result, nil
}

func syncMapping(resolved mapping.ResolvedMapping, options Options) (Result, error) {
	var result Result
	var copyErrors []error

	sourceFS := os.DirFS(resolved.SourceRoot)
	walkErr := WalkFiles(sourceFS, WalkOptions{
		IgnoreMatcher: options.IgnoreMatcher,
		OnSkipped: func(relativePath string) {
			sourcePath := filepath.Join(resolved.SourceRoot, filepath.FromSlash(relativePath))
			logf(options, "skipped %s\n", sourcePath)
		},
	}, func(relativePath string, entry fs.DirEntry) error {
		sourcePath := filepath.Join(resolved.SourceRoot, filepath.FromSlash(relativePath))
		targetPath := filepath.Join(resolved.TargetRoot, filepath.FromSlash(relativePath))

		if err := CopyFile(sourcePath, targetPath); err != nil {
			result.Errors++
			copyErr := fmt.Errorf("copy %s -> %s: %w", sourcePath, targetPath, err)
			copyErrors = append(copyErrors, copyErr)
			logf(options, "error %s -> %s: %v\n", sourcePath, targetPath, err)
			return nil
		}

		result.Copied++
		logf(options, "copied %s -> %s\n", sourcePath, targetPath)
		return nil
	})
	result.Skipped += walkErr.Skipped
	result.Errors += walkErr.Errors
	copyErrors = append(copyErrors, walkErr.Errs...)

	if len(copyErrors) > 0 {
		return result, errors.Join(copyErrors...)
	}

	return result, nil
}

type WalkOptions struct {
	IgnoreMatcher ignore.Matcher
	OnSkipped     func(relativePath string)
}

type WalkResult struct {
	Skipped int
	Errors  int
	Errs    []error
}

func WalkFiles(sourceFS fs.FS, options WalkOptions, handleFile func(relativePath string, entry fs.DirEntry) error) WalkResult {
	var result WalkResult

	err := fs.WalkDir(sourceFS, ".", func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			result.Errors++
			result.Errs = append(result.Errs, fmt.Errorf("walk %s: %w", path, walkErr))
			return nil
		}

		if path == "." || entry.IsDir() {
			return nil
		}

		if entry.Type()&fs.ModeSymlink != 0 || options.IgnoreMatcher.Match(path) {
			result.Skipped++
			if options.OnSkipped != nil {
				options.OnSkipped(path)
			}
			return nil
		}

		if err := handleFile(path, entry); err != nil {
			result.Errors++
			result.Errs = append(result.Errs, fmt.Errorf("handle %s: %w", path, err))
		}

		return nil
	})
	if err != nil {
		result.Errors++
		result.Errs = append(result.Errs, err)
	}

	return result
}

func logf(options Options, format string, args ...any) {
	if !options.Verbose || options.Writer == nil {
		return
	}

	fmt.Fprintf(options.Writer, format, args...)
}
