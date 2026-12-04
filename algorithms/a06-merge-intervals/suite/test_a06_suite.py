"""Suite tests for A6 — Merge intervals (algorithms/a06-merge-intervals)."""

import copy
import random
import time

import pytest

from a06 import merge_intervals

TIME_LIMIT = 1.0


def brute_force(intervals):
    covered = set()
    for start, end in intervals:
        # Doubled coordinates keep touching intervals connected and gaps apart.
        covered.update(range(2 * start, 2 * end + 1))
    merged = []
    for point in sorted(covered):
        if merged and point == merged[-1][1] + 1:
            merged[-1][1] = point
        else:
            merged.append([point, point])
    return [[start // 2, end // 2] for start, end in merged]


@pytest.mark.parametrize(
    ("intervals", "expected"),
    [
        ([[3, 7]], [[3, 7]]),
        ([[3, 3]], [[3, 3]]),
        ([[1, 1], [1, 1]], [[1, 1]]),
        # Adjacent integers are not touching.
        ([[1, 2], [3, 4]], [[1, 2], [3, 4]]),
        # Merges only show up after sorting.
        ([[6, 8], [1, 3], [2, 6]], [[1, 8]]),
        ([[4, 5], [1, 4], [0, 0]], [[0, 0], [1, 5]]),
        # The merged end is the max, not the last end seen.
        ([[1, 10], [2, 3], [4, 12]], [[1, 12]]),
        ([[1, 4], [1, 2]], [[1, 4]]),
        ([[1, 2], [1, 4]], [[1, 4]]),
        ([[-5, -1], [-2, 3]], [[-5, 3]]),
        ([[0, 0], [0, 5], [5, 5]], [[0, 5]]),
    ],
)
def test_edge_cases(intervals, expected):
    assert merge_intervals(intervals) == expected


def test_does_not_mutate_input_or_inner_lists():
    data = [[8, 10], [1, 3], [2, 6], [15, 18]]
    before = copy.deepcopy(data)
    inner = list(data)
    merge_intervals(data)
    assert data == before, "input was mutated"
    assert all(a is b for a, b in zip(data, inner)), "input's inner lists were replaced"


def test_result_does_not_alias_input():
    data = [[5, 6], [1, 2]]
    result = merge_intervals(data)
    assert all(out is not original for out in result for original in data)
    result[0][1] = 99
    assert data == [[5, 6], [1, 2]], "changing the result changed the input"


def test_random_lists_match_brute_force():
    rng = random.Random(6)
    for _ in range(300):
        intervals = []
        for _ in range(rng.randint(0, 12)):
            start = rng.randint(-10, 30)
            intervals.append([start, start + rng.randint(0, 6)])
        assert merge_intervals(intervals) == brute_force(intervals), intervals


def test_large_input_is_fast():
    rng = random.Random(60)
    # Disjoint pairs [4i, 4i + 1] in random order: nothing merges.
    intervals = [[4 * i, 4 * i + 1] for i in range(100_000)]
    rng.shuffle(intervals)
    started = time.perf_counter()
    result = merge_intervals(intervals)
    elapsed = time.perf_counter() - started
    assert len(result) == 100_000 and result[-1] == [399_996, 399_997]
    assert elapsed < TIME_LIMIT, f"took {elapsed:.3f}s - aim for O(n log n)"
