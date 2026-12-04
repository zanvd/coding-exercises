# C1 — Text stats CLI

## Approach

`tokenize` lowercases the text, uses a regular expression to pull runs of the ASCII
letters `a`–`z`, the digits `0`–`9` and apostrophes, and strips leading/trailing apostrophes from each run. `stats` reuses
`tokenize`, counts in a hash map, computes the rounded average length, and sorts the
counts by `(-count, word)`. `main` builds a command-line argument parser, reads from standard input or a
file, prints either the JSON dump or the fixed plain report, and returns an exit code.

## Design

- `tokenize` is the single definition of a word; `stats` and the CLI both go through it,
  so `words`, `unique` and `top` always agree.
- `stats` returns a plain map with deterministic key order, which makes the plain report
  trivial to print and the JSON output stable.
- `main` returns an integer and never exits the process itself, so tests can call it directly.
  The program entry point converts the return value into the process exit status.
- File errors are handled at the CLI boundary, not inside `stats`, so the pure functions
  stay free of I/O concerns (standard input is the one exception, because `-` is part of the
  interface).

## Why it is correct

The regular expression implements exactly the stated word alphabet; lowercasing before
matching makes counting case-insensitive. Stripping the apostrophes after matching
removes quotation marks while preserving internal ones like `don't`. Splitting the text into lines
gives the specified line count, including the empty-string case. Sorting by
`(-count, word)` produces highest count first with alphabetical tie-breaking, and
slicing to `top` enforces the requested limit.

## Complexity

- Time: O(n + w log d) — O(n) to scan the text, O(w) to count words, and O(d log d) to
  sort the d distinct words; `top` only needs the first k.
- Space: O(n + d) — the token list and the counter.

## Edge cases

- Empty text: zero lines, zero words, zero unique, average `0.0`, empty `top`.
- Text with only punctuation: `tokenize` returns `[]`, so the same empty-statistics
  branch applies.
- Words made only of apostrophes, e.g. `''''`, strip to the empty string and are dropped.
- Numbers count as words (`2` in the example).
- Non-ASCII letters separate words: `"naïve"` gives `na` and `ve`.
- `-` reads standard input, including when a test replaces it.
- A missing file writes only to stderr and returns 1, leaving stdout empty.

## Alternatives considered

- Plain whitespace splitting plus manual punctuation stripping: fails on punctuation attached to words
  and needs ad-hoc handling of apostrophes; the regex is shorter and matches the spec.
- A counter's most-common helper: orders ties arbitrarily, not alphabetically, so an
  explicit sort key is required.
- Raising from `main` on a missing file: the tests expect a return code of 1, not an
  exception.

## Language notes

### Python

The word pattern spells out `[a-z0-9']` because the shorthand classes are too broad: `\w`
also matches `_` and non-ASCII letters, and so does `str.isalpha()` for the letters.

`argparse` accepts `None` for `argv`, which automatically means `sys.argv[1:]`; tests pass
a list instead. `json.dumps` serializes tuples as arrays, which is exactly what the JSON
test expects. `print` adds the newline after the last `top` entry and nowhere else.

### Go

A Go program that runs as a command must be `package main`, so this exercise is the one
package not named after its id; tests in `package main` work as usual, and `go run .
notes.txt` replaces `python c01.py notes.txt`. `main` only calls `os.Exit(Run(os.Args[1:],
os.Stdin, os.Stdout, os.Stderr))`, and everything testable lives in `Run`, which takes the
streams as `io.Reader` and `io.Writer` instead of using globals. That is the Go version of
Python's `main(argv) -> int`, and it lets the tests use `strings.Reader` and
`bytes.Buffer` where Python monkeypatches `sys.stdin` and uses `capsys`.

The `flag` package plays `argparse`'s part with a `flag.NewFlagSet(..., flag.ContinueOnError)`
(so a bad flag returns an error instead of exiting), but it stops at the first positional
argument, so `PATH --top 2` would leave `--top 2` unparsed. The solution parses again after
each positional argument. `flag` treats a lone `-` as a positional argument, so stdin works
without special-casing. `os.ReadFile` reports a missing file as an error that matches
`errors.Is(err, fs.ErrNotExist)`, which is the check for Python's `FileNotFoundError`.

A Go string is bytes, and the word rule is ASCII, so `strings.FieldsFunc` splits on every
byte that is not `a`–`z`, `0`–`9` or `'` (and on every non-ASCII rune) after
`strings.ToLower`, and `strings.Trim(word, "'")` strips the apostrophes. Go has no
`Counter.most_common`: the solution sorts the words alphabetically and then stable-sorts
by count, which leaves ties in alphabetical order.

`encoding/json` follows the struct tags for the keys, but it would encode a `WordCount`
as an object and a nil slice as `null`. A `MarshalJSON` method on `WordCount` makes each
entry the array `["the", 3]`, and the solution always builds a non-nil `Top` so that empty
input gives `"top": []`. Go has no `round(x, 2)`; formatting with
`strconv.FormatFloat(x, 'f', 2, 64)` and parsing back rounds the exact value as Python
does. The plain report prints the float with `FormatFloat(x, 'f', -1, 64)` and adds `.0`
to a whole number, since Go would print `2` where Python prints `2.0`.

### PHP

There is no `argparse`, and `getopt` only reads the process's own arguments and stops at the first
non-option, so `main` walks `$args` by hand. It accepts `--json`, `--top N` and `--top=N` in any order around
the one `PATH`, and `-` counts as a path. Anything else prints a usage line to stderr and returns 2, the
status `argparse` exits with. `main` takes the three streams as parameters, defaulting to `STDIN`, `STDOUT`
and `STDERR`, so the tests pass `php://memory` streams and read back what was written. The script part at
the bottom runs only when the file is the entry script (`get_included_files()[0] === __FILE__`), and passes
`main`'s return value to `exit`.

`is_file` checks the path before reading, so a missing file never reaches `file_get_contents`, which would
emit a warning. A directory is reported as not found too. `array_count_values` does the counting, but PHP turns a numeric word such as `"2"` into the
int key `2`, so the words are cast back to strings, and `strcmp` breaks ties, where `<=>` would compare
numeric strings as numbers. `usort` with `$b[1] <=> $a[1] ?: strcmp(...)` sorts by count, then word.

`json_encode` drops the `.0` of a whole float unless it gets `JSON_PRESERVE_ZERO_FRACTION`, and that flag
also makes the plain report print `2.0` and `0.0` as Python does. PHP's `json_encode` leaves out the spaces
`json.dumps` puts after `:` and `,`. Line counting splits on the same breaks as `str.splitlines()`, written as
UTF-8 bytes so the pattern works without the `u` flag, which would make `preg_split` fail on invalid UTF-8.
`round` rounds halves away from zero, while Python rounds the exact binary value, so a tie such as `9 / 8`
gives `1.13` here and `1.12` in Python; no test hits a tie.

### TypeScript

The word pattern spells out `/[a-z0-9']+/g` for the same reason as in Python: `\w` also matches `_`. `match`
returns `null`, not an empty array, when nothing matches, hence `?? []`. Counting uses a `Map`, and the ranking
sorts its entries by count, then by word with `<`, which compares code units like Python's sort; `localeCompare`
would order words by the locale's collation instead. `slice(0, top)` cuts the list just as `ranked[:top]` does.
`Number(x.toFixed(2))` rounds the average; it differs from Python's `round` only on an exact binary tie such as
`1.125`, where it rounds up and Python rounds to even. JavaScript prints a whole number without a decimal, so the
report formats the average with `toFixed(1)` when `Number.isInteger` says it is whole, matching Python's `2.0`.
`String.prototype.split` with a pattern of every line boundary `splitlines` knows reproduces its line count.

`parseArgs` from `node:util` takes the place of `argparse`: one positional `PATH`, `--top` as a string that is
checked and converted, and `--json` as a boolean. It treats a lone `-` as a positional and accepts options before
or after it. Bad arguments throw, and `main` turns that into a message and exit code 2, as `argparse` does. Reading
stdin is asynchronous in Node, so `main` is `async` and resolves to the exit code. Its streams are a parameter
that defaults to `process`, which has `stdin`, `stdout` and `stderr`, so a test passes `Readable.from([...])` and
collecting writables instead of patching globals. `text()` from `node:stream/consumers` reads a whole stream as
UTF-8. A missing file is the `ENOENT` code on the error from `readFile`; any other error is rethrown.

`import.meta.main` is true only when Node runs the file directly (`node c01.ts notes.txt`), so the same file is
a module for the tests and a script. Node runs `.ts` files by stripping the types, which works because the file
uses only erasable syntax. Setting `process.exitCode` rather than calling `process.exit` lets stdout finish
flushing before the process ends.
