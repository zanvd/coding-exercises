"""Suite tests for A9 — Count islands (algorithms/a09-count-islands)."""

import time

import pytest

from a09 import num_islands

TIME_LIMIT = 1.0


def snake(size):
    """One island that winds through every row, as long as a path can be."""
    rows = []
    for row in range(size):
        if row % 2 == 0:
            rows.append("1" * size)
        elif row % 4 == 1:
            rows.append("0" * (size - 1) + "1")
        else:
            rows.append("1" + "0" * (size - 1))
    return rows


def checkerboard(size):
    even, odd = ("10" * size)[:size], ("01" * size)[:size]
    return [even if row % 2 == 0 else odd for row in range(size)]


@pytest.mark.parametrize(
    ("grid", "expected"),
    [
        (["0"], 0),
        (["000", "000"], 0),
        (["10101"], 3),
        (["1", "0", "1"], 2),
        (["111"], 1),
        (["1", "1", "1"], 1),
        # Edges don't wrap around to the other side.
        (["1001"], 2),
        (["1", "0", "0", "1"], 2),
        # Diagonal neighbours are separate islands.
        (["10", "01"], 2),
        (["01", "10"], 2),
        # Non-square grids, in both orientations.
        (["11", "00", "11", "00", "01"], 3),
        (["10001", "11011"], 2),
        # Water inside an island doesn't split it.
        (["111", "101", "111"], 1),
        (["11111", "10001", "10101", "10001", "11111"], 2),
    ],
)
def test_edge_cases(grid, expected):
    assert num_islands(grid) == expected


def test_does_not_mutate_input():
    grid = ["11000", "11000", "00100", "00011"]
    num_islands(grid)
    assert grid == ["11000", "11000", "00100", "00011"], "input was mutated"


def test_long_snake_is_one_island():
    assert num_islands(snake(300)) == 1


def test_checkerboard_has_no_connections():
    assert num_islands(checkerboard(300)) == 45_000


@pytest.mark.parametrize(
    ("grid", "expected"),
    [(snake(300), 1), (checkerboard(300), 45_000), (["1" * 300] * 300, 1)],
    ids=["snake", "checkerboard", "full"],
)
def test_large_grids_are_fast(grid, expected):
    started = time.perf_counter()
    result = num_islands(grid)
    elapsed = time.perf_counter() - started
    assert result == expected
    assert elapsed < TIME_LIMIT, f"took {elapsed:.3f}s - visit each cell once"
