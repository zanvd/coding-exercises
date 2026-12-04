"""A12 — Edit distance: reference solution."""


def edit_distance(a: str, b: str) -> int:
    """Return the Levenshtein distance between a and b.

    One-row dynamic programming over the longer string: O(n × m) time,
    O(min(n, m)) space.
    """
    if len(a) < len(b):
        a, b = b, a

    # b is the shorter string, so every row has len(b) + 1 entries.
    prev = list(range(len(b) + 1))
    for i, char_a in enumerate(a, start=1):
        cur = [i] + [0] * len(b)
        for j, char_b in enumerate(b, start=1):
            if char_a == char_b:
                cur[j] = prev[j - 1]
            else:
                cur[j] = 1 + min(prev[j - 1], prev[j], cur[j - 1])
        prev = cur
    return prev[-1]
