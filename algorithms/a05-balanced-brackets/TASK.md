---
id: a05
title: Balanced brackets
tier: 1
skills: [strings, stack]
time: "O(n)"
space: "O(n)"
---

# A5 — Balanced brackets

**Tier:** 1 — Warm-up
**Skills:** strings, stack
**Target:** O(n) time, O(n) space

## Task

Return `True` if every `()`, `[]` and `{}` in `s` is properly opened, closed and nested.
Ignore every other character.

## Contract

| Language | File | Public API |
| --- | --- | --- |
| Python | `a05.py` | `is_balanced(s: str) -> bool` |
| Go | `a05.go` | `func IsBalanced(s string) bool` |
| PHP | `A05.php` | `A05::isBalanced(string $s): bool` |
| TypeScript | `a05.ts` | `isBalanced(s: string): boolean` |

## Rules and edge cases

- The three bracket types must match each other: `"([)]"` is not balanced even though
  every opening bracket has some closing bracket.
- A closing bracket with no matching opening bracket is unbalanced, e.g. `"}"`.
- An opening bracket left unclosed is unbalanced, e.g. `"(("`.
- An empty string is balanced, and so is a string with no brackets at all.
- Every non-bracket character is ignored, including letters, spaces and punctuation.
- The function returns a real `bool`; the tests check identity (`is True` / `is False`).

## Examples

| Input | Result |
| --- | --- |
| `"([]{})"` | `True` |
| `"([)]"` | `False` |
| `"(("` | `False` |
| `""` | `True` |
| `"}"` | `False` |
| `"print(x[0] + {'a': 1}['a'])"` | `True` |

The examples come from the course's assertion block and are illustrative, not the full
test set. The hidden suite in `suite/` checks more.

## Complexity

Target: `O(n)` time. Write one sentence explaining why your solution meets it.
