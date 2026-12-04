# A11 — Fewest coins

## Approach

Bottom-up dynamic programming over amounts. `fewest[a]` is the minimum number of coins
that sum exactly to `a`. Start with `fewest[0] = 0` and every other entry at infinity;
for each amount from 1 upward, try each coin `c <= a` and set
`fewest[a] = min(fewest[a], fewest[a - c] + 1)`.

## Why it is correct

Any solution for amount `a` ends with some coin `c`, leaving a subproblem `a - c` that
must itself be solved optimally; taking the minimum over all coins therefore considers
the optimal solution's last coin and cannot miss it. The base case is exact, and
unreachable subproblems stay at infinity, which the final return maps to -1. This is also
why the greedy strategy fails: `[1, 3, 4]` and amount 6 needs the non-greedy `3 + 3`.

## Complexity

- Time: O(amount × number of coins) — the table is filled once per amount/coin pair.
- Space: O(amount) — only the one-dimensional table is kept.

## Alternatives considered

- Greedy largest-coin-first: fast but wrong for arbitrary denominations.
- Breadth-first search over amounts: explores the same state graph; correct, but the DP
  table is simpler and has the same worst-case size.
- Memoized recursion: same recurrence, but risks deep recursion for large amounts and has
  more call overhead.

## Language notes

### Python

`math.inf` avoids picking a magic large integer as the unreachable sentinel, and adding 1
to infinity stays infinity. Starting the inner loop at each amount and iterating over all
coins is cache-friendly enough for 10,000 amounts; the timed test passes comfortably.

### Go

Go has no `math.Inf` for integers, so the unreachable sentinel is `amount + 1`: it is
larger than any real answer, since at most `amount` coins of value 1 are ever needed, and
adding 1 to it cannot overflow. The final comparison against the sentinel turns it into
the `-1` the task asks for. The builtins `min` (Go 1.21+) and `make` give a zeroed table,
so entry 0 is already 0 and the loop starts at 1. An empty or nil `coins` slice needs no
special case: the table stays at the sentinel for every amount above 0.

### PHP

PHP has `INF`, but it is a float, so a table of `INF` and ints mixes types and the result
would need an `(int)` cast under `strict_types`. A sentinel of `$amount + 1` keeps the
table ints: no answer can need more than `$amount` coins, because the smallest coin is at
least 1. The table starts as `array_fill(0, $amount + 1, $unreachable)`.

`PHP_INT_MAX` is the other obvious sentinel, but then `$fewest[$current - $coin] + 1`
overflows to a float for an unreachable entry, so the table would mix ints and floats.

### TypeScript

`Infinity` is a regular `number`, and `Infinity + 1` is still `Infinity`, so unreachable
amounts need no separate sentinel or check inside the loop. A `Float64Array` filled with
`Infinity` (`new Float64Array(n).fill(Infinity)`) can hold it, whereas an integer typed array
can't. The final answer maps `Infinity` back to `-1` with `Number.isFinite`. A plain
`new Array(n).fill(Infinity)` works too, but the typed array is contiguous and doesn't box
values, which matters for amounts like 100,000.
