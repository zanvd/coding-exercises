"""A4 — First occurrence: reference solution."""


def first_occurrence(nums: list[int], target: int) -> int:
    """Return the index of the first target in the sorted list, or -1.

    Hand-rolled lower-bound binary search: O(log n) time, O(1) space.
    """
    lo, hi = 0, len(nums)
    while lo < hi:
        mid = (lo + hi) // 2
        if nums[mid] < target:
            lo = mid + 1
        else:
            hi = mid
    if lo < len(nums) and nums[lo] == target:
        return lo
    return -1
