"""A7 — Longest unique run: reference solution."""


def longest_unique_substring(s: str) -> int:
    """Return the length of the longest substring without repeated characters.

    Sliding window with last-seen positions: O(n) time, O(alphabet) space.
    """
    last_seen: dict[str, int] = {}
    left = 0
    best = 0
    for right, char in enumerate(s):
        previous = last_seen.get(char)
        if previous is not None and previous >= left:
            left = previous + 1
        last_seen[char] = right
        best = max(best, right - left + 1)
    return best
