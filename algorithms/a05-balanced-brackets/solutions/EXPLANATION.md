# A5 — Balanced brackets

## Approach

Scan the string once with a stack. Push every opening bracket; for every closing bracket,
check that the stack is non-empty and that its top is the matching opener, then pop.
Ignore all other characters. The string is balanced only if the scan finishes without a
mismatch and the stack is empty.

## Why it is correct

Bracket nesting is a last-opened-first-closed property, which is exactly what a stack
models. A closing bracket can only be valid against the most recent unmatched opener; if
that opener is missing or of a different type, no rearrangement of the remaining
characters can fix the string. Conversely, if every closing bracket matches the top and
the stack empties at the end, the brackets form a well-nested sequence.

## Complexity

- Time: O(n) — every character is inspected once and each bracket is pushed/popped once.
- Space: O(n) — the stack can hold every opening bracket in the worst case.

## Alternatives considered

- Repeatedly deleting adjacent matching pairs: correct but O(n²) in the worst case and
  unnecessarily complex.
- Counting brackets of each type: detects unmatched counts but not wrong nesting
  (`"([)]"`), so it is not sufficient.

## Language notes

### Python

A `list` used with `append` and `pop` is the idiomatic stack. A dictionary literal maps
each closing bracket to its opener and keeps the matching check to one expression.

### Go

A `[]byte` with `append` and re-slicing (`stack[:len(stack)-1]`) is the idiomatic stack,
and the zero value `nil` is a usable empty stack. Indexing the string by byte is safe here
even for non-ASCII input: every byte of a multi-byte UTF-8 character is `0x80` or above,
so none of them can equal an ASCII bracket, and such characters are ignored like any
other. Ranging over the string instead would decode runes for no benefit. The map from
closer to opener is only read in the closing branch, after the `switch` has already
established that the byte is a closer.

### PHP

A plain array with `$stack[] = ...` and `array_pop` is the stack. `array_pop` on an empty array returns `null`, which
never equals a bracket character, so the empty-stack case is covered by the same comparison as a mismatch. The stack
holds the closer each opener expects, so the check is `array_pop($expected) !== $char` with no lookup table. A PHP
string is bytes, and `$s[$i]` is one byte. Indexing it is safe even for non-ASCII input: every byte of a multi-byte
UTF-8 character is `0x80` or above, so none can equal an ASCII bracket, and such characters are ignored like any
other. `switch` compares loosely, which would be a trap for numeric strings, but the case labels here are all
non-numeric brackets.

### TypeScript

An array with `push` and `pop` is the idiomatic stack, and `pop()` on an empty one returns `undefined`, which never
equals an opener, so the empty-stack case is covered by the same comparison as a mismatch. `for (const char of s)`
iterates by code point, which is fine here because every bracket is a single code unit and any surrogate pair is
simply ignored. A `Map` from closer to opener, plus a `Set` of the openers, keeps each check to one lookup. Avoid
recursion for the nesting: the stack here is a heap array, so depth is limited by memory, not by the call stack.
