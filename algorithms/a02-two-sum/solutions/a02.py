"""A2 — Two sum: reference solution."""


def two_sum(nums: list[int], target: int) -> tuple[int, int]:
    """Return indices (i, j), i < j, of the pair summing to target.

    One pass with a value-to-index dictionary: O(n) time, O(n) space.
    """
    seen: dict[int, int] = {}
    for index, value in enumerate(nums):
        complement = target - value
        if complement in seen:
            return seen[complement], index
        seen[value] = index
    raise ValueError("no valid pair")
