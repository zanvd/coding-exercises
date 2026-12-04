# A8 — Top-k frequent

## Approach

Count occurrences in a hash map, then select the `k` best distinct values with a
bounded heap (or a partial sort) using the composite key `(-count, value)`. Taking the smallest composite
keys first yields decreasing counts and, within equal counts, increasing values.

## Why it is correct

The composite key encodes the required total order exactly: smaller keys mean higher
frequency, and equal frequencies are broken by the smaller value. Selecting the
k smallest keys yields, which is precisely the first k elements of the sorted distinct values.
Because each distinct value appears once as a hash-map key, the result has no
duplicates.

## Complexity

- Time: O(n log k) — counting is O(n); selecting k items from d distinct values with a
  bounded heap is O(d log k).
- Space: O(n) — the counter and the result.

## Alternatives considered

- A counter's built-in most-common helper alone: orders by count but gives no guarantee
  about tie order, and certainly not by smaller value, so it fails the tie-breaking rule.
- Sorting all distinct values by the composite key: O(d log d), correct but not the
  requested O(n log k) shape.

## Language notes

### Python

`heapq.nsmallest` accepts a `key`, which keeps the comparison logic in one lambda.
Using the negated count avoids needing a reversed heap or a custom wrapper class.

### Go

Go has no ready-made bounded selection, so `container/heap` needs a small type with
`Len`, `Less`, `Swap`, `Push` and `Pop`. The heap holds the k best entries with the worst
at the root, so the entry to evict is always the one at the top. `Less` defines "worse",
and `cmp.Or(cmp.Compare(...), cmp.Compare(...))` chains the two-part key without a
hand-written if-ladder. Popping then returns the entries worst first, so the result is
filled from the back instead of reversed afterwards. Sorting the distinct values with
`slices.SortFunc` and slicing the first k is shorter and also correct, at O(d log d) for d
distinct values. Map iteration order is random, which is harmless here because the
ordering is a total order on the entries.

### PHP

`array_count_values($nums)` is the counting pass. It returns `value => count`, and the
values come back as int keys.

`SplPriorityQueue` pops the highest priority first, and the priority can be an array,
which PHP compares element by element. `[-$count, $value]` therefore puts the worst
candidate on top: the lowest count, then the largest value. After each insert, `extract()`
drops that top whenever the heap holds more than `$k`, and the rest come out worst first,
so the result is filled from the back. Distinct values never produce equal priorities,
which matters because `SplPriorityQueue` doesn't order equal ones reliably.

`SplMinHeap` and `SplMaxHeap` hold one value per entry, so they need a `compare()` override
or a subclass for a two-part key. Sorting the distinct values with `usort` and
`[$counts[$b], $a] <=> [$counts[$a], $b]` and taking `array_slice` is the shorter solution
and works too.

### TypeScript

The standard library has no heap, so the solution carries a small array-based one. The heap
is bounded to `k` entries: the root is the worst of the `k` entries kept, and a new entry replaces it only
if it ranks earlier. `Array.prototype.sort` is stable and takes a comparator, which makes
`[...counts].sort(...).slice(0, k)` a shorter alternative, but it costs O(d log d) over the `d`
distinct values rather than O(d log k). Comparators must return a number, so subtract
(`b - a`) instead of returning a boolean, and never call `sort()` on numbers without one: the
default order compares them as strings, so `10` sorts before `9`. A `Map` iterates in insertion
order, which doesn't matter here because the ranking rule is a total order.
