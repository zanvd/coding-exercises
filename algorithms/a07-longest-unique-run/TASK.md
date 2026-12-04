---
id: a07
title: Longest unique run
tier: 2
skills: [strings, sliding-window]
time: "O(n)"
space: "O(min(n, alphabet))"
---

# A7 — Longest unique run

**Tier:** 2 — Intermediate
**Skills:** strings, sliding window
**Target:** O(n) time, O(min(n, alphabet)) space

## Task

Return the length of the longest substring of `s` with no repeated characters.

## Contract

| Language | File | Public API |
| --- | --- | --- |
| Python | `a07.py` | `longest_unique_substring(s: str) -> int` |
| Go | `a07.go` | `func LongestUniqueSubstring(s string) int` |
| PHP | `A07.php` | `A07::longestUniqueSubstring(string $s): int` |
| TypeScript | `a07.ts` | `longestUniqueSubstring(s: string): number` |

## Rules and edge cases

- A substring is contiguous; subsequences do not count.
- The empty string returns `0`.
- A string with one repeated character returns `1`.
- When a repeat appears, the window's left edge moves forward but never backwards. This
  matters for inputs such as `"abba"`, where the earlier `"a"` is now behind the window.
- A timed test uses a 40,000-character string and requires the call to finish in under
  1 second.

## Examples

| Input | Result |
| --- | --- |
| `"abcabcbb"` | `3` |
| `"bbbbb"` | `1` |
| `"pwwkew"` | `3` |
| `""` | `0` |
| `"abba"` | `2` |
| `"dvdf"` | `3` |

The examples come from the course's assertion block and are illustrative, not the full
test set. The hidden suite in `suite/` checks more.

## Complexity

Target: `O(n)` time. Write one sentence explaining why your solution meets it.
