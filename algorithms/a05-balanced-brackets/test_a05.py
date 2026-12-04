"""Tests for A5 — Balanced brackets (algorithms/a05-balanced-brackets)."""

import pytest

from a05 import is_balanced


@pytest.mark.parametrize(
    ("s", "expected"),
    [
        ("([]{})", True),
        ("([)]", False),
        ("((", False),
        ("", True),
        ("}", False),
        ("print(x[0] + {'a': 1}['a'])", True),
    ],
)
def test_is_balanced(s, expected):
    assert is_balanced(s) is expected
