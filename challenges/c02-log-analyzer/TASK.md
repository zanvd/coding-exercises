---
id: c02
title: Log analyzer
skills: [parsing, dates, lazy-iteration, records, percentiles]
est_time: "2-3 h"
---

# C2 — Log analyzer

**Skills:** parsing, dates, lazy iteration, records, percentiles
**Est. time:** 2–3 h

## Task

Build a module to parse and summarize HTTP access logs. Each log line looks like
`2026-10-21T14:03:07Z GET /api/users 200 120ms`: a UTC timestamp, method, path, status
code and duration.

## Contract

| Language | File | Public API |
| --- | --- | --- |
| Python | `c02.py` | `Request`, `parse_line(line: str) -> Request \| None`, `read_requests(lines: Iterable[str]) -> Iterator[Request]`, `summarize(requests: Iterable[Request], *, slowest: int = 3) -> dict` |
| Go | `c02.go` | `Request`, `Summary`, `MinuteCount`, `ParseLine(line string) (Request, bool)`, `ReadRequests(lines iter.Seq[string]) iter.Seq[Request]`, `Summarize(requests iter.Seq[Request], slowest int) Summary` |
| PHP | `C02.php` | `Request` (readonly: `DateTimeImmutable $ts`, `string $method`, `string $path`, `int $status`, `int $ms`), `C02::parseLine(string $line): ?Request`, `C02::readRequests(iterable $lines): Generator`, `C02::summarize(iterable $requests, int $slowest = 3): array` |
| TypeScript | `c02.ts` | `Request`, `parseLine(line: string): Request \| null`, `readRequests(lines: Iterable<string>): Generator<Request>`, `summarize(requests: Iterable<Request>, { slowest = 3 } = {}): Summary` |

Rules and examples use the Python names; the Contract table gives each language's own.
`None` stands for the language's null (Go returns `false` or zero values instead).

- Go: `Request`, `Summary` and `MinuteCount` are structs defined in the stub. `Summarize`
  has no default for `slowest`, and with no requests it returns zero values where Python
  has `None`.
- PHP: `summarize` returns an array with the keys listed in rule 4; `busiest_minute` is a
  two-element array `[minute, count]`. A duration too large for a PHP int makes the line
  malformed.
- TypeScript: `Summary` has `total`, `byStatusClass`, `errorRate`, `p95Ms`, `slowest` and
  `busiestMinute: [string, number] | null`.

`Request` is an immutable record with exactly these fields, in this order (Python shown):

```python
@dataclass(frozen=True)
class Request:
    ts: datetime      # timezone-aware UTC
    method: str
    path: str
    status: int
    ms: int
```

## Rules and edge cases

1. `parse_line(line)` returns a `Request`, or `None` for any malformed line, and never
   raises or throws. Malformed means any of:
   - the wrong number of fields
   - an unknown method (allowed: GET, POST, PUT, PATCH, DELETE)
   - a timestamp that isn't exactly `YYYY-MM-DDTHH:MM:SSZ` (two-digit fields, an upper-case
     `T` and `Z`, no offset or fractional seconds) or that names an impossible date or time
   - a status that isn't a whole number from 100 to 599
   - a duration that isn't a non-negative integer followed by `ms`

   All numbers are written with the ASCII digits `0`–`9`; other Unicode digits make the
   line malformed.
2. `parse_line` drops query strings from the path, so `/api/users?id=7` becomes
   `/api/users`.
3. `read_requests(lines)` is lazy (a generator, or the language's equivalent). It takes
   any iterable of lines and yields `Request`s one at a time, skipping bad lines, so it can
   stream a multi-GB file. It accepts lines that keep their `\n`, as a file's lines do.
4. `summarize(requests, *, slowest=3)` accepts any iterable, including one that can
   only be iterated once, and returns a record with:
   - `total`: the number of requests
   - `by_status_class`: e.g. `{"2xx": 6, "5xx": 2}`, listing only the classes present
   - `error_rate`: the share of 5xx responses, rounded to 3 places (ties aren't tested,
     since languages round them differently)
   - `p95_ms`, by the nearest-rank method: sort durations ascending and take the value at
     position ⌈0.95 × n⌉, counting from 1
   - `slowest`: the paths of the N slowest requests; on a tie, the earlier request comes
     first
   - `busiest_minute`: a `("YYYY-MM-DDTHH:MM", count)` pair; on a tie, the earlier minute
5. With no requests: `total` is 0, `by_status_class` is `{}`, `error_rate` is 0.0,
   `slowest` is `[]`, and both `p95_ms` and `busiest_minute` are `None`.
6. The summary must handle a single pass over the input: `summarize` may be given a
   lazy sequence that can only be consumed once.

## Examples

```text
2026-10-21T14:03:07Z GET /api/users 200 120ms
2026-10-21T14:03:15Z POST /api/orders 201 340ms
2026-10-21T14:03:59Z GET /api/users?id=7 404 15ms
this line is garbage
2026-10-21T14:04:02Z GET /health 200 2ms
2026-10-21T14:04:30Z DELETE /api/orders/9 500 910ms
2026-10-21T14:04:31Z GET /api/users 200 95ms
2026-10-21T14:04:45Z PATCH /api/users/7 200 340ms
2026-10-21T14:05:00Z FETCH /api/users 200 10ms
2026-10-21T14:05:01Z GET /api/report 503 1200ms
2026-10-21T14:05:09Z GET /api/users 200 abcms

2026-10-21T14:05:30Z GET /api/users 200 80ms
```

| Check | Result |
| --- | --- |
| valid lines in total | `9` |
| `by_status_class` | `{"2xx": 6, "4xx": 1, "5xx": 2}` |
| `error_rate` | `0.222` |
| `p95_ms` | `1200` |
| `slowest` (N=3) | `["/api/report", "/api/orders/9", "/api/orders"]` |
| `busiest_minute` | `("2026-10-21T14:04", 4)` |

`parse_line("2026-10-21T14:05:09Z GET /api/users 200 abcms")` is `None`; the `FETCH`
method and status `999` are also rejected.

The examples come from the course's test block and are illustrative, not the full test
set. The hidden suite in `suite/` checks more.

## Stretch goals

These have no tests.

- Add a CLI with `--since` / `--until` filters that reads plain or `.gz` files.
- Print a per-endpoint table of p50, p95 and p99 latency.
- Draw a text histogram of latencies in log-scale buckets.
