# A3 — Best time to buy

## Approach

Scan the prices once. Keep the cheapest price seen so far and the best profit seen so
far. At each day, the best trade that sells today buys at the running minimum, so update
the profit with `price - cheapest`.

## Why it is correct

For a fixed selling day `i`, the optimal buying day is the minimum price among indices
`< i`; any other buy price would give less profit. The scan evaluates that optimal sale
for every day, and the empty or non-increasing cases fall out naturally because the
profit starts at 0 and is only raised by positive differences.

## Complexity

- Time: O(n) — a single pass over the prices.
- Space: O(1) — only the running minimum and the best profit are stored.

## Alternatives considered

- Trying every buy/sell pair: O(n²) time, and it is not the requested one-pass solution.
- Computing suffix maxima and then scanning: correct and O(n), but it needs O(n) extra
  space for no benefit.

## Language notes

### Python

`float("inf")` is a convenient sentinel for the running minimum, but because the list is
non-empty only when a comparison matters, `min(prices)` semantics can also be expressed
with `math.inf`. The code below uses `math.inf` and keeps everything integer otherwise.

### Go

`math.MaxInt` is the sentinel for the running minimum; unlike Python's `math.inf` it is an
`int`, so everything stays integer. Looking at `price - cheapest` only in the `else`
branch also keeps the subtraction from ever touching the sentinel, which would be an
overflow risk with a fixed-width `int`. The builtin `max` (Go 1.21+) keeps the update to
one line. An empty or `nil` slice needs no special case: the loop simply doesn't run.

### PHP

`PHP_INT_MAX` is the sentinel for the running minimum, as `math.MaxInt` is in Go, so everything stays an `int`. PHP
turns an integer overflow into a `float` instead of wrapping, so the sentinel must never be used in arithmetic:
the subtraction `$price - $cheapest` happens only in the `elseif` branch, where `$cheapest` is already a real price. `max($prices)` and `min($prices)` throw a `ValueError` on an empty array, so the loop doesn't use them, and the
empty array needs no special case.

### TypeScript

`Infinity` is the sentinel for the running minimum, so the first price always replaces it and an empty array
returns `0` without a special case. Avoid `Math.min(...prices)` and `Math.max(...prices)` on large inputs: spreading
a million elements into the arguments overflows the call stack. JavaScript numbers are doubles, so the integer
prices are exact up to `Number.MAX_SAFE_INTEGER` (about 9e15), far beyond what the tests use.
