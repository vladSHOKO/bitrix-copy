package mapping

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"BitrixCopyChanges/internal/config"
)

func Resolve(projectRoot string, mappings []config.Mapping) (Resolution, error) {
	root, err := filepath.Abs(projectRoot)
	if err != nil {
		return Resolution{}, fmt.Errorf("resolve project root %s: %w", projectRoot, err)
	}

	var result Resolution
	for index, cfgMapping := range mappings {
		resolved, warnings, err := resolveOne(root, index, cfgMapping)
		if err != nil {
			return Resolution{}, err
		}

		result.Mappings = append(result.Mappings, resolved...)
		result.Warnings = append(result.Warnings, warnings...)
	}

	return result, nil
}

func resolveOne(projectRoot string, index int, cfgMapping config.Mapping) ([]ResolvedMapping, []string, error) {
	if strings.Count(cfgMapping.From, "*") > 1 {
		return nil, nil, fmt.Errorf("mapping %d: from must not contain more than one wildcard *", index+1)
	}

	targetRoot, err := absoluteInsideProject(projectRoot, cfgMapping.To)
	if err != nil {
		return nil, nil, fmt.Errorf("mapping %d: to %q: %w", index+1, cfgMapping.To, err)
	}

	if !strings.Contains(cfgMapping.From, "*") {
		sourceRoot, err := absoluteInsideProject(projectRoot, cfgMapping.From)
		if err != nil {
			return nil, nil, fmt.Errorf("mapping %d: from %q: %w", index+1, cfgMapping.From, err)
		}

		if err := requireExistingDirectory(sourceRoot); err != nil {
			return nil, nil, fmt.Errorf("mapping %d: from %q: %w", index+1, cfgMapping.From, err)
		}

		return []ResolvedMapping{{SourceRoot: sourceRoot, TargetRoot: targetRoot}}, nil, nil
	}

	sourcePattern, err := absoluteInsideProject(projectRoot, cfgMapping.From)
	if err != nil {
		return nil, nil, fmt.Errorf("mapping %d: from %q: %w", index+1, cfgMapping.From, err)
	}

	matches, err := filepath.Glob(sourcePattern)
	if err != nil {
		return nil, nil, fmt.Errorf("mapping %d: from %q: invalid wildcard pattern: %w", index+1, cfgMapping.From, err)
	}

	var resolved []ResolvedMapping
	for _, match := range matches {
		if !isInsideProject(projectRoot, match) {
			return nil, nil, fmt.Errorf("mapping %d: resolved source %q is outside project root", index+1, match)
		}

		info, err := os.Stat(match)
		if err != nil {
			return nil, nil, fmt.Errorf("mapping %d: stat resolved source %q: %w", index+1, match, err)
		}

		if !info.IsDir() {
			continue
		}

		resolved = append(resolved, ResolvedMapping{
			SourceRoot: filepath.Clean(match),
			TargetRoot: targetRoot,
		})
	}

	if len(resolved) == 0 {
		return nil, []string{fmt.Sprintf("mapping %d: wildcard from %q did not match any directories", index+1, cfgMapping.From)}, nil
	}

	return resolved, nil, nil
}

func absoluteInsideProject(projectRoot string, path string) (string, error) {
	candidate := filepath.Join(projectRoot, path)
	if !isInsideProject(projectRoot, candidate) {
		return "", fmt.Errorf("path is outside project root %s", projectRoot)
	}

	return candidate, nil
}

func isInsideProject(projectRoot string, path string) bool {
	root := filepath.Clean(projectRoot)
	candidate := filepath.Clean(path)

	relative, err := filepath.Rel(root, candidate)
	if err != nil {
		return false
	}

	return relative == "." || (!strings.HasPrefix(relative, ".."+string(filepath.Separator)) && relative != "..")
}

func requireExistingDirectory(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}

	if !info.IsDir() {
		return fmt.Errorf("source is not a directory")
	}

	return nil
}
