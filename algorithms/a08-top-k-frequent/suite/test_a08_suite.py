"""Suite tests for A8 — Top-k frequent (algorithms/a08-top-k-frequent)."""

import random
import time
from collections import Counter

import pytest

from a08 import top_k_frequent

TIME_LIMIT = 1.0


def brute_force(nums, k):
    counts = Counter(nums)
    return sorted(counts, key=lambda value: (-counts[value], value))[:k]


@pytest.mark.parametrize(
    ("nums", "k", "expected"),
    [
        # All tied: the smallest values win.
        ([4, 3, 2, 1], 2, [1, 2]),
        # Ties are broken by value, not by first appearance.
        ([5, 3, 5, 3], 2, [3, 5]),
        ([9, 9, 1, 1, 5], 1, [1]),
        # Numeric order, not string order.
        ([10, 9, 10, 9], 2, [9, 10]),
        ([-1, 2, -1, 2, 3], 2, [-1, 2]),
        ([-5, 3, 3, -5, 0], 3, [-5, 3, 0]),
        # Count first, then value.
        ([1, 2, 2, 3, 3, 3], 3, [3, 2, 1]),
        ([0, 0, 0], 1, [0]),
    ],
)
def test_edge_cases(nums, k, expected):
    assert top_k_frequent(nums, k) == expected


def test_does_not_mutate_input():
    nums = [3, 1, 2, 2, 3, 1]
    top_k_frequent(nums, 2)
    assert nums == [3, 1, 2, 2, 3, 1], "input was mutated"


def test_random_lists_match_brute_force():
    rng = random.Random(8)
    for _ in range(300):
        nums = [rng.randint(-6, 6) for _ in range(rng.randint(1, 30))]
        k = rng.randint(1, len(set(nums)))
        assert top_k_frequent(nums, k) == brute_force(nums, k), (nums, k)


def test_many_distinct_values_is_fast():
    # Calling nums.count(v) for every distinct value is O(n * distinct).
    rng = random.Random(80)
    nums = [rng.randrange(50_000) for _ in range(200_000)]
    expected = brute_force(nums, 10)
    started = time.perf_counter()
    result = top_k_frequent(nums, 10)
    elapsed = time.perf_counter() - started
    assert result == expected
    assert elapsed < TIME_LIMIT, f"took {elapsed:.3f}s - count in one pass"
