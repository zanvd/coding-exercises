---
id: a09
title: Count islands
tier: 2
skills: [grids, flood-fill, stacks]
time: "O(rows × cols)"
space: "O(rows × cols)"
---

# A9 — Count islands

**Tier:** 2 — Intermediate
**Skills:** grids, flood fill, stacks
**Target:** O(rows × cols) time, O(rows × cols) space

## Task

`grid` is a list of equal-length strings of `"1"` (land) and `"0"` (water). Count the
islands, where land connects up, down, left and right but not diagonally. The last test
is large enough to break a naive approach.

## Contract

| Language | File | Public API |
| --- | --- | --- |
| Python | `a09.py` | `num_islands(grid: list[str]) -> int` |
| Go | `a09.go` | `func NumIslands(grid []string) int` |
| PHP | `A09.php` | `A09::numIslands(array $grid): int` |
| TypeScript | `a09.ts` | `numIslands(grid: string[]): number` |

## Rules and edge cases

- Connectivity is four-directional only; diagonally touching land counts as separate
  islands.
- An empty grid has no islands.
- A single `"1"` is one island; a single `"0"` is none.
- Rows are equal length non-empty strings when the grid is non-empty.
- The grid can be up to 300 × 300, holding 90,000 land cells. Call stacks are shallow (Python
  allows about 1,000 nested calls), so a recursive flood fill that follows a long snake of
  land can overflow the stack; use an explicit stack or queue.
- Water cells do not connect islands across them.

## Examples

| Input | Result |
| --- | --- |
| `["11000", "11000", "00100", "00011"]` | `3` |
| `["11110", "11010", "11000", "00000"]` | `1` |
| `[]` | `0` |
| `["1"]` | `1` |
| `["101", "010", "101"]` | `5` |
| 300 rows of 300 `"1"`s | `1` |

The examples come from the course's assertion block and are illustrative, not the full
test set. The hidden suite in `suite/` checks more.

## Complexity

Target: `O(rows × cols)` time. Write one sentence explaining why your solution meets it.
