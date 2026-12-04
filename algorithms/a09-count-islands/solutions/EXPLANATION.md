# A9 — Count islands

## Approach

Copy the grid into rows of mutable characters. Scan the cells; each time an unvisited
`"1"` is found, count one island and flood-fill from that cell with an explicit stack:
mark the cell as water/visited on pop and push its four in-bounds neighbours that are
still land.

## Why it is correct

The flood fill visits exactly the cells reachable from the starting cell through
four-directional land steps, which is the definition of one island, and marks them so
they cannot start another island. Every land cell belongs to exactly one such connected
component, so counting the times the scan finds fresh land counts every island once.

## Complexity

- Time: O(rows × cols) — each cell is inspected during the scan and pushed at most once.
- Space: O(rows × cols) — the mutable grid copy plus the stack, whose worst case is all
  cells.

## Alternatives considered

- Recursive flood fill: same asymptotics, but the 300 × 300 all-land case recurses 90,000
  frames deep and would exceed the default call-stack limit of many languages.
- Union-find over land cells: O(rows × cols α) but with more code and more constant
  overhead for no benefit here.
- A separate `visited` matrix: correct, but copying the grid and clearing cells is simpler
  and uses the same order of memory.

## Language notes

### Python

Converting strings with `list(row)` and copying the outer list is enough to avoid
mutating the caller's grid. An explicit `list` as a stack is fast; `collections.deque`
would be preferable if breadth-first order were required, which it is not.

### Go

Goroutine stacks grow on demand, so a recursive flood fill over 90,000 cells would work in
Go, unlike in Python. The explicit stack is kept because it is cheap and does not depend on
the maximum stack size (1 GB by default on 64-bit). A string is immutable, so the grid is
copied into `[][]byte` to mark visited cells; indexing a string yields bytes and the cells
are ASCII, so no runes are involved. The stack is a plain slice: push with `append`, pop by
re-slicing `stack[:len(stack)-1]`. A local `point` struct and an array of direction
offsets keep the neighbour loop as short as Python's tuples.

### PHP

PHP arrays are copied on assignment (copy-on-write), so `$grid` is already the function's
own value and writing to it never changes the caller's array. A string can't be changed
by `$row[$i] = '0'` without rewriting the row, so `array_map(str_split(...), $grid)` turns
each row into an array of characters first.

The stack is a plain array: `$stack[] = …` pushes and `array_pop($stack)` pops, both in
O(1). `array_shift` would be the queue version and is O(n) on a large array, so a
breadth-first search wants an index into the array or an `SplQueue` instead. PHP has no
fixed recursion limit, but a deep recursion eventually exhausts the stack (PHP 8.3 and later report
a stack-size error), so the explicit stack stays the safer choice on the 300 × 300 grid.
`[$row, $col] = array_pop($stack)` unpacks the pair.

### TypeScript

Strings are immutable, so the grid can't be marked in place the way a character array can.
A `Uint8Array` of `rows * cols` flags, indexed as `row * cols + col`, records visited cells
and leaves the caller's array untouched. The same flat index goes on the stack as a plain
number. JavaScript's call stack is limited to roughly ten thousand frames, so a recursive fill
over a 90,000-cell snake would overflow, and an explicit array stack with `push` and `pop` is
the way around it. `grid[r][c]` reads one character, and out-of-range indices give `undefined`
rather than an error, so the bounds are still checked explicitly.
