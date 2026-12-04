---
id: c03
title: Calculator
skills: [tokenizing, parsing, operator-precedence, exceptions]
est_time: "2-3 h"
---

# C3 — Calculator

**Skills:** tokenizing, parsing, operator precedence, custom exceptions
**Est. time:** 2–3 h

## Task

Build a tokenizer and an expression evaluator that follows Python's arithmetic
semantics, without using the language's own parser or evaluator.

## Contract

| Language | File | Public API |
| --- | --- | --- |
| Python | `c03.py` | `CalcError`, `tokenize(expr: str) -> list[str]`, `evaluate(expr: str) -> int \| float` |
| Go | `c03.go` | `CalcError`, `Number`, `Tokenize(expr string) ([]string, error)`, `Evaluate(expr string) (Number, error)` |
| PHP | `C03.php` | `CalcError` (extends `RuntimeException`), `C03::tokenize(string $expr): array`, `C03::evaluate(string $expr): int\|float` |
| TypeScript | `c03.ts` | `CalcError`, `tokenize(expr: string): string[]`, `evaluate(expr: string): bigint \| number` |

Rules and examples use the Python names; the Contract table gives each language's own.
"Raises `CalcError`" means throwing it, or returning a `*CalcError` in Go.

- Go: `Number` holds either an int (`Int`, a `*big.Int`, since Python ints have no size
  limit) or a float (`Float`, used when `Int` is nil).
- PHP: ints are 64-bit, so an int result or literal that doesn't fit raises `CalcError`
  instead of silently turning into a float.
- TypeScript: a Python int is a `bigint` and a float a `number`, so `evaluate("4 / 2")` is
  `2` (Python's `2.0`) and `evaluate("2 * 2")` is `4n`.

## Rules and edge cases

1. `tokenize(expr)` splits the input into numbers (`12`, `3.5`), written with the ASCII
   digits `0`–`9` and at most one `.`, and the operators
   `+ - * / ** ( )`, skipping whitespace. `**` is one token only when the two stars
   touch. Any other character raises `CalcError`.
2. `evaluate(expr)` gives exactly the result Python would, type included:
   - the usual precedence, with `+ - * /` grouping left to right
   - `**` groups right to left, and binds tighter than a unary minus on its left
     (`-2 ** 2` is -4)
   - unary `-` and `+` work, including doubled (`--3`)
   - `int` inputs stay `int` except through `/`
   - a float result that involves `**` may differ from Python's in the last bit, because
     not every language's power function is correctly rounded; the Go and TypeScript
     tests allow that
3. Every malformed expression, every division by zero and every result that isn't a
   finite real number raises `CalcError`. That covers Python's overflows (a float power
   that overflows, an int too large to convert to a float) and a negative base to a
   fractional power, which gives a complex number in Python. No other error may leak out.
4. Don't use the language's own expression compiler. A test inspects the source for
   forbidden constructs:
   - Python: calls written as `eval` followed by a parenthesis, `exec`, `compile` and the
     `ast` module
   - Go: importing `go/ast`, `go/constant`, `go/parser`, `go/token`, `go/types` or `os/exec`
   - PHP: `eval`, and in the suite also `include` and `require`
   - TypeScript: `eval`, the `Function` constructor and the `vm` module
5. `tokenize` must reject malformed numbers such as `3..2`; a bare `.` is not a number.
6. Whitespace-only and empty input make `evaluate` raise `CalcError`.

## Examples

Tokenizing:

| Input | Result |
| --- | --- |
| `"3.5*(2 - -1)"` | `["3.5", "*", "(", "2", "-", "-", "1", ")"]` |
| `"2**3"` | `["2", "**", "3"]` |
| `"2 * * 3"` | `["2", "*", "*", "3"]` |
| `"2 + x"` | raises `CalcError` |

Expressions that must match Python exactly (value and type):

`"1 + 2 * 3"`, `"(1 + 2) * 3"`, `"10 / 4"`, `"2 ** 3 ** 2"`, `"-2 ** 2"`, `"(-2) ** 2"`,
`"2 * -3"`, `"--3"`, `"1 - 2 - 3"`, `"100 / 10 / 5"`, `"3.5 * (2 - -1)"`, `"  42 "`,
`"2 ** -1"`, `"((((7))))"`, `"8 / (3 - 1) ** 2 + 0.25"`.

Expressions that must raise `CalcError`:

`""`, `"   "`, `"1 +"`, `"(1 + 2"`, `"1 + 2)"`, `"2 * * 3"`, `"1 2"`, `"3..2"`, `"()"`,
`"abc"`, `"1 / 0"`, `"1 / (2 - 2)"`.

The examples come from the course's test block and are illustrative, not the full test
set. The hidden suite in `suite/` checks more.

## Stretch goals

These have no tests.

- Variables and assignment: `x = 3`, then `x * 2`.
- Functions such as `sqrt(x)` and `max(a, b)`.
- Error messages with a caret (`^`) under the offending position.
- A REPL loop, and exact arithmetic with `fractions.Fraction`.
