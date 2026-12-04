"""Tests for A3 — Best time to buy (algorithms/a03-best-time-to-buy)."""

import pytest

from a03 import max_profit


@pytest.mark.parametrize(
    ("prices", "expected"),
    [
        ([7, 1, 5, 3, 6, 4], 5),
        ([7, 6, 4, 3, 1], 0),
        ([], 0),
        ([2, 4, 1], 2),
        ([3, 2, 6, 5, 0, 3], 4),
    ],
)
def test_max_profit(prices, expected):
    assert max_profit(prices) == expected
