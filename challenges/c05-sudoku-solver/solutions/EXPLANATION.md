# C5 — Sudoku solver

## Approach

`parse` strips all whitespace, checks the length and alphabet, and builds rows of ints.
`is_valid` collects the non-zero digits of every row, column and 3 × 3 box and checks for
duplicates. `solve` copies the grid, rejects invalid grids, builds a bit mask of used
digits per row, column and box, then backtracks choosing the empty cell with the fewest
candidates (MRV). `format_grid` joins cell strings with spaces, box bars and band
separators.

## Design

- `parse` normalises every blank representation to `0`, so the rest of the module has one
  representation to handle.
- `is_valid` is shared by `solve` and the tests; `solve` never trusts its input.
- Masks are 10-bit integers: bit `d` is set when digit `d` is used in a row, column or
  box. A cell's candidate mask is `FULL & ~(row_mask | col_mask | box_mask)`, and
  a population count gives the MRV score without extra bookkeeping.
- The search mutates only the copied board and the masks. Choosing the most constrained
  cell first prunes the tree dramatically compared with filling cells in reading order.
- `format_grid` builds each row from three box groups, which keeps the bar placement in
  one place.

## Why it is correct

`parse` accepts exactly the 81-cell alphabet described, so any other input fails with an error before it can reach the solver. `is_valid` mirrors the Sudoku rule directly:
a repeated digit in any unit is a violation, and zeros are ignored. In `solve`, the masks
always describe the current board because every placement sets the digit's bits and every
backtrack clears them. A cell with an empty candidate mask means the current partial
assignment cannot be extended, so that branch returns failure. If the search finds no
empty cell, every unit contains each digit exactly once, because no duplicate is ever
placed and the row has nine distinct digits. Since givens are part of the initial masks
and are never selected as empty, they cannot change. The input is copied before any
mutation, so the caller's grid is untouched.

## Complexity

- Time: worst case exponential in the number of empty cells (Sudoku is NP-complete), but
  MRV plus bit masks make the supplied puzzles tractable; the trap puzzle finishes well
  under the 10-second limit.
- Space: O(1) asymptotically — a 9 × 9 board copy, three 9-element mask arrays and
  recursion depth at most 81.

## Edge cases

- Whitespace, including newlines and indentation, is ignored by `parse`.
- `0` and `.` are interchangeable blanks.
- 80 or 82 cells, or any character outside `1-9`, `0`, `.`, is rejected with an error.
  That includes non-ASCII digits such as `５`.
- A grid with a repeated digit is invalid and `solve` returns `None` without searching.
- An unsolvable but otherwise valid grid returns `None`, not an exception.
- A completely empty puzzle is accepted and solved.
- `format_grid` renders blanks as `.` and always emits exactly 11 lines for a 9 × 9
  grid.

## Alternatives considered

- Reading-order backtracking: correct but the supplied trap puzzle defeats it by design.
- Exact-cover / Algorithm X: elegant for a generalised exact-cover solver, but a
  bit-mask MRV search is shorter and more than fast enough here.
- Solving in place and restoring the grid at the end: possible, but copying once is
  simpler and makes the no-mutation guarantee obvious.
- Doing full constraint propagation (naked/hidden singles) up front: faster on some
  puzzles, but adds code and is not needed to meet the time limit.

## Language notes

### Python

`parse` checks cells with `char in "123456789"` rather than `str.isdigit()`, which is also
true for non-ASCII digits. Python's arbitrary-size integers make the 10-bit masks cheap, and `int.bit_count()` gives
the candidate count directly. Recursion depth is bounded by the number of empty cells
(≤81), so the default recursion limit is safe. Iterating over the set bits with
`mask & -mask` avoids scanning all nine digits at each node.

### Go

`Grid` is the array type `[9][9]int`, not a slice of slices. A Sudoku grid always has a
fixed size, and arrays are values in Go: passing a `Grid` to `Solve` copies all 81 cells,
returning one copies it back, and `==` compares two grids cell by cell. That turns
several of Python's pitfalls into non-issues: rows can't share storage the way
`[[0] * 9] * 9` does, `Solve` can't modify the caller's grid, and the solution can't alias
the input, so the Python tests for those have no Go counterpart. The solver fills its own
copy in place.

`Parse` ranges over the string, which yields runes, so `٥` and `５` are each one invalid
cell rather than several bytes. The explicit `'1' <= r && r <= '9'` check rejects them,
where `unicode.IsDigit` would accept them. Python's `ValueError` becomes a returned
`error`, and `Solve` returns `(Grid, bool)` instead of `None`. An unsolvable puzzle is
an expected result, not an error, so the "comma ok" shape fits better than an `error`.

The candidate masks are plain `int`s. `bits.OnesCount` counts candidates as Python's
`int.bit_count()` does, `mask & -mask` isolates the lowest set bit, `mask &= mask - 1`
clears it, and `bits.TrailingZeros` turns the bit back into a digit. Because a digit is
only placed when its bit is clear in the row, column and box masks, XOR both sets and
clears it. Go's goroutine stacks grow as needed, and the recursion is at most 81 deep, so
it is never a concern.

### PHP

Arrays are values in PHP: `solve` gets a copy of the grid, fills it in and returns it, so it can't change
the caller's array, and `parse` can't return rows that share storage. The recursion takes the grid and the
bit masks by reference (`&`), so they aren't copied at each level. `$empties` is passed by value but never
written, so copy-on-write never copies it. The masks are ints with bits 1 to 9. `^=` sets a bit when a
digit is placed and clears it again on backtracking. PHP has no popcount, so
`substr_count(decbin($mask), '1')` counts the candidates. A 9-bit number is cheap to turn into a string.

`parse` removes whitespace with `preg_replace('/\s+/', ...)`, which matches only ASCII whitespace without the
`u` flag. It then checks the bytes with `strspn`. A non-ASCII digit such as `٥` is two or three bytes, so it
fails either the cell count or the character check. `array_chunk` splits the 81 cells into rows, and also
splits each row into boxes in `formatGrid`. `InvalidArgumentException` plays the part of Python's
`ValueError`.

### TypeScript

`Grid` is `number[][]`. `parse` removes whitespace with `/\s+/g` and spreads the string into characters, so a
character outside the Basic Multilingual Plane counts as one cell, as in Python, not two UTF-16 code units. Cells
are compared with `char >= "1" && char <= "9"`, which only holds for the ASCII digits. Each row is its own
`slice`, so the rows don't share an array. Bad input throws a plain `Error`, the counterpart of Python's
`ValueError`.

The masks fit easily in JavaScript's 32-bit bitwise operators. There is no built-in population count, so
`bitCount` clears the lowest set bit until none is left, at most nine steps. `mask & -mask` isolates the lowest
candidate and `31 - Math.clz32(bit)` turns it back into a digit. `solve` copies the grid with
`grid.map((row) => [...row])` before touching it, and returns `null` when there is no solution. The recursion depth
is at most the 81 cells, far from JavaScript's stack limit.
