# Contributing

Contributions are welcome through pull requests:

- **Fixes**: wrong or unclear task descriptions, hints, tests or solutions, Makefile or tooling bugs.
- **TUI changes**: features and fixes for the terminal UI in `tui/`.
- **New exercises**: algorithms or challenges.
- **New languages**: a language added to the existing exercises.

For anything larger than a fix, consider opening an issue first so the approach can be agreed on before you
spend time on it.

## Pull requests

- Keep a pull request to one topic.
- Use [Conventional Commits](https://www.conventionalcommits.org/) for commit messages, e.g.
  `fix(a07): accept empty input`, `feat(tui): filter by tier`.
- Make sure CI passes: it runs the TUI's lint and tests, and `make suite SOURCE=solution` for every language.
- Update [README.md](README.md) when your change affects it.

## Fixes to exercises

A fix to a task's behaviour usually touches more than one file. Keep them in step:

- `TASK.md` is the source of truth. Tests may only check requirements stated there.
- If tests change, change them in **every** language that has the task, so all languages test the same thing.
- Reference solutions must still pass: `make suite LANG=<lang> TASK=<task> SOURCE=solution` for each language.
- Stubs must still fail the tests, but compile/import cleanly.

## TUI changes

The TUI is a Go module in `tui/`. Describe the behaviour change and the reason for it in the pull request.

```bash
make -C tui fmt
```

```bash
make -C tui lint test
```

```bash
make build
```

## New exercises

1. Create `algorithms/aNN-<slug>/` or `challenges/cNN-<slug>/` with the next free id.
2. Add `TASK.md` with YAML front matter (`id`, `title`, `skills`, plus `tier`, `time` and `space` for
   algorithms or `est_time` for challenges) and a `## Complexity` section for algorithms. Use an existing task as
   a template.
3. Add `hints.yaml` with hints from `level` 1 (gentlest) to 3.
4. For each language you provide, add the stub, the visible test, `suite/<suite test>` and
   `solutions/<stub>`, using the file names listed in the README's [Layout](README.md#layout). At least one
   language is required; providing all current languages is preferred.
5. Add `solutions/EXPLANATION.md`, one file shared by all languages.
6. Add the task to the [Task index](README.md#task-index) in the README.

Rules:

- The task folder is self-contained: no shared code and no imports from other tasks.
- The stub has the signature and a placeholder body only.
- Visible tests cover the core requirements; `suite/` adds stricter, additive cases (edge cases, property checks,
  larger inputs). Timed tests use the language's single time-limit constant.
- Verify with `make test LANG=<lang> TASK=<task>` (fails on the stub) and
  `make suite LANG=<lang> TASK=<task> SOURCE=solution` (passes).

## New languages

1. Add the language to [tui/config.yaml](tui/config.yaml): stub, test and suite file names, test and suite
   commands, and any project-local `path`.
2. Add `tui/docker/<language>.Dockerfile`.
3. Add the language's package files to the repository root, and its build/dependency directories to
   `.gitignore`.
4. Add a `LANG` branch to the root [Makefile](Makefile) (`STUB`, `TEST_PATH`, `TEST_CMD`, `SUITE_CMD`) and to
   `LANGS`.
5. Add the language to the `solutions` matrix in [.github/workflows/test.yml](.github/workflows/test.yml).
6. Port the exercises: stub, visible test, suite test and solution for each task. Port all of them in one pull
   request if you can; partial coverage is fine, since languages are discovered per task from the test files.
7. Document the language in the README's file-name, time-limit and toolchain tables.

`make suite LANG=<lang> SOURCE=solution` must pass for every ported task.
