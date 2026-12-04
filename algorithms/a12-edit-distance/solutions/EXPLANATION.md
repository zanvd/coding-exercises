# A12 — Edit distance

## Approach

Use the standard Levenshtein recurrence but keep only one row of the table. Let `prev[j]`
be the distance between the prefix of the longer string processed so far and the first
`j` characters of the shorter string. Each new character builds `cur`: `cur[0]` is the
number of deletions so far, and each `cur[j]` is the minimum of deletion
(`prev[j] + 1`), insertion (`cur[j - 1] + 1`) and match/substitution
(`prev[j - 1] + cost`).

## Why it is correct

The edit distance satisfies the recurrence where the last edit is a delete, an insert, or
a match/substitute of the final characters. Every alignment ends in one of these cases, so
taking the minimum is exhaustive. Rows depend only on the previous row, so discarding
older rows loses no information. Iterating over the longer string and sizing the row for
the shorter one preserves the result because edit distance is symmetric.

## Complexity

- Time: O(n × m) — one constant-time cell computation per pair of prefixes.
- Space: O(min(n, m)) — only two rows sized for the shorter string.

## Alternatives considered

- A full `(n + 1) × (m + 1)` table: simpler to explain but uses O(n × m) memory, which the
  task explicitly rules out.
- Hirschberg's algorithm: O(min(n, m)) space and allows reconstructing the edit script,
  but it is significantly more complex and not needed for a distance-only answer.
- Recursive memoization: same time bound and O(n × m) memo entries, plus recursion
  overhead.

## Language notes

### Python

Looping with `enumerate` and a local `prev`/`cur` reference keeps the inner loop fast.
Because edit distance is symmetric, swapping the arguments is safe and guarantees the
row length is the smaller dimension. The bonus edit list would require storing
back-pointers and is intentionally out of scope.

### Go

A Go string is bytes, so indexing or `len` would count `é` as two characters and charge two
edits for it. `for _, ra := range a` decodes one rune per step without allocating, and
`utf8.RuneCountInString` finds the shorter string without converting it. Only the shorter
string is converted to `[]rune` so that it can be indexed by column, which keeps the extra
space at O(min(n, m)). Converting both would copy the 50,000-character input the memory
test uses.

Instead of two slices, `prev` and `cur`, a single `row` is updated in place. The one entry
it would overwrite that the next cell still needs, the diagonal, is saved in `diag` first.
The built-in `min` takes all three candidates.

### PHP

A PHP string is bytes, and `$s[$i]` is a single byte, so the solution compares bytes. That
is the same as comparing characters for ASCII, but a multi-byte UTF-8 character such as
`é` would count as several edits. Comparing characters would need `mb_str_split`, which
builds an array as long as the string and gives up the space bound. `$a[$i - 1] ===
$b[$j - 1]` indexes the string in place without allocating, so the long string is never
copied.

`range(0, $m)` builds the first row, and it also works for `$m = 0`, where it gives `[0]`.
The two rows are plain packed arrays. `$prev = $cur` shares the array until one of them is
written to, so swapping the rows doesn't copy it. The tight loop calls `min` with three
arguments. A chain of ternaries is faster, but `min` reads better and is fast enough.

### TypeScript

A JavaScript string is a sequence of UTF-16 code units, so `a.length` and `a[i]` count and
return code units. A character outside the Basic Multilingual Plane, such as `𝔸`, is two of
them, and comparing code units would price its insert at 2 and could match half of one
character against half of another. `for (const char of a)` iterates by code point and needs
no copy of the longer string, and `Array.from(b, (c) => c.codePointAt(0)!)` turns the
shorter one into the code point row's lookup table, which is as small as the row itself.
Swapping by `.length` still picks a shorter string in the sense that matters for memory,
since the code point count is never above the code unit count.

The two rows are plain arrays swapped with `[prev, cur] = [cur, prev]`, so nothing is
allocated per row. Comparing numbers from `codePointAt` instead of one-character strings
keeps the inner loop free of string comparisons.
