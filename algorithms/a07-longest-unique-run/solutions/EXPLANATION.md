# A7 — Longest unique run

## Approach

Use a sliding window `[left, right]` that always contains no repeated characters, plus a
hash map of each character's last position. Extend `right` one character at a time; if
that character was seen at or after `left`, move `left` to one past its previous
position. Track the largest window length.

## Why it is correct

The window invariant is that all characters between `left` and `right` are distinct. On a
repeat, any valid window ending at `right` must start after the previous occurrence, so
moving `left` to `last[ch] + 1` discards exactly the windows that would contain the
duplicate, and `max(left, …)` prevents the left edge from moving backwards when the
previous occurrence lies outside the window (the `"abba"` case). Every maximal unique
window is examined as its right edge advances, so the recorded maximum is the answer.

## Complexity

- Time: O(n) — `right` visits each character once and `left` only moves forward.
- Space: O(min(n, alphabet)) — one last-seen entry per distinct character in the input.

## Alternatives considered

- The naive check of every substring: O(n³), or O(n²) with a set per start; correct but
  far too slow for the timed test.
- Re-scanning the window from `left` on every repeat: still O(n²) in the worst case and
  loses the benefit of remembering last positions.

## Language notes

### Python

`dict.get(ch, -1)` avoids a separate membership test. Because the window is contiguous
and the map only needs the latest index, no separate `set` of window characters is
required.

### Go

`for i, r := range s` decodes UTF-8 and yields runes, which is what "character" means in
this task, so `"😀😀a😀"` is checked as four characters and not as their 13 bytes. The
loop index `i` is a byte offset, not a character position, so the window is measured with
a separate counter of runes seen. A `map[rune]int` is the idiomatic last-seen table; the
`ok` from the lookup replaces Python's `dict.get(ch, -1)`, and the `prev >= left` check is
what keeps the left edge from moving backwards.

### PHP

A PHP string is bytes, so `strlen($s)` and `$s[$i]` would count and split `😀` into four
pieces. `mb_str_split($s)` gives one element per character, and its index is the character
position the window needs. The copy it builds is fine here, since the target allows O(n)
space.

`isset($lastSeen[$char])` is the membership test; `$lastSeen[$char] ?? -1` works too. A
string key that looks like a decimal integer, such as `'7'`, is stored as the int `7`. Every
character is one character long, so no two different characters end up on the same key.

### TypeScript

A string is a sequence of UTF-16 code units, so `s[i]` and `s.length` see half of a character
outside the Basic Multilingual Plane, such as `😀`. Indexing the string would count it as two
characters, which both inflates the length and makes the two halves of a repeated emoji look
different from the whole. `for (const char of s)` iterates by whole characters (code points), so
the loop keeps its own counter for the index. A `Map<string, number>` keyed by the character
stores the last position, and `Map.get` returns `undefined` for a character not seen yet, which
is why the check is `previous !== undefined` rather than a truthiness test (index `0` is falsy).
