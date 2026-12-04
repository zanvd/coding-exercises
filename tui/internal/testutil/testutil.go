// Package testutil holds helpers shared by the tests. No production code imports it.
package testutil

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The language entries of a test config.yaml, indented to sit under "languages:".
const (
	Python = `  python:
    name: Python
    stub_file: "{id}.py"
    test_file: "test_{id}.py"
    suite_file: "test_{id}_suite.py"
    test_cmd: ["pytest", "test_{id}.py"]
    suite_cmd: ["pytest", "-o", "addopts=", "."]
    dockerfile: docker/python.Dockerfile
`
	Go = `  go:
    name: Go
    stub_file: "{id}.go"
    test_file: "{id}_test.go"
    suite_file: "{id}_suite_test.go"
    test_cmd: [go, test]
    suite_cmd: [go, test]
    dockerfile: docker/go.Dockerfile
`
	PHP = `  php:
    name: PHP
    stub_file: "{Id}.php"
    test_file: "{Id}Test.php"
    suite_file: "{Id}SuiteTest.php"
    test_cmd: [phpunit]
    suite_cmd: [phpunit]
    dockerfile: docker/php.Dockerfile
`
)

// Config returns a config.yaml with the given language entries (Python, Go, PHP).
func Config(languages ...string) string {
	return "languages:\n" + strings.Join(languages, "")
}

// NewRepo creates a repository root with tui/config.yaml set to config and the given files (slash-separated path ->
// content), and returns the root. An entry for tui/config.yaml in files replaces config.
func NewRepo(t *testing.T, config string, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	WriteFile(t, filepath.Join(root, "tui", "config.yaml"), config, 0o644)
	for name, data := range files {
		WriteFile(t, filepath.Join(root, filepath.FromSlash(name)), data, 0o644)
	}
	return root
}

// WriteFile writes content to path with exactly the given mode, creating missing parent directories.
func WriteFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil { // bypass umask
		t.Fatal(err)
	}
}
