"""Suite tests for A7 — Longest unique run (algorithms/a07-longest-unique-run)."""

import random
import time

import pytest

from a07 import longest_unique_substring

TIME_LIMIT = 1.0


def brute_force(s):
    best = 0
    for i in range(len(s)):
        for j in range(i, len(s)):
            if len(set(s[i : j + 1])) == j - i + 1:
                best = max(best, j - i + 1)
    return best


@pytest.mark.parametrize(
    ("s", "expected"),
    [
        ("a", 1),
        ("abcdef", 6),
        ("aab", 2),
        ("cdd", 2),
        ("abcb", 3),
        ("anviaj", 5),
        # The left edge must never move backwards.
        ("tmmzuxt", 5),
        ("abcbda", 4),
        # Every character counts, including spaces and case.
        ("a b c", 3),
        ("aA", 2),
        ("  ", 1),
        ("😀😀a😀", 2),
    ],
)
def test_edge_cases(s, expected):
    assert longest_unique_substring(s) == expected


def test_random_strings_match_brute_force():
    rng = random.Random(7)
    for _ in range(500):
        s = "".join(rng.choice("abcde") for _ in range(rng.randint(0, 20)))
        assert longest_unique_substring(s) == brute_force(s), s


def test_wide_window_is_fast():
    # Scanning the current window for each new character is O(n * window), even
    # with a fast built-in search.
    s = "".join(chr(i) for i in range(300_000)) * 2
    started = time.perf_counter()
    result = longest_unique_substring(s)
    elapsed = time.perf_counter() - started
    assert result == 300_000
    assert elapsed < TIME_LIMIT, f"took {elapsed:.3f}s - aim for O(n)"
