"""Suite tests for A12 — Edit distance (algorithms/a12-edit-distance)."""

import random
import time
import tracemalloc

import pytest

from a12 import edit_distance

TIME_LIMIT = 2.0


def full_table(a, b):
    table = [[0] * (len(b) + 1) for _ in range(len(a) + 1)]
    for i in range(len(a) + 1):
        for j in range(len(b) + 1):
            if i == 0 or j == 0:
                table[i][j] = i + j
            elif a[i - 1] == b[j - 1]:
                table[i][j] = table[i - 1][j - 1]
            else:
                table[i][j] = 1 + min(table[i - 1][j - 1], table[i - 1][j], table[i][j - 1])
    return table[-1][-1]


@pytest.mark.parametrize(
    ("a", "b", "expected"),
    [
        ("", "", 0),
        ("abc", "", 3),
        ("a", "b", 1),
        ("a", "A", 1),
        # A swap of neighbours costs two edits, not one.
        ("ab", "ba", 2),
        ("abc", "abcdef", 3),
        ("xyzabc", "abc", 3),
        ("abc", "axc", 1),
        ("sunday", "saturday", 3),
        ("flaw", "lawn", 2),
    ],
)
def test_edge_cases(a, b, expected):
    assert edit_distance(a, b) == expected


def test_random_pairs_match_full_table():
    rng = random.Random(12)
    for _ in range(300):
        a = "".join(rng.choice("abc") for _ in range(rng.randint(0, 10)))
        b = "".join(rng.choice("abc") for _ in range(rng.randint(0, 10)))
        expected = full_table(a, b)
        assert edit_distance(a, b) == expected, (a, b)
        assert edit_distance(b, a) == expected, (b, a)


@pytest.mark.parametrize(("long_first"), [True, False], ids=["long-short", "short-long"])
def test_memory_grows_with_the_shorter_string(long_first):
    long, short = "x" * 50_000, "abcde"
    a, b = (long, short) if long_first else (short, long)
    tracemalloc.start()
    try:
        result = edit_distance(a, b)
        _, peak = tracemalloc.get_traced_memory()
    finally:
        tracemalloc.stop()
    assert result == 50_000
    assert peak < 64 * 1024, (
        f"peak allocation was {peak} bytes - keep one row over the shorter string"
    )


def test_longer_strings_are_fast():
    started = time.perf_counter()
    result = edit_distance("ab" * 500, "ba" * 500)
    elapsed = time.perf_counter() - started
    assert result == 2
    assert elapsed < TIME_LIMIT, f"took {elapsed:.3f}s - use O(min(n, m)) memory and a tight loop"
