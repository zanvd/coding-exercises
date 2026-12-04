---
id: a08
title: Top-k frequent
tier: 2
skills: [counting, heap, sorting]
time: "O(n log k)"
space: "O(n)"
---

# A8 — Top-k frequent

**Tier:** 2 — Intermediate
**Skills:** counting, heap, sorting
**Target:** O(n log k) time, O(n) space

## Task

Return the `k` most frequent values, most frequent first. Break ties by putting the
smaller value first.

## Contract

| Language | File | Public API |
| --- | --- | --- |
| Python | `a08.py` | `top_k_frequent(nums: list[int], k: int) -> list[int]` |
| Go | `a08.go` | `func TopKFrequent(nums []int, k int) []int` |
| PHP | `A08.php` | `A08::topKFrequent(array $nums, int $k): array` |
| TypeScript | `a08.ts` | `topKFrequent(nums: number[], k: number): number[]` |

## Rules and edge cases

- The result contains `k` distinct values; `k` is at least 1 and at most the number of
  distinct values in `nums`.
- Ordering is by decreasing count, then by increasing value.
- Values may repeat; duplicates do not appear twice in the result.
- `k` equal to the number of distinct values returns all of them in the same order.
- A single-element input returns that element when `k` is 1.

## Examples

| Input | Result |
| --- | --- |
| `nums=[1, 1, 1, 2, 2, 3], k=2` | `[1, 2]` |
| `nums=[4, 4, 5, 5, 6], k=2` | `[4, 5]` |
| `nums=[7], k=1` | `[7]` |
| `nums=[3, 1, 2, 2, 3, 1], k=3` | `[1, 2, 3]` |
| `nums=[5, 5, 4, 4, 4, 6], k=1` | `[4]` |

The examples come from the course's assertion block and are illustrative, not the full
test set. The hidden suite in `suite/` checks more.

## Complexity

Target: `O(n log k)` time. Write one sentence explaining why your solution meets it.
