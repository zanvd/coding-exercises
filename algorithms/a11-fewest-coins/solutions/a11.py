"""A11 — Fewest coins: reference solution."""

import math


def coin_change(coins: list[int], amount: int) -> int:
    """Return the minimum number of coins summing to amount, or -1.

    Bottom-up DP over amounts: O(amount × coins) time, O(amount) space.
    """
    fewest = [math.inf] * (amount + 1)
    fewest[0] = 0
    for current in range(1, amount + 1):
        for coin in coins:
            if coin <= current:
                candidate = fewest[current - coin] + 1
                if candidate < fewest[current]:
                    fewest[current] = candidate
    return -1 if math.isinf(fewest[amount]) else int(fewest[amount])
