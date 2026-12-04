"""Tests for A4 — First occurrence (algorithms/a04-first-occurrence)."""

import time

import pytest

from a04 import first_occurrence

TIME_LIMIT = 1.0


@pytest.mark.parametrize(
    ("nums", "target", "expected"),
    [
        ([1, 2, 2, 2, 3], 2, 1),
        ([1, 2, 3], 4, -1),
        ([], 1, -1),
        ([5, 5, 5], 5, 0),
        ([1, 3, 5, 7], 0, -1),
    ],
)
def test_first_occurrence(nums, target, expected):
    assert first_occurrence(nums, target) == expected


def test_first_occurrence_large_input_is_fast():
    big = [0] * 1_000_000 + [1] * 1_000_000
    started = time.perf_counter()
    for _ in range(1000):
        assert first_occurrence(big, 1) == 1_000_000
    elapsed = time.perf_counter() - started
    assert elapsed < TIME_LIMIT, f"took {elapsed:.3f}s - aim for O(log n)"
