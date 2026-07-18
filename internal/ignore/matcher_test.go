package ignore

import "testing"

func TestMatcherMatchesExactFileAndDirectoryNames(t *testing.T) {
	matcher := New([]string{"debug.log", "cache"})

	assertMatch(t, matcher, "debug.log")
	assertMatch(t, matcher, "nested/debug.log")
	assertMatch(t, matcher, "cache/file.php")
	assertNoMatch(t, matcher, "debug.log.php")
}

func TestMatcherMatchesExtensionPatternsInAnyDirectory(t *testing.T) {
	matcher := New([]string{"*.tmp", "*.swp"})

	assertMatch(t, matcher, "file.tmp")
	assertMatch(t, matcher, "nested/file.tmp")
	assertMatch(t, matcher, "nested/file.swp")
	assertNoMatch(t, matcher, "nested/file.php")
}

func TestMatcherMatchesDirectoryTreePatterns(t *testing.T) {
	matcher := New([]string{".git/**", ".idea/**"})

	assertMatch(t, matcher, ".git")
	assertMatch(t, matcher, ".git/config")
	assertMatch(t, matcher, ".idea/workspace.xml")
	assertNoMatch(t, matcher, "src/.gitignore")
}

func assertMatch(t *testing.T, matcher Matcher, relativePath string) {
	t.Helper()

	if !matcher.Match(relativePath) {
		t.Fatalf("expected %q to match", relativePath)
	}
}

func assertNoMatch(t *testing.T, matcher Matcher, relativePath string) {
	t.Helper()

	if matcher.Match(relativePath) {
		t.Fatalf("expected %q not to match", relativePath)
	}
}
