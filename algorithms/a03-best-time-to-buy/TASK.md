---
id: a03
title: Best time to buy
tier: 1
skills: [arrays, greedy]
time: "O(n)"
space: "O(1)"
---

# A3 — Best time to buy

**Tier:** 1 — Warm-up
**Skills:** arrays, greedy
**Target:** O(n) time, O(1) space, one pass

## Task

`prices[i]` is a stock's price on day `i`. Buy once, then sell on a later day. Return the
maximum profit, or 0 if no trade makes money.

## Contract

| Language | File | Public API |
| --- | --- | --- |
| Python | `a03.py` | `max_profit(prices: list[int]) -> int` |
| Go | `a03.go` | `func MaxProfit(prices []int) int` |
| PHP | `A03.php` | `A03::maxProfit(array $prices): int` |
| TypeScript | `a03.ts` | `maxProfit(prices: number[]): number` |

## Rules and edge cases

- The buying day must be strictly before the selling day.
- If prices never rise, return `0` (do not make a trade).
- An empty list returns `0`, as does a single price.
- Prices are integers and may be equal.
- One pass is required; a nested search over all buy/sell pairs is too slow.

## Examples

| Input | Result |
| --- | --- |
| `[7, 1, 5, 3, 6, 4]` | `5` |
| `[7, 6, 4, 3, 1]` | `0` |
| `[]` | `0` |
| `[2, 4, 1]` | `2` |
| `[3, 2, 6, 5, 0, 3]` | `4` |

The examples come from the course's assertion block and are illustrative, not the full
test set. The hidden suite in `suite/` checks more.

## Complexity

Target: `O(n)` time, `O(1)` extra space, one pass. Write one sentence explaining why your
solution meets it.
