---
id: a06
title: Merge intervals
tier: 2
skills: [sorting, intervals]
time: "O(n log n)"
space: "O(n)"
---

# A6 — Merge intervals

**Tier:** 2 — Intermediate
**Skills:** sorting, intervals
**Target:** O(n log n) time, O(n) space

## Task

Merge every overlapping or touching interval and return the result sorted by start. The
input may be unsorted. Don't mutate it.

## Contract

| Language | File | Public API |
| --- | --- | --- |
| Python | `a06.py` | `merge_intervals(intervals: list[list[int]]) -> list[list[int]]` |
| Go | `a06.go` | `func MergeIntervals(intervals [][]int) [][]int` |
| PHP | `A06.php` | `A06::mergeIntervals(array $intervals): array` |
| TypeScript | `a06.ts` | `mergeIntervals(intervals: number[][]): number[][]` |

## Rules and edge cases

- Intervals are `[start, end]` with `start <= end`.
- Touching intervals merge: `[[1, 4], [4, 5]]` becomes `[[1, 5]]`.
- The input may be unsorted. The output is always sorted by start.
- An interval fully inside a later-starting interval is absorbed:
  `[[1, 10], [2, 3], [4, 5]]` becomes `[[1, 10]]`.
- The input list and its inner lists must not be modified. The returned list must contain
  new inner lists, not aliases into the input.
- An empty input returns an empty list.

## Examples

| Input | Result |
| --- | --- |
| `[[1, 3], [2, 6], [8, 10], [15, 18]]` | `[[1, 6], [8, 10], [15, 18]]` |
| `[[1, 4], [4, 5]]` | `[[1, 5]]` |
| `[[5, 6], [1, 2]]` | `[[1, 2], [5, 6]]` |
| `[]` | `[]` |
| `[[1, 10], [2, 3], [4, 5]]` | `[[1, 10]]` |

The examples come from the course's assertion block and are illustrative, not the full
test set. The hidden suite in `suite/` checks more.

## Complexity

Target: `O(n log n)` time. Write one sentence explaining why your solution meets it.
