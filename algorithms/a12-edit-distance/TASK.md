---
id: a12
title: Edit distance
tier: 3
skills: [dynamic-programming, strings]
time: "O(n × m)"
space: "O(min(n, m))"
---

# A12 — Edit distance

**Tier:** 3 — Advanced
**Skills:** dynamic programming, strings
**Target:** O(n × m) time, O(min(n, m)) space

## Task

Return the minimum number of single-character inserts, deletes or substitutions that turn
`a` into `b`. Bonus (not tested): also return the list of edits.

## Contract

| Language | File | Public API |
| --- | --- | --- |
| Python | `a12.py` | `edit_distance(a: str, b: str) -> int` |
| Go | `a12.go` | `func EditDistance(a, b string) int` (counts runes, not bytes) |
| PHP | `A12.php` | `A12::editDistance(string $a, string $b): int` |
| TypeScript | `a12.ts` | `editDistance(a: string, b: string): number` |

## Rules and edge cases

- Each insert, delete or substitute costs 1.
- Empty strings are valid: turning `""` into `"abc"` costs 3.
- Identical strings cost 0.
- The answer is the edit distance, not the edit script. Do not return a list from
  `edit_distance`; the bonus edit list is a stretch goal and has no tests.
- The implementation must use `O(min(n, m))` extra space, not a full `n × m` table.
- A timed test uses two 500-character strings and requires the call to finish in under
  2 seconds.

## Examples

| Input | Result |
| --- | --- |
| `"horse"`, `"ros"` | `3` |
| `"intention"`, `"execution"` | `5` |
| `""`, `"abc"` | `3` |
| `"same"`, `"same"` | `0` |
| `"kitten"`, `"sitting"` | `3` |

The examples come from the course's assertion block and are illustrative, not the full
test set. The hidden suite in `suite/` checks more.

## Complexity

Target: `O(n × m)` time, `O(min(n, m))` space. Write one sentence explaining why your
solution meets it.
