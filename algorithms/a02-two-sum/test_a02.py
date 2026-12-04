"""Tests for A2 — Two sum (algorithms/a02-two-sum)."""

import time

import pytest

from a02 import two_sum

TIME_LIMIT = 1.0


@pytest.mark.parametrize(
    ("nums", "target", "expected"),
    [
        ([2, 7, 11, 15], 9, (0, 1)),
        ([3, 2, 4], 6, (1, 2)),
        ([3, 3], 6, (0, 1)),
        ([-1, -2, -3, -4, -5], -8, (2, 4)),
    ],
)
def test_two_sum(nums, target, expected):
    assert two_sum(nums, target) == expected


def test_two_sum_large_input_is_fast():
    nums = list(range(100_000))
    started = time.perf_counter()
    result = two_sum(nums, 199_997)
    elapsed = time.perf_counter() - started
    assert result == (99_998, 99_999)
    assert elapsed < TIME_LIMIT, f"took {elapsed:.3f}s - aim for O(n)"
