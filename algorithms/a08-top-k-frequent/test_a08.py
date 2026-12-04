"""Tests for A8 — Top-k frequent (algorithms/a08-top-k-frequent)."""

import pytest

from a08 import top_k_frequent


@pytest.mark.parametrize(
    ("nums", "k", "expected"),
    [
        ([1, 1, 1, 2, 2, 3], 2, [1, 2]),
        ([4, 4, 5, 5, 6], 2, [4, 5]),
        ([7], 1, [7]),
        ([3, 1, 2, 2, 3, 1], 3, [1, 2, 3]),
        ([5, 5, 4, 4, 4, 6], 1, [4]),
    ],
)
def test_top_k_frequent(nums, k, expected):
    assert top_k_frequent(nums, k) == expected
