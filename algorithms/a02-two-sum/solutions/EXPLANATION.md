# A2 — Two sum

## Approach

Scan the array once, keeping a hash map from value to its index. For each number, check
whether `target - number` has already been seen; if it has, return that earlier index and
the current one. Otherwise record the current value and continue.

## Why it is correct

At iteration `i`, the hash map holds exactly the elements at indices `0 … i-1`. If
`target - nums[i]` is present at index `j < i`, then `nums[j] + nums[i] == target`, and
the returned pair has the required order. Since the problem guarantees exactly one valid
pair, the first match found is that pair. Each element is stored only after the lookup,
so the same element can never be used twice.

## Complexity

- Time: O(n) — one pass, with O(1) average-cost hash-map lookup per element.
- Space: O(n) — at most n entries in the hash map.

## Alternatives considered

- Nested loops: O(n²) time; correct but fails the 100,000-element timing test.
- Sort plus two pointers: O(n log n) time and needs the original indices preserved, which
  complicates the code without improving the asymptotics over the hash map.

## Language notes

### Python

A plain `dict` is the right structure; `set` would lose the indices. Looking up before
inserting is what enforces `i < j` and avoids reusing one element when
`2 * nums[i] == target`.

### Go

A `map[int]int` is the dictionary, and `make(map[int]int, len(nums))` sizes it up front so
the map is not regrown on a large input. The two-value lookup `first, ok := seen[x]`
tells a missing key from a stored index `0`, which a bare `seen[x]` could not. Python raises
`ValueError` when no pair exists; in Go the function returns the pair together with an
`error`, and the solution returns `errors.New("no valid pair")` with zero indices instead
of panicking.

### PHP

A PHP array is an ordered hash map, so `$seen[$value] = $index` is the dictionary, and integer keys stay integers.
`isset($seen[$complement])` is the lookup: it is false for a missing key and for a stored `null`, but the stored
values are indices, so index `0` is still found. Looking up before inserting enforces `i < j` and keeps one element
from being paired with itself. `array_flip($nums)` would build the whole map in one call, but it keeps the last index
of a duplicate, so `[3, 3]` would lose index `0`. Arrays are passed by value, so the input can't be mutated. Where
Python raises `ValueError` when no pair exists, the solution throws `\InvalidArgumentException`.

### TypeScript

A `Map<number, number>` is the right structure: unlike a plain object it keeps numeric keys as numbers (object keys
become strings) and it has no inherited keys to trip over. `Map.get` returns
`undefined` for a missing key, so compare against `undefined` rather than testing the stored index for truthiness,
because index `0` is falsy. As in Python, looking up before inserting enforces `i < j` and keeps one element from
being paired with itself. The return type `[number, number]` is a tuple type, so the compiler checks the pair's
length.
