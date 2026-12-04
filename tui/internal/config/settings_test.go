package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"exercise-tui/internal/store"

	"github.com/google/go-cmp/cmp"
)

func TestLoadSettings(t *testing.T) {
	tests := []struct {
		name string
		data string
		want *Settings
	}{
		{
			name: "empty file gives defaults",
			data: "",
			want: &Settings{CheckUpdates: true},
		},
		{
			name: "parses settings",
			data: `check_updates: false
docker: true
`,
			want: &Settings{CheckUpdates: false, Docker: true},
		},
		{
			name: "keeps defaults for missing keys",
			data: "docker: true\n",
			want: &Settings{CheckUpdates: true, Docker: true},
		},
		{
			name: "ignores unknown keys",
			data: `check_updates: false
unknown: test
docker: true
`,
			want: &Settings{CheckUpdates: false, Docker: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := LoadSettings(writeTemp(t, tt.data))
			if err != nil {
				t.Fatalf("got error: %v", err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("mismatch (-want, +got):\n%s", diff)
			}
		})
	}
}

func TestLoadSettings_MissingFile(t *testing.T) {
	got, err := LoadSettings(filepath.Join(t.TempDir(), "settings.yaml"))
	if err != nil {
		t.Fatalf("got error: %v", err)
	}
	if diff := cmp.Diff(&Settings{CheckUpdates: true}, got); diff != "" {
		t.Errorf("mismatch (-want, +got):\n%s", diff)
	}
}

func TestLoadSettings_ParseError(t *testing.T) {
	got, err := LoadSettings(writeTemp(t, "docker: [\n"))

	if _, ok := errors.AsType[*store.ParseError](err); !ok {
		t.Fatalf("want *store.ParseError, got %T: %v", err, err)
	}
	if diff := cmp.Diff(&Settings{CheckUpdates: true}, got); diff != "" {
		t.Errorf("want defaults alongside the error (-want, +got):\n%s", diff)
	}
}

func toggleDocker(s *Settings) { s.Docker = !s.Docker }

func TestSaveSettings_CreatesMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.yaml")

	got, err := SaveSettings(path, toggleDocker)
	if err != nil {
		t.Fatalf("got error: %v", err)
	}

	if diff := cmp.Diff(&Settings{Docker: true, CheckUpdates: true}, got); diff != "" {
		t.Errorf("returned settings mismatch (-want, +got):\n%s", diff)
	}
	onDisk, err := LoadSettings(path)
	if err != nil {
		t.Fatalf("got error: %v", err)
	}
	if diff := cmp.Diff(got, onDisk); diff != "" {
		t.Errorf("file differs from the returned settings (-returned, +file):\n%s", diff)
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o644 {
		t.Errorf("got mode %v, want 0644", fi.Mode().Perm())
	}
}

func TestSaveSettings_KeepsHandEdit(t *testing.T) {
	// The file holds a value the running TUI doesn't know about, as if it was edited by hand after startup.
	path := writeTemp(t, "docker: false\ncheck_updates: false\n")

	got, err := SaveSettings(path, toggleDocker)
	if err != nil {
		t.Fatalf("got error: %v", err)
	}

	if diff := cmp.Diff(&Settings{Docker: true, CheckUpdates: false}, got); diff != "" {
		t.Errorf("mismatch (-want, +got):\n%s", diff)
	}
	onDisk, err := LoadSettings(path)
	if err != nil {
		t.Fatalf("got error: %v", err)
	}
	if diff := cmp.Diff(got, onDisk); diff != "" {
		t.Errorf("file differs from the returned settings (-returned, +file):\n%s", diff)
	}
}

func TestSaveSettings_DropsUnknownKeys(t *testing.T) {
	path := writeTemp(t, "docker: false\nfuture_option: 1\n")

	if _, err := SaveSettings(path, toggleDocker); err != nil {
		t.Fatalf("got error: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "future_option") {
		t.Errorf("unknown key kept in file:\n%s", data)
	}
}

func TestSaveSettings_ParseErrorLeavesFileUntouched(t *testing.T) {
	const content = "docker: [\n"
	path := writeTemp(t, content)

	got, err := SaveSettings(path, toggleDocker)

	if _, ok := errors.AsType[*store.ParseError](err); !ok {
		t.Fatalf("want *store.ParseError, got %T: %v", err, err)
	}
	if got != nil {
		t.Errorf("got settings %+v alongside the error", got)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != content {
		t.Errorf("file changed: got %q, want %q", data, content)
	}
}

func TestSaveSettings_WriteError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "settings.yaml")

	got, err := SaveSettings(path, toggleDocker)

	if err == nil {
		t.Fatalf("got settings %+v, want an error", got)
	}
	if got != nil {
		t.Errorf("got settings %+v alongside the error", got)
	}
}
