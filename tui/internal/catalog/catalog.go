// Package catalog scans the exercise directories and describes what it finds: categories, exercises, their TASK.md
// front matter, hints and explanations. The scan collects its problems as findings for --check instead of failing.
package catalog

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"exercise-tui/internal/config"
)

var categories = []Category{
	{dir: "algorithms", name: "Algorithms", details: AlgorithmDetails},
	{dir: "challenges", name: "Challenges", details: ChallengeDetails},
}

// Details selects which details of an exercise are shown. Every category has one. The zero value means "not set".
type Details int

const (
	// AlgorithmDetails are a tier and complexity targets.
	AlgorithmDetails Details = iota + 1
	// ChallengeDetails are an estimated time.
	ChallengeDetails
)

// exDirRe matches an exercise directory name. The groups are the id, its number and the slug.
var exDirRe = regexp.MustCompile(`^([a-z]+(\d+))-([0-9a-z]+(?:-[0-9a-z]+)*)$`)

// Catalog is the result of scanning the exercises.
type Catalog struct {
	categories []Category
	// errors and warnings are the findings for --check, each formatted as "<path>: <message>".
	errors   []string
	warnings []string
}

// Category is a category directory and its exercises.
type Category struct {
	dir       string
	name      string
	details   Details
	exercises []Exercise
}

// Name is the display name, such as Algorithms.
func (c Category) Name() string { return c.name }

// Exercises are ordered by directory name.
func (c Category) Exercises() []Exercise { return c.exercises }

// Exercise is an exercise directory.
type Exercise struct {
	catDir  string   // algorithms
	details Details  // AlgorithmDetails
	id      string   // a01
	slug    string   // clean-palindrome
	dir     string   // a01-clean-palindrome
	title   string   // 1. Clean palindrome
	task    taskMeta // TASK.md front matter, zero if missing or invalid
	langs   []string // keys of the supported languages, sorted
}

// CategoryDir is the directory of the exercise's category, relative to the repository root.
func (e Exercise) CategoryDir() string { return e.catDir }

func (e Exercise) Details() Details { return e.details }

// ID is the id from the directory name, such as a01.
func (e Exercise) ID() string { return e.id }

// Slug is the slug from the directory name, such as clean-palindrome.
func (e Exercise) Slug() string { return e.slug }

// Dir is the name of the exercise directory, inside its category directory.
func (e Exercise) Dir() string { return e.dir }

// Title is the number and the title, such as "1. Clean palindrome".
func (e Exercise) Title() string { return e.title }

// Tier is empty if the front matter has none.
func (e Exercise) Tier() string { return e.task.Tier }

// Time is the time complexity target of an algorithm.
func (e Exercise) Time() string { return e.task.Time }

// Space is the space complexity target of an algorithm. It may be empty.
func (e Exercise) Space() string { return e.task.Space }

// EstTime is the estimated time of a challenge.
func (e Exercise) EstTime() string { return e.task.EstTime }

// Skills returns a copy of the skills from the front matter.
func (e Exercise) Skills() []string { return slices.Clone(e.task.Skills) }

// Build scans the category directories of fsys, which is rooted at the repository root, for exercises and the
// languages in langs they support.
//
// Missing category directories are skipped. Entries that aren't exercises and problems with exercise files don't stop
// the scan either; they are recorded as findings instead. An exercise with a file that can't be read is left out.
// Only a failure to read a category directory, other than it being missing, is returned.
func Build(fsys fs.FS, langs map[string]config.Language) (*Catalog, error) {
	c := &Catalog{}
	for _, cat := range categories {
		entries, err := fs.ReadDir(fsys, cat.dir)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			dir := path.Join(cat.dir, entry.Name())
			name, ok := parseExerciseDir(entry.Name())
			if !ok || !entry.IsDir() {
				c.warnf(dir, "ignored, not an exercise directory")
				continue
			}
			ex, err := c.scanExercise(fsys, cat, entry.Name(), name, langs)
			if err != nil {
				c.readError(dir, err)
				continue
			}
			cat.exercises = append(cat.exercises, ex)
		}
		c.categories = append(c.categories, cat)
	}
	return c, nil
}

// Findings returns the findings of the scan for every configured language, each formatted as "<path>: <message>".
func (c *Catalog) Findings() (errs, warns []string) {
	return c.errors, c.warnings
}

// CategoriesFor returns the categories with at least one exercise that supports lang, each holding only those
// exercises.
func (c *Catalog) CategoriesFor(lang string) []Category {
	var found []Category
	for _, cat := range c.categories {
		var exercises []Exercise
		for _, ex := range cat.exercises {
			if slices.Contains(ex.langs, lang) {
				exercises = append(exercises, ex)
			}
		}
		if len(exercises) > 0 {
			cat.exercises = exercises
			found = append(found, cat)
		}
	}
	return found
}

// scanExercise reads the exercise directory exDir in the category cat and records its findings. It fails if a file
// can't be read for a reason other than being missing.
func (c *Catalog) scanExercise(
	fsys fs.FS, cat Category, exDir string, name exerciseName, langs map[string]config.Language,
) (Exercise, error) {
	dir := path.Join(cat.dir, exDir)
	task, err := c.readTask(fsys, dir, name.id)
	if err != nil {
		return Exercise{}, err
	}
	supported, err := c.supportedLangs(fsys, dir, config.NewPlaceholders(name.id, name.slug), langs)
	if err != nil {
		return Exercise{}, err
	}
	if err = c.checkHints(fsys, dir); err != nil {
		return Exercise{}, err
	}

	title := task.Title
	if title == "" {
		title = slugToTitle(name.slug)
	}
	return Exercise{
		catDir:  cat.dir,
		details: cat.details,
		id:      name.id,
		slug:    name.slug,
		dir:     exDir,
		title:   fmt.Sprintf("%d. %s", name.num, title),
		task:    task,
		langs:   supported,
	}, nil
}

// readTask returns the front matter of the exercise's TASK.md. A missing file or unusable front matter is a warning
// and gives zero metadata.
func (c *Catalog) readTask(fsys fs.FS, dir, id string) (taskMeta, error) {
	name := path.Join(dir, "TASK.md")
	data, err := fs.ReadFile(fsys, name)
	if errors.Is(err, fs.ErrNotExist) {
		c.warnf(name, "missing")
		return taskMeta{}, nil
	}
	if err != nil {
		return taskMeta{}, err
	}

	task, _, err := parseTask(string(data))
	if err != nil {
		c.warnf(name, "%v", err)
	}
	if task.ID != "" && task.ID != id {
		c.warnf(name, "front matter id %q differs from the folder id %q", task.ID, id)
	}
	return task, nil
}

// supportedLangs returns the keys of the languages that have the required files. A language with only some of them
// is an error.
func (c *Catalog) supportedLangs(
	fsys fs.FS, dir string, p config.Placeholders, langs map[string]config.Language,
) ([]string, error) {
	var supported []string
	for _, key := range slices.Sorted(maps.Keys(langs)) {
		var have, missing []string
		for _, f := range langFiles(langs[key], p) {
			ok, err := exists(fsys, path.Join(dir, f.name))
			if err != nil {
				return nil, err
			}
			if ok {
				have = append(have, f.role)
			} else {
				missing = append(missing, f.name)
			}
		}

		switch {
		case len(missing) == 0:
			supported = append(supported, key)
		case len(have) > 0:
			c.errorf(dir, "%s has %s, missing %s", key, joinAnd(have), strings.Join(missing, ", "))
		}
	}
	return supported, nil
}

// checkHints warns about a hints.yaml that can't be parsed. A missing file is fine.
func (c *Catalog) checkHints(fsys fs.FS, dir string) error {
	name := path.Join(dir, "hints.yaml")
	data, err := fs.ReadFile(fsys, name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err = ParseHints(data); err != nil {
		c.warnf(name, "%v", err)
	}
	return nil
}

// readError records the error that stopped the scan of the exercise in dir. The finding names the path that failed if
// err has one.
func (c *Catalog) readError(dir string, err error) {
	if pe, ok := errors.AsType[*fs.PathError](err); ok {
		c.errorf(pe.Path, "%v", pe.Err)
		return
	}
	c.errorf(dir, "%v", err)
}

func (c *Catalog) errorf(name, format string, args ...any) {
	c.errors = append(c.errors, name+": "+fmt.Sprintf(format, args...))
}

func (c *Catalog) warnf(name, format string, args ...any) {
	c.warnings = append(c.warnings, name+": "+fmt.Sprintf(format, args...))
}

// exerciseName is the parsed name of an exercise directory.
type exerciseName struct {
	id   string // a01
	num  int    // 1
	slug string // clean-palindrome
}

// parseExerciseDir parses an exercise directory name. It reports false if name isn't one.
func parseExerciseDir(name string) (exerciseName, bool) {
	m := exDirRe.FindStringSubmatch(name)
	if m == nil {
		return exerciseName{}, false
	}
	// The regex guarantees digits, so this only fails if the number is out of range.
	num, err := strconv.Atoi(m[2])
	if err != nil {
		return exerciseName{}, false
	}
	return exerciseName{id: m[1], num: num, slug: m[3]}, true
}

// langFile is one of the files a language needs, named relative to the exercise directory.
type langFile struct {
	role string
	name string
}

// langFiles returns the four files an exercise needs to support the language.
func langFiles(l config.Language, p config.Placeholders) []langFile {
	stub := p.Expand(l.StubFile)
	return []langFile{
		{role: "stub", name: stub},
		{role: "test", name: p.Expand(l.TestFile)},
		{role: "solution", name: path.Join("solutions", stub)},
		{role: "suite", name: path.Join("suite", p.Expand(l.SuiteFile))},
	}
}

func exists(fsys fs.FS, name string) (bool, error) {
	_, err := fs.Stat(fsys, name)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

// joinAnd joins entries with the last one having an "and" in front.
func joinAnd(s []string) string {
	if len(s) < 2 {
		return strings.Join(s, "")
	}
	return strings.Join(s[:len(s)-1], ", ") + " and " + s[len(s)-1]
}

// slugToTitle title-cases a slug. The directory regex guarantees lowercase ASCII, so uppercasing the first byte is
// enough.
func slugToTitle(s string) string {
	words := strings.Fields(strings.ReplaceAll(s, "-", " "))
	for i, w := range words {
		words[i] = strings.ToUpper(w[:1]) + w[1:]
	}
	return strings.Join(words, " ")
}
