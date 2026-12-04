"""Tests for A13 — Cheapest route (algorithms/a13-cheapest-route)."""

import math

import pytest

from a13 import shortest_path

GRAPH = {
    "A": {"B": 4, "C": 2},
    "B": {"D": 5},
    "C": {"B": 1, "D": 8, "E": 10},
    "D": {"E": 2, "F": 6},
    "E": {"F": 2},
    "F": {"H": 3},
    "G": {"A": 1},
}


@pytest.mark.parametrize(
    ("start", "goal", "expected"),
    [
        ("A", "F", (12, ["A", "C", "B", "D", "E", "F"])),
        ("C", "E", (8, ["C", "B", "D", "E"])),
        ("A", "H", (15, ["A", "C", "B", "D", "E", "F", "H"])),
        ("A", "A", (0, ["A"])),
        ("A", "G", (math.inf, [])),
    ],
)
def test_shortest_path(start, goal, expected):
    assert shortest_path(GRAPH, start, goal) == expected
