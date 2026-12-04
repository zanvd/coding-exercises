"""Tests for A7 — Longest unique run (algorithms/a07-longest-unique-run)."""

import time

import pytest

from a07 import longest_unique_substring

TIME_LIMIT = 1.0


@pytest.mark.parametrize(
    ("s", "expected"),
    [
        ("abcabcbb", 3),
        ("bbbbb", 1),
        ("pwwkew", 3),
        ("", 0),
        ("abba", 2),
        ("dvdf", 3),
    ],
)
def test_longest_unique_substring(s, expected):
    assert longest_unique_substring(s) == expected


def test_longest_unique_substring_large_input_is_fast():
    s = "".join(chr(i) for i in range(20_000)) * 2
    started = time.perf_counter()
    result = longest_unique_substring(s)
    elapsed = time.perf_counter() - started
    assert result == 20_000
    assert elapsed < TIME_LIMIT, f"took {elapsed:.3f}s - aim for O(n)"
