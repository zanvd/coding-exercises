---
id: a01
title: Clean palindrome
tier: 1
skills: [strings, two-pointers]
time: "O(n)"
space: "O(1) extra"
---

# A1 — Clean palindrome

**Tier:** 1 — Warm-up
**Skills:** strings, two pointers
**Target:** O(n) time, O(1) extra space

## Task

Return true if `s` reads the same forwards and backwards, ignoring case and any
non-alphanumeric characters. Don't build a cleaned copy of the string.

## Contract

| Language | File | Public API |
| --- | --- | --- |
| Python | `a01.py` | `is_palindrome(s: str) -> bool` |
| Go | `a01.go` | `func IsPalindrome(s string) bool` |
| PHP | `A01.php` | `A01::isPalindrome(string $s): bool` |
| TypeScript | `a01.ts` | `isPalindrome(s: string): boolean` |

## Rules and edge cases

- Case is ignored (`"A"` matches `"a"`).
- Any character that is not alphanumeric is ignored, including spaces and punctuation.
- The empty string and strings with no alphanumeric characters are palindromes.
- Characters are Unicode characters, not bytes: a character such as `é` or `日` counts as
  one character, wherever it is in the string.
- The function returns a boolean. A truthy or falsy value of another type fails.
- Two characters are compared only after both sides skip their non-alphanumeric
  characters, so `"0P"` compares `"0"` with `"p"` and returns false.
- "Don't build a cleaned copy" is a hard requirement; the hidden suite checks how much
  memory the function allocates on a large input.

## Examples

| Input | Result |
| --- | --- |
| `"A man, a plan, a canal: Panama"` | true |
| `"race a car"` | false |
| `""` | true |
| `".,!"` | true |
| `"No 'x' in Nixon"` | true |
| `"0P"` | false |

The examples come from the course's assertion block and are illustrative, not the full
test set. The hidden suite in `suite/` checks more.

## Complexity

Target: `O(n)` time, `O(1)` extra space. Write one sentence explaining why your solution
meets it.
