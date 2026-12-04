"""Suite tests for A2 — Two sum (algorithms/a02-two-sum)."""

import random
import time

import pytest

from a02 import two_sum

TIME_LIMIT = 1.0


@pytest.mark.parametrize(
    ("nums", "target", "expected"),
    [
        # Half of the target appears once: it must not be paired with itself.
        ([4, 3, 5], 8, (1, 2)),
        ([1, 4, 6, 4], 8, (1, 3)),
        # The pair is far apart, not adjacent.
        ([1, 5, 9, 3], 4, (0, 3)),
        ([0, 4, 3, 0], 0, (0, 3)),
        ([-3, 4, 3, 90], 0, (0, 2)),
        ([5, -10, 7, 20], 10, (1, 3)),
        ([10**12, 7, -(10**12) + 1], 1, (0, 2)),
    ],
)
def test_edge_cases(nums, target, expected):
    assert two_sum(nums, target) == expected


def test_returns_a_tuple():
    assert type(two_sum([2, 7, 11, 15], 9)) is tuple


def test_does_not_mutate_input():
    nums = [15, 11, 7, 2]
    two_sum(nums, 9)
    assert nums == [15, 11, 7, 2], "input was mutated"


def test_random_lists_match_brute_force():
    rng = random.Random(2)
    for _ in range(300):
        n = rng.randint(2, 30)
        # Multiples of 4 plus two values that are 1 mod 4: only those two sum to
        # 2 mod 4, so the answer is unique.
        nums = rng.sample(range(-400, 400, 4), n)
        i, j = sorted(rng.sample(range(n), 2))
        nums[i] = rng.randrange(-399, 400, 4)
        nums[j] = rng.randrange(-399, 400, 4)
        assert two_sum(nums, nums[i] + nums[j]) == (i, j)


def test_pair_in_the_middle_is_fast():
    n = 100_000
    nums = [2 * i for i in range(n)]
    i, j = n // 3, 2 * n // 3
    nums[i], nums[j] = 10**9 + 1, 10**9 + 3  # the only odd values
    started = time.perf_counter()
    result = two_sum(nums, 2 * 10**9 + 4)
    elapsed = time.perf_counter() - started
    assert result == (i, j)
    assert elapsed < TIME_LIMIT, f"took {elapsed:.3f}s - aim for O(n)"
