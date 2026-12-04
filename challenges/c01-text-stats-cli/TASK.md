---
id: c01
title: Text stats CLI
skills: [cli-arguments, file-io, regex, counting]
est_time: "1.5-2 h"
---

# C1 — Text stats CLI

**Skills:** argument parsing, file I/O, regex, counting
**Est. time:** 1.5–2 h

## Task

Build a small CLI that tokenizes text and reports word statistics. It must work both
when called by the tests and when run as a program.

## Contract

| Language | File | Public API |
| --- | --- | --- |
| Python | `c01.py` | `tokenize(text: str) -> list[str]`, `stats(text: str, top: int = 5) -> dict`, `main(argv: list[str] \| None = None) -> int` |
| Go | `c01.go` | `Tokenize(text string) []string`, `Analyze(text string, top int) Stats`, `Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int`; `Stats` and `WordCount` are in the stub, and the package is `main` |
| PHP | `C01.php` | `C01::tokenize(string $text): array`, `C01::stats(string $text, int $top = 5): array`, `C01::main(array $args, $stdin = STDIN, $stdout = STDOUT, $stderr = STDERR): int` |
| TypeScript | `c01.ts` | `tokenize(text: string): string[]`, `stats(text: string, top = 5): Stats`, `main(argv?: string[], streams?: Streams): Promise<number>` |

Rules and examples use the Python names; the Contract table gives each language's own.

- Go: the exercise is a command, so its package is `main`. `Analyze` is the stats function
  and has no default for `top`; `Run` is the entry point and gets the arguments after the
  program name plus the three streams.
- PHP: `main` gets the arguments after the script name and three stream resources, so
  tests can pass in-memory streams. The stats array uses the keys listed in rule 2.
- TypeScript: `Stats` is `{ lines, words, unique, avgWordLength, top: [string, number][] }`.
  `main` is async because reading stdin is; `argv` defaults to `process.argv.slice(2)` and
  the streams to `process`'s.

## Rules and edge cases

1. `tokenize(text)` lowercases the text and splits it into words made of the ASCII
   letters `a`–`z`, the digits `0`–`9` and apostrophes. Every other character, including
   non-ASCII letters, separates words, so `"naïve"` gives `["na", "ve"]`. It strips
   apostrophes from both ends of each word and drops empty words.
2. `stats(text, top=5)` returns a record with exactly these fields, named in the
   language's style (`avg_word_length` or `avgWordLength`):
   - `lines`: the number of lines, where `\n`, `\r\n`, `\r` and the other Unicode line
     boundaries end a line and a final line break doesn't start another one
   - `words` and `unique`: total and distinct word counts, where the words are exactly
     what `tokenize(text)` returns (so counting is case-insensitive)
   - `avg_word_length`: rounded to 2 places; `0.0` when there are no words
   - `top`: a list of `(word, count)` pairs, highest count first, ties in alphabetical
     order
3. `main(argv)` parses `PATH [--top N] [--json]`, with the options before or after `PATH`.
   A `PATH` of `-` reads standard input. It *returns* an exit code instead of exiting the
   process.
4. By default it prints the plain report shown below. `--json` prints the stats as
   JSON instead.
5. A missing file prints `error: <path> not found` to stderr, prints nothing to stdout
   and returns `1`.
6. The exercise also runs as a program (`python c01.py notes.txt`, `go run . notes.txt`,
   `php C01.php notes.txt`, `node c01.ts notes.txt`), and its exit status equals `main`'s
   return value.

Output details:

- The plain report is exactly, in this order:

  ```text
  lines: 3
  words: 9
  unique: 6
  avg_word_length: 3.11
  top:
    the: 3
    cat: 2
  ```

  There is no trailing blank line beyond the newline after the last `top` entry, and
  there are two spaces before each word in the `top` list.
- `--json` prints the stats as one line of JSON with the keys `lines`, `words`, `unique`,
  `avg_word_length` and `top`, where `top` is an array of `[word, count]` arrays. Spacing
  inside the JSON is free.
- `avg_word_length` always shows at least one decimal, in both modes: `2.0`, not `2`.
  Rounding ties (an exact `x.xx5`) aren't tested, since languages round them differently.
- `--top N` controls the length of `top` in both modes.

## Examples

With `SAMPLE = "The cat sat.\nThe cat ran away!\nThe end"`:

| Call | Result |
| --- | --- |
| `tokenize("Don't stop—it's 2 AM!")` | `["don't", "stop", "it's", "2", "am"]` |
| `tokenize("'quoted' words''")` | `["quoted", "words"]` |
| `tokenize("")` | `[]` |
| `stats(SAMPLE, top=2)` | `{"lines": 3, "words": 9, "unique": 6, "avg_word_length": 3.11, "top": [("the", 3), ("cat", 2)]}` |
| `stats("")` | `{"lines": 0, "words": 0, "unique": 0, "avg_word_length": 0.0, "top": []}` |
| `stats("b a b a c", top=2)["top"]` | `[("a", 2), ("b", 2)]` |

The examples come from the course's test block and are illustrative, not the full test
set. The hidden suite in `suite/` checks more.

## Stretch goals

These have no tests.

- Accept several files and print per-file stats plus a combined total.
- Add `--stopwords FILE` to exclude common words from `top`.
- Package it with a `pyproject.toml` so `textstats notes.txt` works as an installed
  command.
