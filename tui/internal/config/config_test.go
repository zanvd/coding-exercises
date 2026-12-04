package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"exercise-tui/internal/store"
	"exercise-tui/internal/testutil"
	"exercise-tui/internal/update"

	"github.com/google/go-cmp/cmp"
)

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "file.yaml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

var pythonYAML = testutil.Config(testutil.Python)

var pythonLang = Language{
	Name:       "Python",
	StubFile:   "{id}.py",
	TestFile:   "test_{id}.py",
	SuiteFile:  "test_{id}_suite.py",
	TestCmd:    []string{"pytest", "test_{id}.py"},
	SuiteCmd:   []string{"pytest", "-o", "addopts=", "."},
	Dockerfile: "docker/python.Dockerfile",
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name string
		data string
		want *Config
	}{
		{
			name: "applies defaults",
			data: pythonYAML,
			want: &Config{
				Timeout:   defaultTimeout,
				Languages: map[string]Language{"python": pythonLang},
			},
		},
		{
			name: "parses timeout",
			data: "timeout: 10s\n" + pythonYAML,
			want: &Config{
				Timeout:   10 * time.Second,
				Languages: map[string]Language{"python": pythonLang},
			},
		},
		{
			name: "parses update",
			data: "update:\n  repo: https://github.com/zanvd/coding-exercises\n" + pythonYAML,
			want: &Config{
				Timeout:   defaultTimeout,
				Update:    Update{Repo: update.Repo{Owner: "zanvd", Name: "coding-exercises"}},
				Languages: map[string]Language{"python": pythonLang},
			},
		},
		{
			name: "parses optional language fields",
			data: pythonYAML + `    path: ["{root}/.venv/bin"]
    env: { PYTHONPATH: "." }
`,
			want: &Config{
				Timeout: defaultTimeout,
				Languages: map[string]Language{
					"python": func() Language {
						l := pythonLang
						l.Path = []string{"{root}/.venv/bin"}
						l.Env = map[string]string{"PYTHONPATH": "."}
						return l
					}(),
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Load(writeTemp(t, tt.data))
			if err != nil {
				t.Fatalf("got error: %v", err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("mismatch (-want, +got):\n%s", diff)
			}
		})
	}
}

func TestLoad_MissingFile(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "config.yaml"))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("want fs.ErrNotExist, got %v", err)
	}
}

func TestLoad_ParseError(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{name: "unparsable timeout", data: "timeout: 1\n" + pythonYAML},
		{name: "unknown field", data: "unknown: test\n" + pythonYAML},
		{name: "unknown language field", data: pythonYAML + "    ext: .py\n"},
		{name: "repo: invalid URL", data: "update:\n  repo: https://gitlab.com/zanvd/coding-exercises\n" + pythonYAML},
		{name: "repo: empty string", data: "update:\n  repo: \"\"\n" + pythonYAML},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(writeTemp(t, tt.data))
			if _, ok := errors.AsType[*store.ParseError](err); !ok {
				t.Errorf("want *store.ParseError, got %T: %v", err, err)
			}
		})
	}
}

func TestLoad_RepoErrorNamesLine(t *testing.T) {
	_, err := Load(writeTemp(t, "update:\n  repo: https://gitlab.com/zanvd/coding-exercises\n"+pythonYAML))
	if err == nil || !strings.Contains(err.Error(), "line 2: invalid repository URL") {
		t.Errorf("got %v, want an error naming line 2", err)
	}
}

func TestLoad_NoUpdate(t *testing.T) {
	c, err := Load(writeTemp(t, pythonYAML))
	if err != nil {
		t.Fatal(err)
	}
	if !c.Update.Repo.IsZero() {
		t.Errorf("repo = %v, want zero", c.Update.Repo)
	}
}

func TestLoad_ValidationError(t *testing.T) {
	_, err := Load(writeTemp(t, "timeout: 10s\n"))
	ve, ok := errors.AsType[*validationError](err)
	if !ok || ve.field != "languages" {
		t.Errorf("want validationError for languages, got %v", err)
	}
}

// Tests current live config.yaml file.
func TestLoad_Committed(t *testing.T) {
	if _, err := Load("../../config.yaml"); err != nil {
		t.Fatalf("committed config.yaml is invalid: %v", err)
	}
}

func TestValidate(t *testing.T) {
	langConf := func(mutate func(l *Language)) Language {
		l := pythonLang
		mutate(&l)
		return l
	}
	if err := langConf(func(l *Language) {}).validate(); err != nil {
		t.Fatalf("base language config should be valid, got: %v", err)
	}

	tests := []struct {
		name      string
		validate  func() error
		wantField string
	}{
		{
			name:      "config: zero timeout",
			validate:  Config{Timeout: 0, Languages: map[string]Language{"python": pythonLang}}.validate,
			wantField: "timeout",
		},
		{
			name:      "config: negative timeout",
			validate:  Config{Timeout: -time.Second, Languages: map[string]Language{"python": pythonLang}}.validate,
			wantField: "timeout",
		},
		{
			name:      "config: no languages",
			validate:  Config{Timeout: defaultTimeout}.validate,
			wantField: "languages",
		},
		{
			name: "config: validates language",
			validate: Config{
				Timeout: defaultTimeout,
				Languages: map[string]Language{
					"python": langConf(func(l *Language) { l.Name = "" }),
				},
			}.validate,
			wantField: "name",
		},
		{
			name:      "language: missing name",
			validate:  langConf(func(l *Language) { l.Name = "" }).validate,
			wantField: "name",
		},
		{
			name:      "language: missing stub_file",
			validate:  langConf(func(l *Language) { l.StubFile = "" }).validate,
			wantField: "stub_file",
		},
		{
			name:      "language: missing test_file",
			validate:  langConf(func(l *Language) { l.TestFile = "" }).validate,
			wantField: "test_file",
		},
		{
			name:      "language: missing suite_file",
			validate:  langConf(func(l *Language) { l.SuiteFile = "" }).validate,
			wantField: "suite_file",
		},
		{
			name:      "language: missing test_cmd",
			validate:  langConf(func(l *Language) { l.TestCmd = []string{} }).validate,
			wantField: "test_cmd",
		},
		{
			name:      "language: missing suite_cmd",
			validate:  langConf(func(l *Language) { l.SuiteCmd = []string{} }).validate,
			wantField: "suite_cmd",
		},
		{
			name:      "language: missing dockerfile",
			validate:  langConf(func(l *Language) { l.Dockerfile = "" }).validate,
			wantField: "dockerfile",
		},
		{
			name:      "language: unknown placeholder in stub_file",
			validate:  langConf(func(l *Language) { l.StubFile = "{name}.py" }).validate,
			wantField: "stub_file",
		},
		{
			name:      "language: unknown placeholder in test_file",
			validate:  langConf(func(l *Language) { l.TestFile = "test_{ID}.py" }).validate,
			wantField: "test_file",
		},
		{
			name:      "language: unknown placeholder in suite_file",
			validate:  langConf(func(l *Language) { l.SuiteFile = "{id}_{kind}.py" }).validate,
			wantField: "suite_file",
		},
		{
			name:      "language: {root} not allowed in stub_file",
			validate:  langConf(func(l *Language) { l.StubFile = "{root}/{id}.py" }).validate,
			wantField: "stub_file",
		},
		{
			name:      "language: {dir} not allowed in test_file",
			validate:  langConf(func(l *Language) { l.TestFile = "{dir}/test_{id}.py" }).validate,
			wantField: "test_file",
		},
		{
			name:      "language: {reldir} not allowed in suite_file",
			validate:  langConf(func(l *Language) { l.SuiteFile = "{reldir}_{id}.py" }).validate,
			wantField: "suite_file",
		},
		{
			name:      "language: unknown placeholder in test_cmd",
			validate:  langConf(func(l *Language) { l.TestCmd = []string{"pytest", "{file}"} }).validate,
			wantField: "test_cmd",
		},
		{
			name:      "language: unknown placeholder in suite_cmd",
			validate:  langConf(func(l *Language) { l.SuiteCmd = []string{"pytest", "{file}"} }).validate,
			wantField: "suite_cmd",
		},
		{
			name:      "language: unknown placeholder in path",
			validate:  langConf(func(l *Language) { l.Path = []string{"{home}/bin"} }).validate,
			wantField: "path",
		},
		{
			name:      "language: unknown placeholder in env",
			validate:  langConf(func(l *Language) { l.Env = map[string]string{"A": "{nope}"} }).validate,
			wantField: "env",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.validate()
			if err == nil {
				t.Fatal("expected validation error, got nil")
			}

			ve, ok := errors.AsType[*validationError](err)
			if !ok {
				t.Fatalf("expected validationError, got %T: %v", err, err)
			}
			if ve.field != tt.wantField {
				t.Errorf("field = %q, want %q", ve.field, tt.wantField)
			}
		})
	}
}

func TestValidate_KnownPlaceholders(t *testing.T) {
	l := pythonLang
	l.TestCmd = []string{"x", "{id}", "{Id}", "{slug}", "{root}", "{dir}", "{reldir}"}
	l.Env = map[string]string{"A": "{root}/{dir}"}
	if err := l.validate(); err != nil {
		t.Errorf("known placeholders should be valid, got: %v", err)
	}
}

func TestValidate_LeavesNonPlaceholderBraces(t *testing.T) {
	l := pythonLang
	l.TestCmd = []string{"x", "a{2}", "{}", `{"a": 1}`}
	if err := l.validate(); err != nil {
		t.Errorf("non-placeholder braces should be valid, got: %v", err)
	}
}

func TestSortedLangKeys(t *testing.T) {
	c := Config{Languages: map[string]Language{
		"python": {Name: "Python"},
		"go":     {Name: "go"},
		"ts":     {Name: "TypeScript"},
		"dart":   {Name: "Dart"},
		"alias":  {Name: "Dart"},
	}}
	want := []string{"alias", "dart", "go", "python", "ts"}
	if diff := cmp.Diff(want, c.SortedLangKeys()); diff != "" {
		t.Errorf("mismatch (-want, +got):\n%s", diff)
	}
}
