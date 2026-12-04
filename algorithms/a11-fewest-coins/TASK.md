---
id: a11
title: Fewest coins
tier: 3
skills: [dynamic-programming]
time: "O(amount × coins)"
space: "O(amount)"
---

# A11 — Fewest coins

**Tier:** 3 — Advanced
**Skills:** dynamic programming
**Target:** O(amount × coins) time, O(amount) space

## Task

Return the fewest coins that sum to `amount`, with unlimited coins of each denomination.
Return -1 if it can't be done.

## Contract

| Language | File | Public API |
| --- | --- | --- |
| Python | `a11.py` | `coin_change(coins: list[int], amount: int) -> int` |
| Go | `a11.go` | `func CoinChange(coins []int, amount int) int` |
| PHP | `A11.php` | `A11::coinChange(array $coins, int $amount): int` |
| TypeScript | `a11.ts` | `coinChange(coins: number[], amount: number): number` |

## Rules and edge cases

- Coins may be used any number of times.
- `amount == 0` needs zero coins, even if the coin list is empty.
- If the amount is unreachable, return `-1`; do not raise.
- Greedily taking the largest coin is wrong. For `coins=[1, 3, 4], amount=6`, greedy gives
  three coins (`4 + 1 + 1`) but the optimum is two (`3 + 3`).
- The returned value is the count of coins, not a list of coins.
- A timed test uses coins `[1, 5, 10, 25]` and amount `10_000` and requires the call to
  finish in under 1 second.

## Examples

| Input | Result |
| --- | --- |
| `coins=[1, 2, 5], amount=11` | `3` |
| `coins=[2], amount=3` | `-1` |
| `coins=[1], amount=0` | `0` |
| `coins=[1, 3, 4], amount=6` | `2` |
| `coins=[3, 7], amount=11` | `-1` |
| `coins=[186, 419, 83, 408], amount=6249` | `20` |
| `coins=[1, 5, 10, 25], amount=10_000` | `400` |

The examples come from the course's assertion block and are illustrative, not the full
test set. The hidden suite in `suite/` checks more.

## Complexity

Target: `O(amount × coins)` time, `O(amount)` space. Write one sentence explaining why
your solution meets it.
