// Package exercises is the TUI's view of the repository on disk: the catalog, the progress and the settings, and the
// commands to run an exercise. The UI reads and writes the repository's data only through [App].
package exercises

import (
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"time"

	"exercise-tui/internal/catalog"
	"exercise-tui/internal/config"
	"exercise-tui/internal/progress"
	"exercise-tui/internal/runner"
	"exercise-tui/internal/update"
)

// App is everything the TUI needs from disk, opened once at startup.
type App struct {
	root     string // repository root
	config   *config.Config
	settings *config.Settings
	// settingsErr is why settings.yaml couldn't be loaded at startup, or nil. It is cleared by the next successful save.
	settingsErr error
	progress    *progress.File
	catalog     *catalog.Catalog
}

// Language is a configured language.
type Language struct {
	Key  string // the key in config.yaml, such as python
	Name string // the display name, such as Python
}

// Open finds the repository root from start, opens the config, settings and progress there, and scans the exercises.
// It fails if there is no root, the config is invalid or a category directory can't be read. Settings and progress
// never fail: a bad file puts them in their fallback mode.
func Open(start string) (*App, error) {
	root, err := findRoot(start)
	if err != nil {
		return nil, err
	}
	cfg, err := config.Load(filepath.Join(root, configRelPath))
	if err != nil {
		return nil, err
	}
	c, err := catalog.Build(os.DirFS(root), cfg.Languages)
	if err != nil {
		return nil, err
	}
	a := &App{root: root, config: cfg, catalog: c}
	a.settings, a.settingsErr = config.LoadSettings(a.settingsPath())
	a.progress = progress.Open(filepath.Join(root, "tui", "progress.yaml"))
	return a, nil
}

// Root returns the repository root.
func (a *App) Root() string {
	return a.root
}

// Findings returns the findings of the scan for every configured language, each formatted as "<path>: <message>".
// The scan ran in Open.
func (a *App) Findings() (errs, warns []string) {
	return a.catalog.Findings()
}

// Languages returns the languages supported by at least one exercise, ordered by name.
func (a *App) Languages() []Language {
	var langs []Language
	for _, key := range a.config.SortedLangKeys() {
		if len(a.catalog.CategoriesFor(key)) > 0 {
			langs = append(langs, Language{Key: key, Name: a.config.Languages[key].Name})
		}
	}
	return langs
}

// Timeout returns the run timeout.
func (a *App) Timeout() time.Duration {
	return a.config.Timeout
}

// Settings returns a copy of the current settings.
func (a *App) Settings() config.Settings {
	return *a.settings
}

// SettingsErr returns why settings.yaml couldn't be loaded at startup, or nil. It is cleared by the next successful
// save.
func (a *App) SettingsErr() error {
	return a.settingsErr
}

// SaveSettings applies change to settings.yaml as a locked read-modify-write and adopts the settings as written, which
// include hand edits made since startup. On failure the file and the in-memory settings are left as they were.
func (a *App) SaveSettings(change func(*config.Settings)) error {
	s, err := config.SaveSettings(a.settingsPath(), change)
	if err != nil {
		return err
	}
	a.settings, a.settingsErr = s, nil
	return nil
}

func (a *App) settingsPath() string {
	return filepath.Join(a.root, "tui", "settings.yaml")
}

// UpdateRepo returns the repository for update checks, which is zero if updates aren't configured.
func (a *App) UpdateRepo() update.Repo {
	return a.config.Update.Repo
}

// ProgressReadOnly returns why progress is read-only for this session, or nil if it can be written.
func (a *App) ProgressReadOnly() error {
	return a.progress.ReadOnly()
}

// command returns the command for a run of kind in the language lang. dir is the absolute run directory: the exercise
// directory for a tests run, or the scratch directory for a suite run. It must be inside the repository root.
//
// With docker, the command runs in a container: {root} and {dir} expand to the paths in the container, and the
// language's path isn't applied. The Docker setting is passed in, so the command can be built outside the UI's update
// loop.
func (a *App) command(
	ex catalog.Exercise, lang string, kind runner.Kind, dir string, docker bool,
) (runner.Command, error) {
	l, err := a.language(lang)
	if err != nil {
		return runner.Command{}, err
	}
	var argv []string
	switch kind {
	case runner.KindTests:
		argv = l.TestCmd
	case runner.KindSuite:
		argv = l.SuiteCmd
	default:
		return runner.Command{}, fmt.Errorf("unknown run kind %q", kind)
	}
	dir = filepath.Clean(dir)
	reldir, err := filepath.Rel(a.root, dir)
	if err != nil || !filepath.IsLocal(reldir) {
		return runner.Command{}, fmt.Errorf("run directory %s is outside the repository root %s", dir, a.root)
	}

	p := config.NewPlaceholders(ex.ID(), ex.Slug())
	p["root"] = a.root
	p["dir"] = dir
	p["reldir"] = reldir

	c := runner.Command{Kind: kind, Dir: dir, Timeout: a.config.Timeout}
	if docker {
		p["root"] = runner.DockerRoot
		p["dir"] = path.Join(runner.DockerRoot, filepath.ToSlash(reldir))
		c.Docker = &runner.Docker{
			Language:   lang,
			Dockerfile: filepath.Join(a.root, "tui", l.Dockerfile),
			Root:       a.root,
			Workdir:    p["dir"],
		}
	} else {
		for _, d := range l.Path {
			c.Path = append(c.Path, p.Expand(d))
		}
	}
	for _, arg := range argv {
		c.Argv = append(c.Argv, p.Expand(arg))
	}
	for _, key := range slices.Sorted(maps.Keys(l.Env)) {
		c.Env = append(c.Env, key+"="+p.Expand(l.Env[key]))
	}
	return c, nil
}

func (a *App) language(key string) (config.Language, error) {
	l, ok := a.config.Languages[key]
	if !ok {
		return config.Language{}, fmt.Errorf("unknown language %q", key)
	}
	return l, nil
}
