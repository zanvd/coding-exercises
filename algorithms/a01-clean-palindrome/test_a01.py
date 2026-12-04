"""Tests for A1 — Clean palindrome (algorithms/a01-clean-palindrome)."""

import pytest

from a01 import is_palindrome


@pytest.mark.parametrize(
    ("s", "expected"),
    [
        ("A man, a plan, a canal: Panama", True),
        ("race a car", False),
        ("", True),
        (".,!", True),
        ("No 'x' in Nixon", True),
        ("0P", False),
    ],
)
def test_is_palindrome(s, expected):
    assert is_palindrome(s) is expected
