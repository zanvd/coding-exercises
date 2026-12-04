# C3 — Calculator

## Approach

`tokenize` scans the input once, producing number tokens and single- or double-character
operator tokens, and raises `CalcError` on any other character or malformed number. A
recursive-descent parser then evaluates the token list with one method per precedence
level: `expression` handles `+`/`-`, `term` handles `*`//`/`, `unary` handles prefix signs,
`power` handles right-associative `**`, and `primary` handles numbers and parentheses.
Arithmetic is wrapped so division and overflow errors become `CalcError`.

## Design

- The tokenizer has no knowledge of grammar; it only decides what a token is. This
  keeps number validation (ASCII digits, one dot, at least one digit) in one place.
- The parser keeps a position index and a `peek()` that returns `None` at end of input,
  which makes every "expect this token" check a plain comparison.
- `power` parses its right operand through `unary`, giving `**` both right associativity
  and a tighter binding than a unary minus on its left: `-2 ** 2` is `-(2 ** 2)`.
- `expression` and `term` loop while the next token is one of their operators, which
  gives left associativity and correct mixed precedence.
- `parse()` checks for leftover tokens after the top-level expression, which rejects
  `"1 + 2)"` and `"1 2"`.
- All arithmetic goes through `_apply`, the single place that turns the host
  language's division-by-zero and overflow errors into `CalcError`.

## Why it is correct

The grammar encoded by the methods is the standard arithmetic grammar, with the
precedence order `+ -` < `* /` < unary < `**` < parentheses, so every expression in this
subset parses to the conventional tree and therefore the conventional value and type. Parentheses are handled by recursing into `expression` and requiring the matching
`)`; an unmatched or empty parenthesis raises. Any token the grammar cannot place either
raises in `primary` or remains unconsumed at the end, which `parse()` rejects. Because
`tokenize` rejects unknown characters and malformed numbers, no invalid expression can
slip through as a valid prefix. Division by zero, including `0.0 ** -1`, is converted at
the point of computation, so no raw arithmetic error escapes.

## Complexity

- Time: O(n) — each token is produced once and consumed once by the parser.
- Space: O(n) — the token list and the recursion depth, which is bounded by
  parenthesisation depth and the number of prefix signs.

## Edge cases

- Empty and whitespace-only input: no tokens, `parse()` raises `CalcError`.
- `"2 * * 3"`: tokenizes as two `*` tokens (they do not touch as `**`), and `primary`
  rejects the operator.
- `"3..2"`: rejected while scanning the number because it has two dots.
- `"2 + x"`: rejected in the tokenizer, before parsing starts.
- Non-ASCII digits such as `١` or `²`: also rejected in the tokenizer.
- Unary chains such as `"--3"`, and signs after operators such as `"2 * -3"`.
- Right-associative powers, including `"2 ** -1"` and `"2 ** 3 ** 2"`.
- Deeply parenthesised input such as `"((((7))))"`, and single-number input with spaces.

## Alternatives considered

- A built-in expression evaluator such as `eval`: explicitly forbidden, and the source-inspection test
  enforces the prohibition.
- Shunting-yard: iterative and correct, but it needs separate operator and value stacks
  and is less readable than one function per precedence level.
- A full AST via a general-purpose language parser: forbidden and much larger than needed.
- Tokenising with a regular expression: `3..2` and `2**3` need context-sensitive rules
  (`**` only when adjacent, one dot per number), so a hand-written scan is clearer.

## Language notes

### Python

The tokenizer tests characters against `"0123456789."` rather than using `str.isdigit()`,
which is also true for `١`, `５` and `²`.

`**` with a negative base and a fractional exponent returns a `complex` instead of raising,
so the solution checks the result's type and raises `CalcError`, the same way it turns
`OverflowError` and `ZeroDivisionError` into `CalcError`.

The test uses Python's own evaluator only as an oracle and deliberately calls it with
trusted strings. `pytest.raises` checks the custom exception; returning `int` for integer
arithmetic and `float` for division is automatic because the operations are performed
directly on the parsed ints/floats. `type(result) is type(expected)` is strict on purpose:
`bool` and `int` are different types, and this test would catch an accidental float
promotion.

### Go

Python's result type `int | float` becomes the struct `Number{Int *big.Int; Float
float64}`, where a non-nil `Int` means "int". Two things rule out a plain `float64` or
`int64`. The kind is part of the answer (`6 / 3` is the float `2.0`, `2 * 3` the int `6`),
and Python ints have no size limit, so `2 ** 100` and
`123456789123456789 * 987654321987654321` must stay exact, which only `math/big` can do. A
struct with a nil-able pointer is simpler to use than an interface holding either type,
and the zero `Number` is the float `0`, which matters nowhere because every error comes
with an `error`.

The mixed-type rules have to be written out, where Python applies them automatically:
int with int stays `big.Int` for `+ - *` and for `**` with a non-negative exponent; `/` on
two ints goes through `big.Rat` and `Float64()`, which, like Python, divides exactly and
rounds once; anything else converts both sides to `float64`. That conversion
(`new(big.Float).SetInt(x).Float64()`) rounds to nearest like Python's `float(x)`, and an
int too large for a float is a `CalcError` where Python raises `OverflowError`. Go's float
arithmetic never panics: dividing by `0.0` gives `+Inf`, `math.Pow(0, -1)` gives `+Inf`,
and a negative base to a fractional power gives `NaN` (Python returns a complex number).
So the solution checks those cases itself and returns a `CalcError`. `math.Pow` is also
not correctly rounded the way C's `pow` that Python uses is, so `3.5 ** 3.5` can differ in
the last bit. The tests allow one unit in the last place for results of `**`, and compare
everything else exactly.

`CalcError` is a struct type with an `Error()` method, returned as `*CalcError`, so callers
check it with `errors.As`. A sentinel like `io.EOF` would also work, but each error here
carries its own message. Errors are returned, not panicked, so the recursive-descent
parser passes `(Number, error)` up through every level instead of relying on an exception
to unwind it. The tokenizer works on runes and tests `'0' <= r && r <= '9'`, because
`unicode.IsDigit` is also true for `١`. Go has no `eval`, but `go/types` can evaluate
constant expressions and `go/parser` parses them, so the tests reject those imports
instead of searching for `eval(`.

### PHP

The parser is a small `Parser` class next to `C03`, with one method per precedence level. `CalcError` sits
in the same file and namespace. There's no autoloading, so the test's `require_once` loads both. The
tokenizer scans bytes with `strspn`, so `١`, `²` and any other non-ASCII byte are unexpected characters, and
it skips the six ASCII whitespace characters, while Python's `isspace` also skips Unicode spaces. A number
token is read as a numeric string (`+$token`), which accepts `.5`, `5.` and `007`.

PHP's arithmetic differs from Python's in three ways, and `apply` covers each. First, `/` gives an int when
the division is exact (`6 / 3` is `2`), so the code uses `fdiv`, which always gives a float. Second, PHP's
ints have 64 bits, and `+`, `-`, `*` and `**` turn a result that doesn't fit into a float without a word.
Python's ints have no limit. When both operands are ints and the result should be an int, a float result
means overflow, and `CalcError` is thrown instead of returning an inexact float. The same goes for an int
literal or a negation that doesn't fit. Third, PHP gives `INF` for a zero base with a negative exponent
(and a deprecation warning), and `NAN` for a negative base with a fractional exponent, where Python raises
`ZeroDivisionError` or returns a complex number. Zero bases are checked before computing, and any non-finite
result throws. `**` on two ints is exact while it fits, and an int with a negative exponent gives a float, as
in Python. `//` and `%` aren't part of the language, so their different rounding never comes up.

The suite's random test uses PHP's own `eval` as the oracle, in the test file only. PHP agrees with Python's
grammar for these tokens, including `**` binding tighter than unary minus. The two differences are handled
before evaluating: `.` is string concatenation, so any lone `.` means an error, and `* 1.0` goes before each
`/` to make the division a float division.

### TypeScript

JavaScript has one number type, a float, so Python's `int` and `float` map to `bigint` and `number`. The result
type then carries the same information as in Python: `evaluate("2 * 3")` is `6n` and `evaluate("6 / 3")` is `2`,
the float `2.0`. `bigint` is also exact at any size, as Python's `int` is, so `2 ** 100` and a product of two
18-digit numbers come out exact. A literal with a `.` becomes `Number(token)` and any other `BigInt(token)`.

The rules for mixing follow Python. Two ints stay a `bigint` through `+`, `-`, `*` and a non-negative `**`.
`/`, a negative exponent and any float operand convert both sides to `number`. JavaScript can't mix the two types
in one operation, so the conversion is explicit, and that is where Python's errors are recreated: `Number` of a
huge `bigint` is `Infinity`, where Python raises `OverflowError`, and a float power that overflows or has a zero
base and negative exponent gives `Infinity`, where Python raises. Each of these throws `CalcError`. A negative base
to a fractional power gives `NaN` where Python gives a complex number, which also throws `CalcError`. BigInt throws
a `RangeError` past its maximum size, which is caught too. Unary `+` throws a `TypeError` on a `bigint`, so the
parser returns the operand unchanged instead.

Ints convert to floats one operand at a time, so `/` of two ints above 2^53 can round differently from Python, which
divides them exactly before rounding once. `Math.pow` and the C `pow` that Python uses can also differ in the last
bit for a fractional exponent, which is why the suite compares such floats with a tiny tolerance.

`CalcError` extends `Error` and sets `name`, so stack traces and `toThrow(CalcError)` both work; since ES2015 a
subclass of `Error` keeps its prototype, so `instanceof` works without the old `setPrototypeOf` workaround.
