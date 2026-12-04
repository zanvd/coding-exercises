"""Tests for A12 — Edit distance (algorithms/a12-edit-distance)."""

import time

import pytest

from a12 import edit_distance

TIME_LIMIT = 2.0


@pytest.mark.parametrize(
    ("a", "b", "expected"),
    [
        ("horse", "ros", 3),
        ("intention", "execution", 5),
        ("", "abc", 3),
        ("same", "same", 0),
        ("kitten", "sitting", 3),
    ],
)
def test_edit_distance(a, b, expected):
    assert edit_distance(a, b) == expected


def test_edit_distance_large_input_is_fast():
    started = time.perf_counter()
    result = edit_distance("a" * 500, "b" * 500)
    elapsed = time.perf_counter() - started
    assert result == 500
    assert elapsed < TIME_LIMIT, f"took {elapsed:.3f}s - use O(min(n, m)) memory and a tight loop"
