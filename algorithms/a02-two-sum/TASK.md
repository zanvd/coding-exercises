---
id: a02
title: Two sum
tier: 1
skills: [arrays, hash-map]
time: "O(n)"
space: "O(n)"
---

# A2 — Two sum

**Tier:** 1 — Warm-up
**Skills:** arrays, hash map
**Target:** O(n) time, O(n) space

## Task

Return the indices `(i, j)` with `i < j` of the two numbers that add up to `target`.
Exactly one valid pair exists, and you can't use the same element twice.

## Contract

| Language | File | Public API |
| --- | --- | --- |
| Python | `a02.py` | `two_sum(nums: list[int], target: int) -> tuple[int, int]` |
| Go | `a02.go` | `func TwoSum(nums []int, target int) (i, j int, err error)` |
| PHP | `A02.php` | `A02::twoSum(array $nums, int $target): array` |
| TypeScript | `a02.ts` | `twoSum(nums: number[], target: number): [number, number]` |

## Rules and edge cases

- The result is a pair of indices, not values, and always has `i < j`.
- Exactly one valid pair exists, so no tie-breaking rule is needed.
- The same element may not be used twice, even if `nums[i] * 2 == target`.
- There may be negative numbers, and the pair is not necessarily adjacent.
- A timed test uses 100,000 numbers and requires the call to finish in under 1 second. A
  nested-loop scan is too slow.

## Examples

| Input | Result |
| --- | --- |
| `nums=[2, 7, 11, 15], target=9` | `(0, 1)` |
| `nums=[3, 2, 4], target=6` | `(1, 2)` |
| `nums=[3, 3], target=6` | `(0, 1)` |
| `nums=[-1, -2, -3, -4, -5], target=-8` | `(2, 4)` |
| `nums=[0, 1, …, 99_999]` (100,000 numbers), `target=199_997` | `(99_998, 99_999)` |

The examples come from the course's assertion block and are illustrative, not the full
test set. The hidden suite in `suite/` checks more.

## Complexity

Target: `O(n)` time. Write one sentence explaining why your solution meets it.
