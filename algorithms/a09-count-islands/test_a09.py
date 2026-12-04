"""Tests for A9 — Count islands (algorithms/a09-count-islands)."""

import pytest

from a09 import num_islands


@pytest.mark.parametrize(
    ("grid", "expected"),
    [
        (["11000", "11000", "00100", "00011"], 3),
        (["11110", "11010", "11000", "00000"], 1),
        ([], 0),
        (["1"], 1),
        (["101", "010", "101"], 5),
        (["1" * 300] * 300, 1),
    ],
)
def test_num_islands(grid, expected):
    assert num_islands(grid) == expected
