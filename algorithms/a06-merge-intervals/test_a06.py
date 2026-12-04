"""Tests for A6 — Merge intervals (algorithms/a06-merge-intervals)."""

import pytest

from a06 import merge_intervals


@pytest.mark.parametrize(
    ("intervals", "expected"),
    [
        ([[1, 3], [2, 6], [8, 10], [15, 18]], [[1, 6], [8, 10], [15, 18]]),
        ([[1, 4], [4, 5]], [[1, 5]]),
        ([[5, 6], [1, 2]], [[1, 2], [5, 6]]),
        ([], []),
        ([[1, 10], [2, 3], [4, 5]], [[1, 10]]),
    ],
)
def test_merge_intervals(intervals, expected):
    assert merge_intervals(intervals) == expected


def test_merge_intervals_does_not_mutate_input():
    data = [[2, 3], [1, 2]]
    merge_intervals(data)
    assert data == [[2, 3], [1, 2]], "input was mutated"
