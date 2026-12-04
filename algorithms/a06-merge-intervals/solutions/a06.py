"""A6 — Merge intervals: reference solution."""


def merge_intervals(intervals: list[list[int]]) -> list[list[int]]:
    """Return merged intervals sorted by start, leaving the input untouched.

    Sort by start, then sweep while extending the last merged interval:
    O(n log n) time, O(n) space.
    """
    merged: list[list[int]] = []
    for start, end in sorted(intervals):
        if merged and start <= merged[-1][1]:
            if end > merged[-1][1]:
                merged[-1][1] = end
        else:
            merged.append([start, end])
    return merged
