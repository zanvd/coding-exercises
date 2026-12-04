"""Suite tests for A5 — Balanced brackets (algorithms/a05-balanced-brackets)."""

import time

import pytest

from a05 import is_balanced

TIME_LIMIT = 1.0


@pytest.mark.parametrize(
    ("s", "expected"),
    [
        # Closers with an empty stack.
        (")", False),
        ("]", False),
        ("a)b", False),
        ("())", False),
        # Counting alone is not enough: order matters.
        (")(", False),
        ("())(", False),
        ("][", False),
        # Mismatched types.
        ("(]", False),
        ("{)", False),
        ("[}", False),
        ("[(])", False),
        # Unclosed openers after a balanced prefix.
        ("()(", False),
        ("{[]", False),
        ("(((())", False),
        # Nested and sequential.
        ("{[()()]}", True),
        ("()[]{}", True),
        ("((()))", True),
        # No brackets at all, and characters that look like brackets but aren't.
        ("hello world", True),
        ("<(>)", True),
        ("<<", True),
        ("if (a < b) { x[i] = '>'; }", True),
    ],
)
def test_edge_cases(s, expected):
    assert is_balanced(s) is expected


def test_deep_nesting():
    depth = 100_000
    assert is_balanced("([{" * depth + "}])" * depth) is True
    assert is_balanced("([{" * depth + "}])" * (depth - 1) + "})]") is False


def test_large_input_is_fast():
    # Repeatedly deleting "()" pairs from the string is O(n^2) on deep nesting.
    depth = 250_000
    s = "(" * depth + "[x]" + ")" * depth
    started = time.perf_counter()
    result = is_balanced(s)
    elapsed = time.perf_counter() - started
    assert result is True
    assert elapsed < TIME_LIMIT, f"took {elapsed:.3f}s - aim for one O(n) pass"
