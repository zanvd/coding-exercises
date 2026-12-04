<p align="center"><img src="assets/logo.svg" width="128" alt="Coding Exercises logo"></p>
<p align="center">
  <a href="https://github.com/zanvd/coding-exercises/actions/workflows/test.yml">
    <img src="https://github.com/zanvd/coding-exercises/actions/workflows/test.yml/badge.svg" alt="test">
  </a>
  <a href="https://github.com/zanvd/coding-exercises/actions/workflows/release.yml">
    <img src="https://github.com/zanvd/coding-exercises/actions/workflows/release.yml/badge.svg" alt="release">
  </a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/zanvd/coding-exercises" alt="MIT license"></a>
  <a href="https://github.com/zanvd/coding-exercises/releases/latest">
    <img src="https://img.shields.io/github/v/release/zanvd/coding-exercises" alt="latest release">
  </a>
</p>

# Coding Exercises

A self-contained set of algorithm exercises (`a01`–`a15`) and longer code challenges (`c01`–`c05`) in
Python, Go, PHP and TypeScript, with a terminal UI for browsing tasks, running tests, revealing hints and
tracking progress.

Every task folder contains the description, hints, a starter stub per language, the visible tests, a `suite/`
folder with stricter tests, and reference solutions under `solutions/`.
**Solve first, then compare.** The stub in the task folder is what you edit; reading `solutions/` before you have
a working answer defeats the point of the exercise.

Contributions are welcome, see [CONTRIBUTING.md](CONTRIBUTING.md).

## Getting started

1. Install the toolchain for the language(s) you want to use (see [Toolchains](#toolchains)), or use
   [Docker](#docker).
2. Get the TUI: `make install` downloads the latest release, `make build` builds it from source.
3. Run `./exercises`, pick a task and a language, and edit the stub in your own editor.

You can also skip the TUI and use `make test` / `make suite` directly (see [Running the tests](#running-the-tests)).

## Task index

| ID | Title | Folder | Tier / est. time |
| --- | --- | --- | --- |
| a01 | Clean palindrome | [`algorithms/a01-clean-palindrome`](algorithms/a01-clean-palindrome) | Tier 1 |
| a02 | Two sum | [`algorithms/a02-two-sum`](algorithms/a02-two-sum) | Tier 1 |
| a03 | Best time to buy | [`algorithms/a03-best-time-to-buy`](algorithms/a03-best-time-to-buy) | Tier 1 |
| a04 | First occurrence | [`algorithms/a04-first-occurrence`](algorithms/a04-first-occurrence) | Tier 1 |
| a05 | Balanced brackets | [`algorithms/a05-balanced-brackets`](algorithms/a05-balanced-brackets) | Tier 1 |
| a06 | Merge intervals | [`algorithms/a06-merge-intervals`](algorithms/a06-merge-intervals) | Tier 2 |
| a07 | Longest unique run | [`algorithms/a07-longest-unique-run`](algorithms/a07-longest-unique-run) | Tier 2 |
| a08 | Top-k frequent | [`algorithms/a08-top-k-frequent`](algorithms/a08-top-k-frequent) | Tier 2 |
| a09 | Count islands | [`algorithms/a09-count-islands`](algorithms/a09-count-islands) | Tier 2 |
| a10 | Tree depth & levels | [`algorithms/a10-tree-depth-and-levels`](algorithms/a10-tree-depth-and-levels) | Tier 2 |
| a11 | Fewest coins | [`algorithms/a11-fewest-coins`](algorithms/a11-fewest-coins) | Tier 3 |
| a12 | Edit distance | [`algorithms/a12-edit-distance`](algorithms/a12-edit-distance) | Tier 3 |
| a13 | Cheapest route | [`algorithms/a13-cheapest-route`](algorithms/a13-cheapest-route) | Tier 3 |
| a14 | Course order | [`algorithms/a14-course-order`](algorithms/a14-course-order) | Tier 3 |
| a15 | LRU cache | [`algorithms/a15-lru-cache`](algorithms/a15-lru-cache) | Tier 3 |
| c01 | Text stats CLI | [`challenges/c01-text-stats-cli`](challenges/c01-text-stats-cli) | 1.5–2 h |
| c02 | Log analyzer | [`challenges/c02-log-analyzer`](challenges/c02-log-analyzer) | 2–3 h |
| c03 | Calculator | [`challenges/c03-calculator`](challenges/c03-calculator) | 2–3 h |
| c04 | Transactional key-value store | [`challenges/c04-transactional-kv-store`](challenges/c04-transactional-kv-store) | 2–3 h |
| c05 | Sudoku solver | [`challenges/c05-sudoku-solver`](challenges/c05-sudoku-solver) | 2–3 h |

Every task is available in all four languages and has a reference solution in each.

## Layout

```
.
├── Makefile                     # test and suite; build/install delegate to tui/
├── <language package files>     # one set per language, see below
├── .github/workflows/           # test.yml (TUI + solutions), release.yml
├── .tmp/  .make-tmp/            # test-run scratch dirs, git-ignored
├── exercises                    # the TUI binary (built or installed), git-ignored
├── algorithms/
│   └── a01-clean-palindrome/
│       ├── TASK.md              # description + YAML front matter
│       ├── hints.yaml           # hints, easiest first
│       ├── <stub>               # one per language; this is what you edit
│       ├── <visible test>       # one per language
│       ├── suite/
│       │   └── <suite test>     # one per language; stricter, additive tests
│       └── solutions/
│           ├── <stub>           # reference solution, same file name as the stub
│           └── EXPLANATION.md   # shared by all languages
├── challenges/
│   └── c01-text-stats-cli/      # same layout
└── tui/                         # the TUI: config.yaml, Go sources, docker/, scripts/
```

File names per language (`{id}` is the task id, `{Id}` the same with its first letter uppercased):

| Language | Stub / solution | Visible test | Suite test | Package files in the root |
| --- | --- | --- | --- | --- |
| Python | `{id}.py` | `test_{id}.py` | `test_{id}_suite.py` | `pyproject.toml`, `.python-version` |
| Go | `{id}.go` | `{id}_test.go` | `{id}_suite_test.go` | `go.mod` |
| PHP | `{Id}.php` | `{Id}Test.php` | `{Id}SuiteTest.php` | `composer.json`, `composer.lock`, `phpunit.xml` |
| TypeScript | `{id}.ts` | `{id}.test.ts` | `{id}.suite.test.ts` | `package.json`, `package-lock.json`, `tsconfig.json`, `vitest.config.ts` |

Rules:

- One level of task folders below `algorithms/` and `challenges/`; `suite/` and `solutions/` are the only
  subfolders.
- `solutions/` is flat. Each solution has exactly the stub's file name, so it can stand in for the stub without
  edits.
- A test file means "this language is implemented for this task"; `solutions/<stub>` means "a reference solution
  exists". There is no metadata listing languages.
- Task folders are self-contained: no shared library code and no imports between tasks.

## Running the tests

| Command | What it runs |
| --- | --- |
| `make test` | visible tests of all tasks, in place (no `suite/`); fails until you solve the stubs |
| `make test TASK=a01-clean-palindrome` | visible tests of one task |
| `make suite` | visible and `suite/` tests together, on a scratch copy of each task; fails on the stubs |
| `make suite SOURCE=solution` | the same, with each solution copied over the stub; must pass |

Every command takes `LANG=<lang>` (`python`, the default, `go`, `php` or `typescript`) and covers only the
tasks that have a stub for that language, e.g. `make suite LANG=go SOURCE=solution`.

`make suite` copies each task (without `solutions/` and `suite/`) into `.make-tmp/<id>-<random>/`, copies the
contents of `suite/` on top, runs the language's test runner there and removes the copy, also on failure and
Ctrl+C. Nothing is written inside the task folders.

`suite/` holds stricter tests (property checks, larger inputs, alternative valid answers). A suite test may only
check requirements stated in `TASK.md`.

Each timed test file has a single time-limit constant, so a slower machine can be accommodated in one place:

| Language | Time-limit constant |
| --- | --- |
| Python | module-level `TIME_LIMIT` |
| Go | `timeLimit` |
| PHP | class constant `TIME_LIMIT` |
| TypeScript | `TIME_LIMIT` |

### Toolchains

Tests run with the toolchain on your machine, unless [Docker](#docker) is turned on. Where a language has a
project-local runner, it is used before one on your `PATH`.

| Language | Needs | Project-local runner |
| --- | --- | --- |
| Python | Python 3.14 (`.python-version`) and pytest | `.venv/bin` |
| Go | Go 1.27 | none |
| PHP | PHP 8.5 with `mbstring`, then `composer install` | `vendor/bin` |
| TypeScript | Node 22.18 or later, then `npm install` | `node_modules/.bin` |

## The TUI

`exercises` is a terminal UI for browsing tasks, running tests, revealing hints, viewing solutions and tracking
progress.

| Command | What it does |
| --- | --- |
| `make install` | downloads the latest release for your platform into `./exercises`, verifying its sha256 (`VERSION=v1.2.3` pins a release) |
| `make build` | builds from source into `./exercises` (needs Go 1.27; `VERSION=<v>` sets the embedded version, default `dev`) |
| `make -C tui test lint` | TUI unit tests, `gofmt` check and `go vet` |

`make install` needs `curl` and `sha256sum` (or `shasum` on macOS). Releases cover Linux and macOS on amd64 and
arm64. A release is published by pushing a `v*` tag; the GitHub Actions workflow builds the binaries and a
`checksums.txt`.

### Docker

Turn on Docker in the TUI's Settings screen (or set `docker: true` in the git-ignored `tui/settings.yaml`) to run
tests inside a per-language image instead. Images are built on first use from `tui/docker/<language>.Dockerfile`
and tagged `exercises-<language>:<hash>`; `make docker-clean` removes them. Files are written as your own user,
so nothing in the repository becomes root-owned.

Caveat: dependencies installed on the host (`node_modules/`, `vendor/`) may contain native binaries for your host
OS, e.g. macOS, that fail inside the Linux container. Install them inside the container, or use a separate
checkout for Docker runs.

## Discovery

Everything is derived from the filesystem; there is no index file to keep in sync:

| Fact | Derived from |
| --- | --- |
| Category, ID | Parent directory and exercise directory name (`algorithms/a01-...`) |
| Title, tier, skills, time and space | `TASK.md` YAML front matter |
| Hints and reveal order | `hints.yaml` (`level` 1 → 3) |
| Languages available | test-file names |
| Reference solution and explanation | `solutions/<stub>` + `EXPLANATION.md` |
| Stricter tests | `suite/` |
| Complexity requirement | `TASK.md` `time`, `space` and `## Complexity` |

`TASK.md` front matter: `title` (falls back to the directory slug), `skills`, plus `tier`, `time` and `space`
(algorithms) or `est_time` (challenges). `id` is optional and only checked against the directory name.

Languages themselves are defined in [`tui/config.yaml`](tui/config.yaml).
