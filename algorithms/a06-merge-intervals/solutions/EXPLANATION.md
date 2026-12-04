# A6 — Merge intervals

## Approach

Sort a copy of the intervals by start. Sweep them in order, keeping a result list. Each
interval either starts at or before the end of the last merged interval — in which case
the last interval's end is extended if necessary — or it starts a new merged interval.
Fresh interval pairs are created for the output so the input is never touched.

## Why it is correct

After sorting, any interval that overlaps or touches the current merged interval must
come next: its start is no earlier than the current start, and no later interval can
overlap the current one without this one also doing so. Extending to the maximum end
therefore keeps the merged interval maximal. When an interval starts after the current
end, no earlier interval can reach it, so it correctly opens a new merged interval.

## Complexity

- Time: O(n log n) — dominated by sorting; the sweep is O(n).
- Space: O(n) — the sorted copy and the result each hold at most n intervals.

## Alternatives considered

- Inserting intervals one by one while keeping the list sorted: O(n²) in the worst case.
- Merging in place by mutating the input's inner lists: avoids nothing asymptotically and
  violates the "don't mutate" requirement.

## Language notes

### Python

`sorted(intervals)` sorts lexicographically, which is enough because the first element of
each interval is the start. `result[-1][1] = max(...)` mutates an output list, not an
input list, because output entries are constructed with `[start, end]`.

### Go

`slices.SortFunc` sorts in place, so the solution sorts `slices.Clone(intervals)`, a copy
of the outer slice. That is enough to leave the caller's slice in order, because
`[]int` values are slice headers and cloning copies the headers, not the elements. The
inner slices are therefore shared with the input, and the sweep must never write to them:
each merged interval is built with a fresh `[]int{start, end}` and only that one is
extended. `cmp.Compare` gives the three-way result the comparison function needs, and
ordering by start alone is enough since the sweep takes the larger end. The result is
`make([][]int, 0, len(sorted))`, an empty non-nil slice for empty input.

### PHP

`usort` sorts in place, but an array parameter is a copy (copy-on-write), so sorting `$intervals` inside the function
leaves the caller's array in its original order. Inner arrays are values as well, so unlike in Python, Go or
TypeScript the result can't alias the input, and extending `$merged[$last][1]` can't reach back into it. The comparator
is `$a[0] <=> $b[0]`: it must return an `int`, and the spaceship operator does that without the overflow risk of
`$a[0] - $b[0]`. Ordering by start alone is enough, since the sweep takes the larger end, and `usort` has been stable
since PHP 8.0. `foreach ($intervals as [$start, $end])` unpacks each pair.

### TypeScript

`sort()` without a comparator orders elements by their string form, so `[10, ...]` would sort before `[9, ...]`
and arrays aren't compared element by element as in Python. Pass `(a, b) => a[0] - b[0]`. `Array.prototype.sort`
also sorts in place, which would mutate the input, so sort a copy: `toSorted` returns one, and `[...intervals].sort`
does the same. The copy is shallow, so the inner arrays are still the input's. The merge never writes to them:
`merged.push([start, end])` builds a new array, and only those new arrays are extended with `last[1] = ...`. Pushing
the input's inner array itself would let a later merge change the input.
