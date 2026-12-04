//go:build suite

package main

import (
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const suiteReport = "lines: 3\nwords: 9\nunique: 6\navg_word_length: 3.11\ntop:\n  the: 3\n  cat: 2\n"

func TestSuiteTokenizeEdgeCases(t *testing.T) {
	tests := []struct {
		text string
		want []string
	}{
		{"Hello WORLD hello", []string{"hello", "world", "hello"}},
		{"rock'n'roll o'clock", []string{"rock'n'roll", "o'clock"}},
		{"'''hi'''", []string{"hi"}},
		{"' '' '''", []string{}},
		// Underscores and hyphens separate words.
		{"snake_case kebab-case", []string{"snake", "case", "kebab", "case"}},
		{"tabs\tand\nnewlines\r\nhere", []string{"tabs", "and", "newlines", "here"}},
		{"route66 4x4", []string{"route66", "4x4"}},
		// Only ASCII letters and digits make up words.
		{"naïve Café", []string{"na", "ve", "caf"}},
		{"x²", []string{"x"}},
		{"...!?", []string{}},
	}
	for _, tt := range tests {
		if got := Tokenize(tt.text); !slices.Equal(got, tt.want) {
			t.Errorf("Tokenize(%q) = %q, want %q", tt.text, got, tt.want)
		}
	}
}

func TestSuiteLineCountMatchesSplitlines(t *testing.T) {
	tests := []struct {
		text  string
		lines int
	}{
		{"one line", 1},
		// A trailing newline doesn't start another line.
		{"a\nb\n", 2},
		{"\n\n", 2},
		{"a\r\nb", 2},
		{"a\rb", 2},
	}
	for _, tt := range tests {
		if got := Analyze(tt.text, 5).Lines; got != tt.lines {
			t.Errorf("Analyze(%q, 5).Lines = %d, want %d", tt.text, got, tt.lines)
		}
	}
}

func TestSuiteTopFive(t *testing.T) {
	text := "a a a a a a b b b b b c c c c d d d e e f g"
	want := []WordCount{{"a", 6}, {"b", 5}, {"c", 4}, {"d", 3}, {"e", 2}}
	if got := Analyze(text, 5).Top; !slices.Equal(got, want) {
		t.Errorf("Analyze(text, 5).Top = %v, want %v", got, want)
	}
}

func TestSuiteTopLongerThanUniqueAndZero(t *testing.T) {
	want := []WordCount{{"b", 2}, {"a", 1}}
	if got := Analyze("b a b", 10).Top; !slices.Equal(got, want) {
		t.Errorf("Analyze(\"b a b\", 10).Top = %v, want %v", got, want)
	}
	if got := Analyze("b a b", 0).Top; len(got) != 0 {
		t.Errorf("Analyze(\"b a b\", 0).Top = %v, want none", got)
	}
}

func TestSuiteAverageIsRounded(t *testing.T) {
	if got := Analyze("a bb bb", 5).AvgWordLength; got != 1.67 {
		t.Errorf("Analyze(\"a bb bb\", 5).AvgWordLength = %v, want 1.67", got)
	}
	if got := Analyze("ab cd", 5).AvgWordLength; got != 2.0 {
		t.Errorf("Analyze(\"ab cd\", 5).AvgWordLength = %v, want 2.0", got)
	}
}

func TestSuiteWordsAreCountedCaseInsensitively(t *testing.T) {
	got := Analyze("Cat cat CAT dog", 5)
	if got.Words != 4 || got.Unique != 2 || len(got.Top) == 0 || got.Top[0] != (WordCount{"cat", 3}) {
		t.Errorf("Analyze(\"Cat cat CAT dog\", 5) = %+v, want 4 words, 2 unique, top {cat 3}", got)
	}
}

func TestSuiteTextWithoutWords(t *testing.T) {
	got := Analyze("!!! ...\n---", 5)
	if got.Lines != 2 || got.Words != 0 || got.Unique != 0 || got.AvgWordLength != 0 || len(got.Top) != 0 {
		t.Errorf("Analyze(\"!!! ...\\n---\", 5) = %+v, want 2 lines and nothing else", got)
	}
}

func TestSuiteCLIJSONHasExactlyTheStats(t *testing.T) {
	path := writeFile(t, "sample.txt", sample)
	code, out, _ := runCLI([]string{path, "--json"}, "")
	if code != 0 {
		t.Fatalf("Run returned %d, want 0", code)
	}
	if strings.Count(out, "\n") != 1 || !strings.HasSuffix(out, "\n") {
		t.Errorf("stdout = %q, want one line of JSON ending in a newline", out)
	}
	want := map[string]any{
		"lines":           3.0,
		"words":           9.0,
		"unique":          6.0,
		"avg_word_length": 3.11,
		"top": []any{
			[]any{"the", 3.0}, []any{"cat", 2.0}, []any{"away", 1.0}, []any{"end", 1.0}, []any{"ran", 1.0},
		},
	}
	if got := decodeJSON(t, out); !reflect.DeepEqual(got, want) {
		t.Errorf("JSON = %v, want %v", got, want)
	}
}

func TestSuiteCLIJSONOfEmptyInputHasAnEmptyTopList(t *testing.T) {
	code, out, _ := runCLI([]string{"-", "--json"}, "")
	if code != 0 {
		t.Fatalf("Run returned %d, want 0", code)
	}
	// A nil slice would encode as null.
	if got := decodeJSON(t, out)["top"]; !reflect.DeepEqual(got, []any{}) {
		t.Errorf(`"top" = %#v, want []`, got)
	}
}

func TestSuiteCLIOptionsBeforeThePath(t *testing.T) {
	path := writeFile(t, "sample.txt", sample)
	code, out, _ := runCLI([]string{"--top", "1", "--json", path}, "")
	if code != 0 {
		t.Fatalf("Run returned %d, want 0", code)
	}
	if got, want := decodeJSON(t, out)["top"], []any{[]any{"the", 3.0}}; !reflect.DeepEqual(got, want) {
		t.Errorf(`"top" = %v, want %v`, got, want)
	}
}

func TestSuiteCLIDefaultTopIsFive(t *testing.T) {
	path := writeFile(t, "words.txt", "a b c d e f g")
	code, out, _ := runCLI([]string{path, "--json"}, "")
	if code != 0 {
		t.Fatalf("Run returned %d, want 0", code)
	}
	if top, _ := decodeJSON(t, out)["top"].([]any); len(top) != 5 {
		t.Errorf(`"top" has %d entries, want 5`, len(top))
	}
}

func TestSuiteCLIEmptyFileReport(t *testing.T) {
	path := writeFile(t, "empty.txt", "")
	code, out, _ := runCLI([]string{path}, "")
	want := "lines: 0\nwords: 0\nunique: 0\navg_word_length: 0.0\ntop:\n"
	if code != 0 || out != want {
		t.Errorf("Run = %d with stdout %q, want 0 with %q", code, out, want)
	}
}

func TestSuiteCLIStdinPlainReport(t *testing.T) {
	code, out, _ := runCLI([]string{"-", "--top", "2"}, sample)
	if code != 0 || out != suiteReport {
		t.Errorf("Run = %d with stdout %q, want 0 with %q", code, out, suiteReport)
	}
}

func TestSuiteCLIMissingFileMessage(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "nope.txt")
	code, out, errOut := runCLI([]string{missing}, "")
	if want := "error: " + missing + " not found\n"; code != 1 || out != "" || errOut != want {
		t.Errorf("Run = %d, stdout %q, stderr %q; want 1, no stdout and stderr %q",
			code, out, errOut, want)
	}
}

// TestSuiteRunsAsACommand builds the package and runs the binary, so main must pass the
// command-line arguments and standard streams to Run and exit with its code.
func TestSuiteRunsAsACommand(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "c01")
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, out)
	}
	run := func(stdin string, args ...string) (code int, stdout, stderr string) {
		t.Helper()
		cmd := exec.Command(binary, args...)
		cmd.Stdin = strings.NewReader(stdin)
		var out, errOut strings.Builder
		cmd.Stdout, cmd.Stderr = &out, &errOut
		if err := cmd.Run(); err != nil {
			if _, ok := err.(*exec.ExitError); !ok {
				t.Fatal(err)
			}
		}
		return cmd.ProcessState.ExitCode(), out.String(), errOut.String()
	}

	t.Run("file", func(t *testing.T) {
		path := writeFile(t, "sample.txt", sample)
		if code, out, _ := run("", path, "--top", "2"); code != 0 || out != suiteReport {
			t.Errorf("exit %d with stdout %q, want 0 with %q", code, out, suiteReport)
		}
	})
	t.Run("stdin", func(t *testing.T) {
		code, out, _ := run("hello hello world\n", "-", "--json")
		if code != 0 {
			t.Fatalf("exit %d, want 0", code)
		}
		if got := decodeJSON(t, out)["unique"]; got != 2.0 {
			t.Errorf(`"unique" = %v, want 2`, got)
		}
	})
	t.Run("missing file", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "nope.txt")
		code, out, errOut := run("", missing)
		if want := "error: " + missing + " not found\n"; code != 1 || out != "" || errOut != want {
			t.Errorf("exit %d, stdout %q, stderr %q; want 1, no stdout and stderr %q",
				code, out, errOut, want)
		}
	})
}
