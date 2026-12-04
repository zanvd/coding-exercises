# C2 — Log analyzer

## Approach

`parse_line` splits on whitespace, requires exactly five fields, validates each field
with a narrow conversion, and builds a `Request`. `read_requests` is a lazy stream that
parses each line and yields only the valid requests. `summarize` consumes its input in a
single loop, accumulating counts, durations, minute buckets and `(ms, index, path)`
records, then computes the percentile and rankings at the end.

## Design

- `Request` is immutable so parsed entries are safe to share and compare by value.
- Parsing and streaming are separate: `parse_line` is pure, `read_requests` adds
  laziness, and `summarize` works with any iterable of requests.
- `summarize` never iterates the input twice. Everything needed for the final result is
  accumulated during the one pass, so a one-shot stream is enough.
- `slowest` records keep the request index so ties can be resolved by the original order
  without relying on sort stability.
- The minute key is the UTC timestamp formatted as `%Y-%m-%dT%H:%M`, which sorts
  chronologically and is exactly the required output format.

## Why it is correct

Every malformed condition in the task maps to a specific check: field count, a method
membership test, a full-match of the timestamp's exact shape followed by a parse with the
same format (which rejects impossible dates), an all-digits status with a range check, and
a full-match on `[0-9]+ms`. Every pattern uses the ASCII digits only. Any conversion error is caught, so
`parse_line` returns `None` instead of raising. Stripping the query before constructing
`Request` implements the path rule. `read_requests` preserves laziness because it yields requests one at a
time. For `summarize`, `status // 100` groups statuses into classes, the
nearest-rank index `ceil(0.95n) - 1` matches the stated 1-based definition, sorting by
`(-ms, index)` gives slowest-first with earlier requests first on ties, and minimising
`(-count, minute)` picks the busiest minute with the earlier minute as the tie-break.
The empty case is returned before any division by zero can occur.

## Complexity

- Time: O(n log n) — one pass plus sorting durations and the slowest candidates; the
  minute counter keeps this from being worse.
- Space: O(n) — durations, slowest records and minute buckets all grow with the number
  of requests.

## Edge cases

- Lines with `\r\n` or trailing spaces: splitting on whitespace handles all of it.
- Extra or missing fields: rejected by the length check.
- Query strings with several parameters: everything after the first `?` is dropped.
- A negative or non-numeric duration: rejected by the full-match integer pattern.
- Status 100 and 599 are valid; 99, 600 and `+200` are not.
- Timestamps with a lower-case `t` or `z`, one-digit fields, an offset such as `+00:00`,
  fractional seconds or no `Z` at all are malformed.
- Numbers written with other Unicode digits, such as `٢٠٠`, are malformed.
- A single request: p95 is its own duration, and it is also the slowest and the busiest
  minute.
- No requests: all empty values specified by the task, with `None` for p95 and the
  busiest minute.

## Alternatives considered

- A general ISO-8601 parser: convenient, but it accepts formats beyond the specified one;
  parsing with the exact pattern is stricter.
- Sorting the whole request list to find the slowest paths: O(n log n) and works, but
  recording `(ms, index, path)` makes the intent and tie-break explicit.
- Building a list of minute counts and scanning for the maximum: correct, but taking the minimum
  by the composite key is shorter and equally clear.

## Language notes

### Python

`strptime` alone is too lenient for this spec: it matches literals case-insensitively,
accepts one-digit fields such as `2026-1-21`, and reads non-ASCII digits, as do `\d` and
`int`. That is why the shape is checked with explicit `[0-9]` patterns before parsing.

`parse_line` catches `ValueError` and `TypeError`, which covers `int`, `strptime` and
attribute errors on unexpected input. `math.ceil` on a float is fine for realistic request
counts; for very large counts, integer arithmetic `(95 * n + 99) // 100` avoids floating
point entirely. `strftime` on an aware UTC datetime keeps the required `Z`-less minute
format.

### Go

Go's counterpart of a generator is an iterator function, `iter.Seq[T]`: `ReadRequests`
returns a `func(yield func(Request) bool)` that ranges over the input lines and yields each
valid request. It must stop as soon as `yield` returns `false`, which is how a consumer's
`break` reaches the producer; ignoring it makes the range loop panic. Nothing runs until
someone ranges over the result, so it is as lazy as Python's `yield`. `strings.Lines`
gives the lines of a string with their `\n`, like iterating a file object, and
`slices.Values` turns a slice into a sequence. `iter.Pull` is the counterpart of `next()`,
used in the test to take one request and then count the rest.

`time.Parse` is stricter than `strptime` in some ways and looser in others. It matches
the literal `T` and `Z` case-sensitively, needs two-digit months and days for `01` and
`02`, and rejects `2026-02-29` as "day out of range". But it accepts a one-digit hour for
`15` and silently accepts fractional seconds after `05` even though the layout has none,
so the shape is still checked first with a `[0-9]` regular expression. `strconv.Atoi`
rejects non-ASCII digits but accepts a leading `+` or `-`, so the status and duration are
also checked against `^[0-9]+$`. The bare `Z` in the layout is a literal, not a zone
directive, and the parsed time is in UTC.

Python returns `None` for a malformed line; Go returns `(Request{}, false)`, the usual
"comma ok" shape for "nothing here" that is not an error. `Summary` uses zero values
where Python has `None`: with `Total == 0`, `P95MS` is `0` and `BusiestMinute` is empty,
which is unambiguous because both are only meaningful when there are requests. There
are no default arguments, so callers pass `slowest` explicitly. `slices.SortStableFunc`
keeps input order among equal durations without the index tie-breaker the Python solution
needs, and `(95*n + 99) / 100` is ⌈0.95 n⌉ in integer arithmetic.

### PHP

`Request` is a `final readonly class` with constructor promotion, PHP's closest thing to a frozen dataclass,
and its `ts` is a `DateTimeImmutable` in UTC. `parseLine` checks the timestamp's shape with `[0-9]`, since
`DateTimeImmutable::createFromFormat` is lenient: it rolls `2026-02-29` over to 1 March and accepts one-digit
fields. `checkdate` and the range checks reject impossible dates and times, and the `D` modifier stops `$`
from matching before a final newline. Numbers are read as numeric strings (`+$digits`), which gives a float
for a value too big for an int, so such a duration is malformed; Python's ints have no limit.

`readRequests` contains `yield`, so calling it returns a `Generator` without running any of its body, and
each `next()` runs only until the next valid line. `summarize` takes any `iterable` and loops over it once
with `foreach`, so a generator works. `usort` has been stable since PHP 8.0, so sorting by duration alone
keeps tied requests in input order, and no index is needed. The minute keys are strings that sort in time
order, so after `ksort`, `array_search` for the highest count finds the earliest minute. `round` rounds halves
away from zero, unlike Python, which only matters for a tie such as 1 error in 16 requests.

### TypeScript

`Request` is an interface with `readonly` fields, the closest match to a frozen dataclass; `readonly` is checked
by the compiler only, and a plain object literal satisfies it. It shadows the global `fetch` `Request` type inside
the module, which is harmless here. `new Date(timestamp)` is too lenient on its own: it rolls February 30 over into
March. So, after the `[0-9]` shape check, the timestamp must survive a round trip through `toISOString()`, which
also rejects hour 25 and minute 60. `toISOString().slice(0, 16)` then gives the minute key. `\d` in JavaScript is
ASCII-only, but `[0-9]` states the intent. `line.split(/\s+/)` with empty strings filtered out behaves like
Python's `split()`.

`readRequests` is a generator function (`function*`), so it is lazy and returns an iterator that is its own
iterable, like a Python generator; it takes any `Iterable<string>`, such as an array of lines or another
generator. `summarize` takes the `slowest` count as an options object, the usual stand-in for a keyword-only
argument. `Array.prototype.sort` is stable, so sorting by duration alone keeps ties in input order without the
index tiebreaker the Python version carries. `Number(x.toFixed(3))` rounds the error rate. Python's `None`
results are `null`.
