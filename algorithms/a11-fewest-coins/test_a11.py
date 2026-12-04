"""Tests for A11 — Fewest coins (algorithms/a11-fewest-coins)."""

import time

import pytest

from a11 import coin_change

TIME_LIMIT = 1.0


@pytest.mark.parametrize(
    ("coins", "amount", "expected"),
    [
        ([1, 2, 5], 11, 3),
        ([2], 3, -1),
        ([1], 0, 0),
        ([1, 3, 4], 6, 2),
        ([3, 7], 11, -1),
        ([186, 419, 83, 408], 6249, 20),
    ],
)
def test_coin_change(coins, amount, expected):
    assert coin_change(coins, amount) == expected


def test_coin_change_large_amount_is_fast():
    started = time.perf_counter()
    result = coin_change([1, 5, 10, 25], 10_000)
    elapsed = time.perf_counter() - started
    assert result == 400
    assert elapsed < TIME_LIMIT, f"took {elapsed:.3f}s - aim for O(amount x coins)"
