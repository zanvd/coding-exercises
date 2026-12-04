# A4 — First occurrence

## Approach

Run a lower-bound binary search over the half-open range `[lo, hi)`. If the middle value
is smaller than the target, discard it and everything to its left; otherwise keep the
midpoint as a candidate and search the left half. When the range collapses, `lo` is the
first position whose value is at least `target`, so one final equality check decides
between the index and `-1`.

## Why it is correct

The invariant is that every index before `lo` holds a value strictly smaller than the
target and every index from `hi` onward holds a value greater than or equal to it. When
`nums[mid] < target`, all indices up to and including `mid` are too small, so moving
`lo` to `mid + 1` preserves the invariant; otherwise `mid` is a valid candidate, so
moving `hi` to `mid` is safe. At termination `lo == hi` is exactly the first occurrence
if the target exists.

## Complexity

- Time: O(log n) — the search range halves on every iteration.
- Space: O(1) — only two indices are stored, and the list is read-only.

## Alternatives considered

- A library lower-bound or binary-search routine: correct and O(log n), but the task forbids it so
  that the search is written by hand.
- A linear scan: O(n); correct, but fails the timed test and misses the point of the
  exercise.

## Language notes

### Python

`(lo + hi) // 2` is safe in Python because integers do not overflow; in languages with
fixed-width integers the `lo + (hi - lo) // 2` form avoids overflow. Using a half-open
range removes the off-by-one cases that plague closed-interval binary searches.

### Go

Go's `int` is fixed-width, so the midpoint is written `lo + (hi-lo)/2`, which cannot
overflow, rather than `(lo + hi) / 2`. The standard library has `sort.SearchInts` and
`slices.BinarySearch`, but they are what the exercise asks you to write by hand; the
suite checks that the file doesn't import `sort` or `slices`. A `nil` slice has length 0,
so the empty case needs no check.

### PHP

`/` always gives a `float` when the division is inexact, so the midpoint is `intdiv($lo + $hi, 2)`, or
`($lo + $hi) >> 1`. Integers are 64-bit, so the sum can't overflow for any array that fits in memory. PHP has no
binary search in its standard library; `array_search`, `in_array` and `array_keys` are all linear scans, and the
suite scans the file's tokens for them. `count($nums)` is O(1), and arrays are passed by value with copy-on-write, so
passing a two-million-element array doesn't copy it. Compare the final element with `===` so that a type mismatch
can't count as a match.

### TypeScript

Array indices stay far below 2^53, so `(lo + hi) / 2` can't overflow, but it can be fractional: use
`Math.floor((lo + hi) / 2)` or `(lo + hi) >>> 1`, which is exact for indices below 2^32. `indexOf`, `findIndex` and `includes`
are linear scans, which is why the task rules them out, and the standard library has no binary search to reach
for instead, so the loop is written by hand.
