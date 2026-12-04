package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const sample = "The cat sat.\nThe cat ran away!\nThe end"

// runCLI calls Run with args and stdin, returning the exit code, stdout and stderr.
func runCLI(args []string, stdin string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = Run(args, strings.NewReader(stdin), &out, &errOut)
	return code, out.String(), errOut.String()
}

// writeFile writes text to a file named name in a temporary directory and returns its path.
func writeFile(t *testing.T, name, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// decodeJSON decodes the --json output into a generic map.
func decodeJSON(t *testing.T, out string) map[string]any {
	t.Helper()
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, out)
	}
	return got
}

func TestTokenize(t *testing.T) {
	tests := []struct {
		text string
		want []string
	}{
		{"Don't stop—it's 2 AM!", []string{"don't", "stop", "it's", "2", "am"}},
		{"'quoted' words''", []string{"quoted", "words"}},
		{"", []string{}},
	}
	for _, tt := range tests {
		if got := Tokenize(tt.text); !slices.Equal(got, tt.want) {
			t.Errorf("Tokenize(%q) = %q, want %q", tt.text, got, tt.want)
		}
	}
}

func TestAnalyze(t *testing.T) {
	want := Stats{
		Lines:         3,
		Words:         9,
		Unique:        6,
		AvgWordLength: 3.11,
		Top:           []WordCount{{"the", 3}, {"cat", 2}},
	}
	if got := Analyze(sample, 2); !reflect.DeepEqual(got, want) {
		t.Errorf("Analyze(sample, 2) = %+v, want %+v", got, want)
	}
}

func TestAnalyzeEmpty(t *testing.T) {
	got := Analyze("", 5)
	if got.Lines != 0 || got.Words != 0 || got.Unique != 0 || got.AvgWordLength != 0 || len(got.Top) != 0 {
		t.Errorf("Analyze(\"\", 5) = %+v, want all zero and no top words", got)
	}
}

func TestTiesAreAlphabetical(t *testing.T) {
	want := []WordCount{{"a", 2}, {"b", 2}}
	if got := Analyze("b a b a c", 2).Top; !slices.Equal(got, want) {
		t.Errorf("Analyze(\"b a b a c\", 2).Top = %v, want %v", got, want)
	}
}

func TestCLITextReport(t *testing.T) {
	path := writeFile(t, "sample.txt", sample)
	code, out, _ := runCLI([]string{path, "--top", "2"}, "")
	want := "lines: 3\nwords: 9\nunique: 6\navg_word_length: 3.11\ntop:\n  the: 3\n  cat: 2\n"
	if code != 0 || out != want {
		t.Errorf("Run = %d with stdout %q, want 0 with %q", code, out, want)
	}
}

func TestCLIJSON(t *testing.T) {
	path := writeFile(t, "sample.txt", sample)
	code, out, _ := runCLI([]string{path, "--json", "--top", "1"}, "")
	if code != 0 {
		t.Fatalf("Run returned %d, want 0", code)
	}
	want := []any{[]any{"the", 3.0}}
	if got := decodeJSON(t, out)["top"]; !reflect.DeepEqual(got, want) {
		t.Errorf(`"top" = %v, want %v`, got, want)
	}
}

func TestCLIStdin(t *testing.T) {
	code, out, _ := runCLI([]string{"-", "--json"}, "hello hello world\n")
	if code != 0 {
		t.Fatalf("Run returned %d, want 0", code)
	}
	if got := decodeJSON(t, out)["words"]; got != 3.0 {
		t.Errorf(`"words" = %v, want 3`, got)
	}
}

func TestCLIMissingFile(t *testing.T) {
	code, out, errOut := runCLI([]string{filepath.Join(t.TempDir(), "nope.txt")}, "")
	if code != 1 || out != "" || !strings.Contains(errOut, "not found") {
		t.Errorf("Run = %d, stdout %q, stderr %q; want 1, no stdout and \"not found\" on stderr",
			code, out, errOut)
	}
}
