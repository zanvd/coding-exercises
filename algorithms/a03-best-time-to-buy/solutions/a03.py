"""A3 — Best time to buy: reference solution."""

import math


def max_profit(prices: list[int]) -> int:
    """Return the best profit from one buy followed by one later sell.

    Track the minimum price so far and the best profit: O(n) time, O(1) space.
    """
    cheapest = math.inf
    best = 0
    for price in prices:
        if price < cheapest:
            cheapest = price
        elif price - cheapest > best:
            best = price - cheapest
    return best
