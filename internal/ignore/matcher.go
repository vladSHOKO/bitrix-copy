package ignore

import (
	"path"
	"strings"
)

type Matcher struct {
	patterns []string
}

func New(patterns []string) Matcher {
	normalized := make([]string, 0, len(patterns))
	for _, pattern := range patterns {
		pattern = normalize(pattern)
		if pattern == "" {
			continue
		}

		normalized = append(normalized, pattern)
	}

	return Matcher{patterns: normalized}
}

func (matcher Matcher) Match(relativePath string) bool {
	relativePath = normalize(relativePath)
	if relativePath == "" || relativePath == "." {
		return false
	}

	for _, pattern := range matcher.patterns {
		if matchesPattern(pattern, relativePath) {
			return true
		}
	}

	return false
}

func matchesPattern(pattern string, relativePath string) bool {
	if strings.HasSuffix(pattern, "/**") {
		prefix := strings.TrimSuffix(pattern, "/**")
		return relativePath == prefix || strings.HasPrefix(relativePath, prefix+"/")
	}

	if !strings.Contains(pattern, "/") {
		if strings.ContainsAny(pattern, "*?[") {
			matched, err := path.Match(pattern, path.Base(relativePath))
			return err == nil && matched
		}

		return hasSegment(relativePath, pattern)
	}

	if strings.ContainsAny(pattern, "*?[") {
		matched, err := path.Match(pattern, relativePath)
		return err == nil && matched
	}

	return relativePath == pattern
}

func hasSegment(relativePath string, segment string) bool {
	for _, current := range strings.Split(relativePath, "/") {
		if current == segment {
			return true
		}
	}

	return false
}

func normalize(value string) string {
	value = strings.TrimSpace(value)
	value = strings.ReplaceAll(value, "\\", "/")
	value = path.Clean(value)
	value = strings.TrimPrefix(value, "./")
	if value == "." {
		return ""
	}

	return value
}
