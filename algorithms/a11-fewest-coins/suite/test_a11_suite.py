"""Suite tests for A11 — Fewest coins (algorithms/a11-fewest-coins)."""

import random
import time

import pytest

from a11 import coin_change

TIME_LIMIT = 1.0


def brute_force(coins, amount):
    """Breadth-first search over remaining amounts: the first hit uses fewest coins."""
    frontier, seen, steps = {amount}, {amount}, 0
    while frontier:
        if 0 in frontier:
            return steps
        frontier = {left - c for left in frontier for c in coins if left - c >= 0} - seen
        seen |= frontier
        steps += 1
    return -1


@pytest.mark.parametrize(
    ("coins", "amount", "expected"),
    [
        ([], 0, 0),
        ([], 5, -1),
        ([7], 14, 2),
        ([7], 3, -1),
        ([10, 1], 3, 3),
        # Greedy picks too many coins, or gets stuck.
        ([1, 5, 6, 9], 11, 2),
        ([2, 5], 6, 3),
        ([3, 5], 9, 3),
        ([3, 7, 405, 436], 8839, 25),
        # Order and duplicates in the coin list don't matter.
        ([5, 1, 5, 2], 11, 3),
        ([25, 10, 1], 30, 3),
    ],
)
def test_edge_cases(coins, amount, expected):
    assert coin_change(coins, amount) == expected


def test_does_not_mutate_input():
    coins = [5, 2, 1]
    coin_change(coins, 11)
    assert coins == [5, 2, 1], "input was mutated"


def test_random_cases_match_brute_force():
    rng = random.Random(11)
    for _ in range(200):
        coins = rng.sample(range(1, 30), rng.randint(1, 4))
        amount = rng.randint(0, 120)
        assert coin_change(coins, amount) == brute_force(coins, amount), (coins, amount)


def test_larger_amount_is_fast():
    started = time.perf_counter()
    result = coin_change([1, 5, 10, 25, 50, 100], 100_000)
    elapsed = time.perf_counter() - started
    assert result == 1000
    assert elapsed < TIME_LIMIT, f"took {elapsed:.3f}s - aim for O(amount x coins)"


def test_unreachable_large_amount_is_fast():
    started = time.perf_counter()
    result = coin_change([4, 6, 10], 99_999)  # all even, odd amount
    elapsed = time.perf_counter() - started
    assert result == -1
    assert elapsed < TIME_LIMIT, f"took {elapsed:.3f}s - aim for O(amount x coins)"
