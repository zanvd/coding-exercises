"""Suite tests for A4 — First occurrence (algorithms/a04-first-occurrence)."""

import ast
import inspect
import random
import time

import pytest

import a04
from a04 import first_occurrence

TIME_LIMIT = 1.0


@pytest.mark.parametrize(
    ("nums", "target", "expected"),
    [
        ([4], 4, 0),
        ([4], 3, -1),
        ([4], 5, -1),
        ([1, 2, 3, 4, 5], 1, 0),
        ([1, 2, 3, 4, 5], 5, 4),
        ([1, 3, 5], 4, -1),
        ([1, 3, 5], 6, -1),
        ([1, 2, 2, 2, 2, 2, 2], 2, 1),
        ([2, 2, 2, 2, 2, 2, 3], 2, 0),
        ([1, 1, 2, 2, 3, 3], 3, 4),
        ([-5, -3, -3, 0, 0, 0, 7], -3, 1),
        ([-5, -3, -3, 0, 0, 0, 7], 0, 3),
    ],
)
def test_edge_cases(nums, target, expected):
    assert first_occurrence(nums, target) == expected


def test_does_not_mutate_input():
    nums = [1, 2, 2, 2, 3]
    first_occurrence(nums, 2)
    assert nums == [1, 2, 2, 2, 3], "input was mutated"


def test_random_lists_match_linear_scan():
    rng = random.Random(4)
    for _ in range(500):
        nums = sorted(rng.randint(-5, 5) for _ in range(rng.randint(0, 20)))
        for target in range(-7, 8):
            expected = nums.index(target) if target in nums else -1
            assert first_occurrence(nums, target) == expected, (nums, target)


def test_no_library_search():
    tree = ast.parse(inspect.getsource(a04))
    for node in ast.walk(tree):
        if isinstance(node, ast.Import):
            assert all("bisect" not in alias.name for alias in node.names), "don't use bisect"
        elif isinstance(node, ast.ImportFrom):
            assert "bisect" not in (node.module or ""), "don't use bisect"
        elif isinstance(node, ast.Attribute):
            assert node.attr != "index", "don't use list.index"


def test_long_run_of_duplicates_is_fast():
    # A search that finds any copy and then walks left is O(n) here.
    same = [7] * 2_000_000
    started = time.perf_counter()
    for _ in range(1000):
        assert first_occurrence(same, 7) == 0
    elapsed = time.perf_counter() - started
    assert elapsed < TIME_LIMIT, f"took {elapsed:.3f}s - aim for O(log n)"


def test_absent_target_is_fast():
    evens = list(range(0, 4_000_000, 2))
    started = time.perf_counter()
    for target in range(1, 2001, 2):
        assert first_occurrence(evens, target) == -1
    elapsed = time.perf_counter() - started
    assert elapsed < TIME_LIMIT, f"took {elapsed:.3f}s - aim for O(log n)"
