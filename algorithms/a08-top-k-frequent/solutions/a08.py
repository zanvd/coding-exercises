"""A8 — Top-k frequent: reference solution."""

import heapq
from collections import Counter


def top_k_frequent(nums: list[int], k: int) -> list[int]:
    """Return the k most frequent values, ties broken by smaller value.

    Count, then select k with a bounded heap: O(n log k) time, O(n) space.
    """
    counts = Counter(nums)
    return heapq.nsmallest(k, counts, key=lambda value: (-counts[value], value))
