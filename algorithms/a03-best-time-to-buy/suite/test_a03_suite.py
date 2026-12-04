"""Suite tests for A3 — Best time to buy (algorithms/a03-best-time-to-buy)."""

import random
import time

import pytest

from a03 import max_profit

TIME_LIMIT = 1.0


def brute_force(prices):
    gains = (
        prices[j] - prices[i] for i in range(len(prices)) for j in range(i + 1, len(prices))
    )
    return max(0, max(gains, default=0))


@pytest.mark.parametrize(
    ("prices", "expected"),
    [
        ([5], 0),
        ([5, 5, 5], 0),
        ([0, 0], 0),
        ([1, 2], 1),
        ([2, 1], 0),
        # The global minimum comes after the global maximum.
        ([2, 10, 1, 3], 8),
        ([3, 8, 1, 2], 5),
        # One trade only: summing every rise is wrong.
        ([1, 5, 3, 6], 5),
        ([1, 2, 1, 2, 1, 2], 1),
        # The best trade starts at a later, lower minimum.
        ([4, 6, 1, 9], 8),
        ([10**12, 1, 10**12], 10**12 - 1),
    ],
)
def test_edge_cases(prices, expected):
    assert max_profit(prices) == expected


def test_does_not_mutate_input():
    prices = [7, 1, 5, 3, 6, 4]
    max_profit(prices)
    assert prices == [7, 1, 5, 3, 6, 4], "input was mutated"


def test_random_lists_match_brute_force():
    rng = random.Random(3)
    for _ in range(300):
        prices = [rng.randint(0, 50) for _ in range(rng.randint(0, 25))]
        assert max_profit(prices) == brute_force(prices), prices


def test_large_input_is_fast():
    n = 1_000_000
    prices = [(i * 7919) % 100_003 for i in range(n)]
    expected = 100_002  # day 0 costs 0 and a later day reaches 100_002
    started = time.perf_counter()
    result = max_profit(prices)
    elapsed = time.perf_counter() - started
    assert result == expected
    assert elapsed < TIME_LIMIT, f"took {elapsed:.3f}s - aim for one O(n) pass"
