package catalog

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"exercise-tui/internal/config"

	"github.com/google/go-cmp/cmp"
)

// The catalog types have only unexported fields, so cmp must be told to look inside them.
var cmpOpts = cmp.AllowUnexported(Catalog{}, Category{}, Exercise{})

var testLangs = map[string]config.Language{
	"go":  {Name: "Go", StubFile: "{id}.go", TestFile: "{id}_test.go", SuiteFile: "{id}_suite_test.go"},
	"php": {Name: "PHP", StubFile: "{Id}.php", TestFile: "{Id}Test.php", SuiteFile: "{Id}SuiteTest.php"},
}

func goFiles(id string) []string {
	return []string{id + ".go", id + "_test.go", "solutions/" + id + ".go", "suite/" + id + "_suite_test.go"}
}

func phpFiles(Id string) []string {
	return []string{Id + ".php", Id + "Test.php", "solutions/" + Id + ".php", "suite/" + Id + "SuiteTest.php"}
}

// addEmptyFiles adds empty files to fsys under dir.
func addEmptyFiles(fsys fstest.MapFS, dir string, files ...string) {
	for _, f := range files {
		fsys[path.Join(dir, f)] = &fstest.MapFile{}
	}
}

func addFile(fsys fstest.MapFS, name, data string) {
	fsys[name] = &fstest.MapFile{Data: []byte(data)}
}

func taskMD(frontMatter string) string {
	return "---\n" + frontMatter + "---\n# Task\n"
}

type statErrFS struct{ fs.FS }

func (statErrFS) Stat(string) (fs.FileInfo, error) {
	return nil, fs.ErrPermission
}

func TestExercise_Accessors(t *testing.T) {
	ex := Exercise{
		catDir: "algorithms", details: ChallengeDetails, id: "a01", slug: "clean-palindrome", dir: "a01-clean-palindrome",
		task: taskMeta{
			Tier: "1", Time: "O(n)", Space: "O(1) extra", EstTime: "2 h", Skills: []string{"strings", "two-pointers"},
		},
	}
	if ex.CategoryDir() != "algorithms" || ex.ID() != "a01" || ex.Slug() != "clean-palindrome" ||
		ex.Dir() != "a01-clean-palindrome" {
		t.Errorf("unexpected accessors: %q %q %q %q", ex.CategoryDir(), ex.ID(), ex.Slug(), ex.Dir())
	}
	if ex.Tier() != "1" || ex.Time() != "O(n)" || ex.Space() != "O(1) extra" || ex.EstTime() != "2 h" {
		t.Errorf("unexpected accessors: %q %q %q %q", ex.Tier(), ex.Time(), ex.Space(), ex.EstTime())
	}
	if ex.Details() != ChallengeDetails {
		t.Errorf("Details() = %v, want ChallengeDetails", ex.Details())
	}
	if diff := cmp.Diff([]string{"strings", "two-pointers"}, ex.Skills()); diff != "" {
		t.Errorf("Skills() mismatch (-want +got):\n%s", diff)
	}

	// Skills returns a copy.
	ex.Skills()[0] = "changed"
	if got := ex.Skills()[0]; got != "strings" {
		t.Errorf("changing the returned skills changed the exercise's to %q", got)
	}
}

func TestBuild(t *testing.T) {
	fsys := fstest.MapFS{}
	// Both languages, front matter with every key.
	addEmptyFiles(fsys, "algorithms/a01-clean-palindrome", goFiles("a01")...)
	addEmptyFiles(fsys, "algorithms/a01-clean-palindrome", phpFiles("A01")...)
	addFile(fsys, "algorithms/a01-clean-palindrome/TASK.md", taskMD(`id: a01
title: Clean palindrome
tier: 1
skills: [strings, two-pointers]
time: O(n)
space: O(1)
`))
	// Go only, no title in the front matter.
	addEmptyFiles(fsys, "algorithms/a10-tree-depth-and-levels", goFiles("a10")...)
	addFile(fsys, "algorithms/a10-tree-depth-and-levels/TASK.md", taskMD("id: a10\n"))
	// No language at all.
	addFile(fsys, "challenges/c01-text-stats-cli/TASK.md", taskMD(`id: c01
title: Text stats CLI
est_time: 1.5-2 h
`))
	// PHP, and only the Go stub.
	addEmptyFiles(fsys, "challenges/c02-log-analyzer", phpFiles("C02")...)
	addEmptyFiles(fsys, "challenges/c02-log-analyzer", "c02.go")
	addFile(fsys, "challenges/c02-log-analyzer/TASK.md", taskMD(`id: c02
title: Log analyzer
`))
	addFile(fsys, "challenges/README.md", "")

	got, err := Build(fsys, testLangs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := &Catalog{
		categories: []Category{
			{dir: "algorithms", name: "Algorithms", details: AlgorithmDetails, exercises: []Exercise{
				{
					catDir:  "algorithms",
					details: AlgorithmDetails,
					id:      "a01",
					slug:    "clean-palindrome",
					dir:     "a01-clean-palindrome",
					title:   "1. Clean palindrome",
					task: taskMeta{
						ID:     "a01",
						Title:  "Clean palindrome",
						Tier:   "1",
						Time:   "O(n)",
						Space:  "O(1)",
						Skills: []string{"strings", "two-pointers"},
					},
					langs: []string{"go", "php"},
				},
				{
					catDir:  "algorithms",
					details: AlgorithmDetails,
					id:      "a10",
					slug:    "tree-depth-and-levels",
					dir:     "a10-tree-depth-and-levels",
					title:   "10. Tree Depth And Levels",
					task:    taskMeta{ID: "a10"},
					langs:   []string{"go"},
				},
			}},
			{dir: "challenges", name: "Challenges", details: ChallengeDetails, exercises: []Exercise{
				{
					catDir:  "challenges",
					details: ChallengeDetails,
					id:      "c01",
					slug:    "text-stats-cli",
					dir:     "c01-text-stats-cli",
					title:   "1. Text stats CLI",
					task:    taskMeta{ID: "c01", Title: "Text stats CLI", EstTime: "1.5-2 h"},
				},
				{
					catDir:  "challenges",
					details: ChallengeDetails,
					id:      "c02",
					slug:    "log-analyzer",
					dir:     "c02-log-analyzer",
					title:   "2. Log analyzer",
					task:    taskMeta{ID: "c02", Title: "Log analyzer"},
					langs:   []string{"php"},
				},
			}},
		},
		errors: []string{
			"challenges/c02-log-analyzer: go has stub, missing c02_test.go, solutions/c02.go, suite/c02_suite_test.go",
		},
		warnings: []string{"challenges/README.md: ignored, not an exercise directory"},
	}
	if diff := cmp.Diff(want, got, cmpOpts); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestBuild_MissingCategories(t *testing.T) {
	fsys := fstest.MapFS{}
	addEmptyFiles(fsys, "challenges/c01-calculator", goFiles("c01")...)
	addFile(fsys, "challenges/c01-calculator/TASK.md", taskMD("id: c01\n"))

	got, err := Build(fsys, testLangs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := &Catalog{categories: []Category{
		{dir: "challenges", name: "Challenges", details: ChallengeDetails, exercises: []Exercise{
			{
				catDir:  "challenges",
				details: ChallengeDetails,
				id:      "c01",
				slug:    "calculator",
				dir:     "c01-calculator",
				title:   "1. Calculator",
				task:    taskMeta{ID: "c01"},
				langs:   []string{"go"},
			},
		}},
	}}
	if diff := cmp.Diff(want, got, cmpOpts); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestBuild_Findings(t *testing.T) {
	const dir = "algorithms/a01-two-sum"
	tests := []struct {
		name         string
		setup        func(fstest.MapFS)
		wantErrors   []string
		wantWarnings []string
	}{
		{
			name:  "complete exercise",
			setup: func(fstest.MapFS) {},
		},
		{
			name:         "file in category directory",
			setup:        func(f fstest.MapFS) { addFile(f, "algorithms/.DS_Store", "") },
			wantWarnings: []string{"algorithms/.DS_Store: ignored, not an exercise directory"},
		},
		{
			name:         "file with an exercise name",
			setup:        func(f fstest.MapFS) { addFile(f, "algorithms/a02-three-sum", "") },
			wantWarnings: []string{"algorithms/a02-three-sum: ignored, not an exercise directory"},
		},
		{
			name:         "directory with a non-matching name",
			setup:        func(f fstest.MapFS) { addEmptyFiles(f, "algorithms/Bad_Name", "a.go") },
			wantWarnings: []string{"algorithms/Bad_Name: ignored, not an exercise directory"},
		},
		{
			name:         "number out of range",
			setup:        func(f fstest.MapFS) { addEmptyFiles(f, "algorithms/a99999999999999999999-big", "a.go") },
			wantWarnings: []string{"algorithms/a99999999999999999999-big: ignored, not an exercise directory"},
		},
		{
			name: "language partially present",
			setup: func(f fstest.MapFS) {
				delete(f, dir+"/solutions/a01.go")
				delete(f, dir+"/suite/a01_suite_test.go")
			},
			wantErrors: []string{dir + ": go has stub and test, missing solutions/a01.go, suite/a01_suite_test.go"},
		},
		{
			name: "language absent",
			setup: func(f fstest.MapFS) {
				for _, name := range goFiles("a01") {
					delete(f, path.Join(dir, name))
				}
			},
		},
		{
			name:         "TASK.md missing",
			setup:        func(f fstest.MapFS) { delete(f, dir+"/TASK.md") },
			wantWarnings: []string{dir + "/TASK.md: missing"},
		},
		{
			name:         "no front matter",
			setup:        func(f fstest.MapFS) { addFile(f, dir+"/TASK.md", "# Task\n") },
			wantWarnings: []string{dir + "/TASK.md: no front matter"},
		},
		{
			name: "unterminated front matter",
			setup: func(f fstest.MapFS) {
				addFile(f, dir+"/TASK.md", `---
id: a01
# Task
`)
			},
			wantWarnings: []string{dir + "/TASK.md: unterminated front matter"},
		},
		{
			name:         "invalid front matter",
			setup:        func(f fstest.MapFS) { addFile(f, dir+"/TASK.md", taskMD("title: [\n")) },
			wantWarnings: []string{dir + "/TASK.md: invalid front matter: yaml: line 2: did not find expected node content"},
		},
		{
			name:         "front matter id differs",
			setup:        func(f fstest.MapFS) { addFile(f, dir+"/TASK.md", taskMD("id: a02\n")) },
			wantWarnings: []string{dir + `/TASK.md: front matter id "a02" differs from the folder id "a01"`},
		},
		{
			name:  "front matter without id",
			setup: func(f fstest.MapFS) { addFile(f, dir+"/TASK.md", taskMD("title: Two sum\n")) },
		},
		{
			name:  "hints.yaml missing",
			setup: func(f fstest.MapFS) { delete(f, dir+"/hints.yaml") },
		},
		{
			name:         "hints.yaml invalid",
			setup:        func(f fstest.MapFS) { addFile(f, dir+"/hints.yaml", "hints: [\n") },
			wantWarnings: []string{dir + "/hints.yaml: yaml: line 1: did not find expected node content"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fsys := fstest.MapFS{}
			addEmptyFiles(fsys, dir, goFiles("a01")...)
			addFile(fsys, dir+"/TASK.md", taskMD("id: a01\n"))
			addFile(fsys, dir+"/hints.yaml", `hints:
  - level: 1
    text: Use a map.
`)
			tt.setup(fsys)

			got, err := Build(fsys, testLangs)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if diff := cmp.Diff(tt.wantErrors, got.errors); diff != "" {
				t.Errorf("errors mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tt.wantWarnings, got.warnings); diff != "" {
				t.Errorf("warnings mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestBuild_LanguageSupport(t *testing.T) {
	const dir = "algorithms/a01-two-sum"
	all := goFiles("a01")

	for i, missing := range all {
		t.Run("missing "+missing, func(t *testing.T) {
			fsys := fstest.MapFS{}
			addEmptyFiles(fsys, dir, slices.Delete(slices.Clone(all), i, i+1)...)

			got, err := Build(fsys, testLangs)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if langs := got.categories[0].exercises[0].langs; len(langs) != 0 {
				t.Errorf("got languages %v, want none", langs)
			}
			if len(got.errors) != 1 || !strings.HasSuffix(got.errors[0], "missing "+missing) {
				t.Errorf("got errors %q, want one naming %q as missing", got.errors, missing)
			}
		})
	}
}

func TestBuild_Title(t *testing.T) {
	const dir = "algorithms/a10-tree-depth-and-levels"
	const slugTitle = "10. Tree Depth And Levels"
	tests := []struct {
		name string
		task *string
		want string
	}{
		{"front matter title", new(taskMD("title: Tree depth & levels\n")), "10. Tree depth & levels"},
		{"no title in front matter", new(taskMD("id: a10\n")), slugTitle},
		{"no front matter", new("# Task\n"), slugTitle},
		{"unterminated front matter", new(`---
title: Tree depth & levels
`), slugTitle},
		{"invalid front matter", new(taskMD(`title: Tree depth & levels
skills: 5
`)), slugTitle},
		{"no TASK.md", nil, slugTitle},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fsys := fstest.MapFS{}
			addEmptyFiles(fsys, dir, goFiles("a10")...)
			if tt.task != nil {
				addFile(fsys, dir+"/TASK.md", *tt.task)
			}

			got, err := Build(fsys, testLangs)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if title := got.categories[0].exercises[0].title; title != tt.want {
				t.Errorf("got title %q, want %q", title, tt.want)
			}
		})
	}
}

// writeTree writes files, a map of slash-separated paths to contents, under a new temporary directory and returns it.
func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, data := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func exerciseIDs(c *Catalog) []string {
	var ids []string
	for _, cat := range c.categories {
		for _, ex := range cat.exercises {
			ids = append(ids, ex.id)
		}
	}
	return ids
}

// The cases need a real file system: fstest.MapFS reports these layouts as missing files.
func TestBuild_ExerciseReadErrors(t *testing.T) {
	const dir = "algorithms/a01-two-sum"
	tests := []struct {
		name      string
		change    func(files map[string]string)
		wantError string
	}{
		{
			name: "plain file named suite",
			change: func(f map[string]string) {
				delete(f, dir+"/suite/a01_suite_test.go")
				f[dir+"/suite"] = ""
			},
			wantError: dir + "/suite/a01_suite_test.go: not a directory",
		},
		{
			name: "TASK.md is a directory",
			change: func(f map[string]string) {
				delete(f, dir+"/TASK.md")
				f[dir+"/TASK.md/notes.md"] = ""
			},
			wantError: dir + "/TASK.md: is a directory",
		},
		{
			name:      "hints.yaml is a directory",
			change:    func(f map[string]string) { f[dir+"/hints.yaml/notes.md"] = "" },
			wantError: dir + "/hints.yaml: is a directory",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{
				dir + "/TASK.md":                   taskMD("id: a01\n"),
				"algorithms/a02-three-sum/TASK.md": taskMD("id: a02\n"),
			}
			for _, f := range goFiles("a01") {
				files[path.Join(dir, f)] = ""
			}
			for _, f := range goFiles("a02") {
				files[path.Join("algorithms/a02-three-sum", f)] = ""
			}
			tt.change(files)

			got, err := Build(os.DirFS(writeTree(t, files)), testLangs)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if diff := cmp.Diff([]string{tt.wantError}, got.errors); diff != "" {
				t.Errorf("errors mismatch (-want +got):\n%s", diff)
			}
			// The broken exercise is left out, and the scan goes on with the next one.
			if diff := cmp.Diff([]string{"a02"}, exerciseIDs(got)); diff != "" {
				t.Errorf("exercises mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestBuild_ExerciseReadErrorWithoutPath(t *testing.T) {
	fsys := fstest.MapFS{}
	addEmptyFiles(fsys, "algorithms/a01-two-sum", goFiles("a01")...)

	got, err := Build(statErrFS{FS: fsys}, testLangs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if diff := cmp.Diff([]string{"algorithms/a01-two-sum: permission denied"}, got.errors); diff != "" {
		t.Errorf("errors mismatch (-want +got):\n%s", diff)
	}
	if ids := exerciseIDs(got); len(ids) != 0 {
		t.Errorf("got exercises %v, want none", ids)
	}
}

func TestBuild_CategoryReadError(t *testing.T) {
	got, err := Build(fstest.MapFS{"algorithms": {}}, testLangs)
	if err == nil {
		t.Fatalf("expected an error, got catalog %+v", got)
	}
	if got != nil {
		t.Errorf("expected a nil catalog on error, got %+v", got)
	}
}

func TestCatalog_CategoriesFor(t *testing.T) {
	c := &Catalog{categories: []Category{
		{dir: "algorithms", name: "Algorithms", details: AlgorithmDetails, exercises: []Exercise{
			{id: "a01", langs: []string{"go", "python"}},
			{id: "a02", langs: []string{"python"}},
			{id: "a03"},
		}},
		{dir: "challenges", name: "Challenges", details: ChallengeDetails, exercises: []Exercise{
			{id: "c01", langs: []string{"python"}},
		}},
	}}
	orig := &Catalog{categories: slices.Clone(c.categories)}

	tests := []struct {
		lang string
		want []Category
	}{
		{"go", []Category{
			{dir: "algorithms", name: "Algorithms", details: AlgorithmDetails, exercises: []Exercise{
				{id: "a01", langs: []string{"go", "python"}},
			}},
		}},
		{"python", []Category{
			{dir: "algorithms", name: "Algorithms", details: AlgorithmDetails, exercises: []Exercise{
				{id: "a01", langs: []string{"go", "python"}},
				{id: "a02", langs: []string{"python"}},
			}},
			{dir: "challenges", name: "Challenges", details: ChallengeDetails, exercises: []Exercise{
				{id: "c01", langs: []string{"python"}},
			}},
		}},
		{"php", nil},
	}

	for _, tt := range tests {
		t.Run(tt.lang, func(t *testing.T) {
			if diff := cmp.Diff(tt.want, c.CategoriesFor(tt.lang), cmpOpts); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(orig, c, cmpOpts); diff != "" {
				t.Errorf("catalog was modified (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParseExerciseDir(t *testing.T) {
	valid := []struct {
		dirName string
		want    exerciseName
	}{
		{"a01-clean-palindrome", exerciseName{id: "a01", num: 1, slug: "clean-palindrome"}},
		{"a10-tree-depth-and-levels", exerciseName{id: "a10", num: 10, slug: "tree-depth-and-levels"}},
		{"c1-calculator", exerciseName{id: "c1", num: 1, slug: "calculator"}},
		{"ex007-2048", exerciseName{id: "ex007", num: 7, slug: "2048"}},
	}
	for _, tt := range valid {
		t.Run(tt.dirName, func(t *testing.T) {
			got, ok := parseExerciseDir(tt.dirName)
			if !ok {
				t.Fatalf("%q should be an exercise directory name", tt.dirName)
			}
			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}

	invalid := []struct {
		name    string
		dirName string
	}{
		{"empty", ""},
		{"no number or slug", "a"},
		{"no number", "a-two-sum"},
		{"no letters", "01-two-sum"},
		{"uppercase", "A01-two-sum"},
		{"underscore in id", "a_01-two-sum"},
		{"underscore before slug", "a01_two-sum"},
		{"underscore in slug", "a01-two_sum"},
		{"no slug", "a01"},
		{"empty slug", "a01-"},
		{"leading hyphen in slug", "a01--two-sum"},
		{"trailing hyphen in slug", "a01-two-sum-"},
		{"consecutive hyphens in slug", "a01-two--sum"},
		{"uppercase in slug", "a01-Two-Sum"},
		{"space in slug", "a01-two sum"},
		{"non-ASCII in slug", "a01-café"},
		{"number out of range", "a99999999999999999999-big"},
	}
	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := parseExerciseDir(tt.dirName); ok {
				t.Errorf("%q shouldn't be an exercise directory name, got %+v", tt.dirName, got)
			}
		})
	}
}

func TestJoinAnd(t *testing.T) {
	tests := []struct {
		s    []string
		want string
	}{
		{nil, ""},
		{[]string{"a"}, "a"},
		{[]string{"a", "b"}, "a and b"},
		{[]string{"a", "b", "c"}, "a, b and c"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := joinAnd(tt.s); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSlugToTitle(t *testing.T) {
	tests := []struct {
		name string
		slug string
		want string
	}{
		{"empty", "", ""},
		{"single word", "single", "Single"},
		{"multiple words", "multi-words-slug", "Multi Words Slug"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := slugToTitle(tt.slug); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestExercise_ZeroDetails(t *testing.T) {
	d := Exercise{}.Details()
	if d == AlgorithmDetails || d == ChallengeDetails {
		t.Errorf("zero Exercise has Details() = %v, want neither AlgorithmDetails nor ChallengeDetails", d)
	}
}
