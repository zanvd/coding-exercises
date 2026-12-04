"""Suite tests for A1 — Clean palindrome (algorithms/a01-clean-palindrome)."""

import time
import tracemalloc

import pytest

from a01 import is_palindrome

TIME_LIMIT = 1.0


@pytest.mark.parametrize(
    ("s", "expected"),
    [
        ("a", True),
        ("ab", False),
        ("Aa", True),
        ("AbBa", True),
        # Digits count as alphanumeric, so they can't be skipped.
        ("a1", False),
        ("1a2", False),
        ("12321", True),
        ("1b1", True),
        # Lopsided punctuation: the pointers skip different amounts on each side.
        ("a.", True),
        (".a", True),
        ("!!a!!!", True),
        (",,a,b,,,a", True),
        (",,a,b,,,c", False),
        ("Was it a car or a cat I saw?", True),
        ("ab-ba!", True),
        ("ab-ca", False),
        # Only non-alphanumerics: the skip loops must stay in bounds.
        ("!", True),
        ("  \t\n ", True),
        ("_-_", True),
        # Multi-byte characters count as one character each.
        ("é", True),
        ("éa", False),
        ("aé", False),
        ("Ésé", True),
        ("日本日", True),
        ("日本", False),
    ],
)
def test_edge_cases(s, expected):
    assert is_palindrome(s) is expected


def test_mismatch_in_the_middle():
    s = "a" * 500 + "bc" + "a" * 500
    assert is_palindrome(s) is False


def test_no_cleaned_copy_is_built():
    s = ("Ab, c!" * 50_000) + ("c, bA" * 50_000)
    assert is_palindrome(s) is True  # warm up anything lazily allocated
    tracemalloc.start()
    try:
        assert is_palindrome(s) is True
        _, peak = tracemalloc.get_traced_memory()
    finally:
        tracemalloc.stop()
    assert peak < 64 * 1024, (
        f"peak allocation was {peak} bytes for a {len(s)}-character input - "
        "compare in place instead of building a cleaned or reversed copy"
    )


def test_large_input_is_fast():
    half = "Ab, c! 1" * 125_000
    s = half + half[::-1]
    started = time.perf_counter()
    result = is_palindrome(s)
    elapsed = time.perf_counter() - started
    assert result is True
    assert elapsed < TIME_LIMIT, f"took {elapsed:.3f}s - aim for O(n)"
