---
id: a04
title: First occurrence
tier: 1
skills: [searching, binary-search]
time: "O(log n)"
space: "O(1)"
---

# A4 — First occurrence

**Tier:** 1 — Warm-up
**Skills:** searching, binary search
**Target:** O(log n) time, O(1) space

## Task

`nums` is an array sorted ascending that may contain duplicates. Return the index of the *first*
`target`, or -1 if it is absent.

## Contract

| Language | File | Public API |
| --- | --- | --- |
| Python | `a04.py` | `first_occurrence(nums: list[int], target: int) -> int` |
| Go | `a04.go` | `func FirstOccurrence(nums []int, target int) int` |
| PHP | `A04.php` | `A04::firstOccurrence(array $nums, int $target): int` |
| TypeScript | `a04.ts` | `firstOccurrence(nums: number[], target: number): number` |

## Rules and edge cases

- Return the index of the first copy, not any copy.
- Return `-1` when the target is absent, including when the list is empty.
- Do **not** use a library search (a built-in binary search, or an `index` / `indexOf` /
  `array_search`-style lookup) or a linear scan. Hand-roll the binary search; the exercise
  exists to practise it.
- A timed test searches a 2,000,000-element array 1,000 times and requires the whole loop
  to finish in under 1 second, so each search must be O(log n).
- The input must not be modified.

## Examples

| Input | Result |
| --- | --- |
| `nums=[1, 2, 2, 2, 3], target=2` | `1` |
| `nums=[1, 2, 3], target=4` | `-1` |
| `nums=[], target=1` | `-1` |
| `nums=[5, 5, 5], target=5` | `0` |
| `nums=[1, 3, 5, 7], target=0` | `-1` |

The examples come from the course's assertion block and are illustrative, not the full
test set. The hidden suite in `suite/` checks more.

## Complexity

Target: `O(log n)` time per search, `O(1)` space. Write one sentence explaining why your
solution meets it.
