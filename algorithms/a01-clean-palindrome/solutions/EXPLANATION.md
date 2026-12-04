# A1 — Clean palindrome

## Approach

Walk two indices inward from both ends. Before each comparison, skip characters that are
not alphanumeric; compare the remaining characters case-folded. The comparison stops when
the indices meet or cross.

## Why it is correct

Every iteration compares the next unconsumed alphanumeric characters from the left and
from the right. If they differ, the cleaned string cannot be symmetric. If the indices
meet or cross, every mirrored pair matched, which is exactly the definition of a
palindrome under "ignore case and non-alphanumeric characters".

## Complexity

- Time: O(n) — each index moves only inward, so every character is visited at most once.
- Space: O(1) — only two indices are stored; no cleaned copy of the string is built.

## Alternatives considered

- Reversing a filtered copy and comparing it: O(n) time but O(n) extra space, and it violates the
  "don't build a cleaned copy" requirement.
- Regex filter followed by a reverse comparison: also O(n) extra space, plus regex
  overhead.

## Language notes

### Python

`str.casefold()` is preferred over `str.lower()` for Unicode-correct case mapping;
`str.isalnum()` avoids hand-writing a character predicate and matches the task's wording.

### Go

A Go string is a sequence of bytes, not characters, so `s[i]` would split multi-byte
UTF-8 characters such as `é`. The indices are byte offsets into the unchecked part
`s[left:right]`, and each step decodes one whole rune from the front with
`utf8.DecodeRuneInString` or from the back with `utf8.DecodeLastRuneInString`, then moves
by that rune's size. Converting to `[]rune` first would be simpler, but it is the cleaned
copy the task rules out. `unicode.IsLetter || unicode.IsNumber` matches the definition of
alphanumeric, and `unicode.ToLower` on both runes stands in for case folding.

### PHP

A PHP string is bytes too, and `$s[$i]` is a single byte. The indices are byte offsets,
as in Go, and each step reads one whole UTF-8 character. From the front, the first byte
gives its length: below `0x80` one byte, below `0xE0` two, below `0xF0` three, otherwise
four. From the back, the offset steps back over continuation bytes (`0b10xxxxxx`) to the
first byte of the character. `substr` copies out only that character, a few bytes at a
time.

`mb_substr($s, $i, 1)` would be simpler, but it counts `$i` characters from the start of
the string on every call, so the loop becomes O(n²). `mb_str_split` and `preg_replace`
build the copy the task rules out. `preg_match('/[\p{L}\p{N}]/u', $char)` matches the
definition of alphanumeric for any character, while `ctype_alnum` only knows ASCII.
`mb_convert_case($char, MB_CASE_FOLD)` is the case folding.

### TypeScript

A JavaScript string is a sequence of UTF-16 code units, and `s[i]` is a single code unit.
Characters such as `é` or `日` fit in one, but a character outside the Basic Multilingual
Plane, such as `𝔸`, is a surrogate pair of two, so `s[i]` would see half a character. The
indices are code unit offsets into the unchecked part `s.slice(left, right)`, and each step
reads one whole character. From the front, `s.codePointAt(left)` decodes the pair when there
is one. From the back, the character is two units when `s.codePointAt(right - 2)` is above
`0xFFFF`, so the two units before `right` form a pair. Either way the index then moves by
the character's length, 1 or 2.

`[...s]` and `Array.from(s)` would split by characters too, but they build the copy the
task rules out, and so do `replace` and `split`. The regular expression `/[\p{L}\p{N}]/u`
matches the definition of alphanumeric for any character, and `toLowerCase()` on both
characters stands in for case folding, which JavaScript doesn't have. It only runs when the
characters differ, since each call allocates a new string.
