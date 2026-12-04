"""Tests for C3 — Calculator (challenges/c03-calculator)."""

import pytest

from c03 import CalcError, evaluate, tokenize


def test_tokenize():
    assert tokenize("3.5*(2 - -1)") == ["3.5", "*", "(", "2", "-", "-", "1", ")"]
    assert tokenize("2**3") == ["2", "**", "3"]
    assert tokenize("2 * * 3") == ["2", "*", "*", "3"]
    with pytest.raises(CalcError):
        tokenize("2 + x")


VALID = [
    "1 + 2 * 3",
    "(1 + 2) * 3",
    "10 / 4",
    "2 ** 3 ** 2",
    "-2 ** 2",
    "(-2) ** 2",
    "2 * -3",
    "--3",
    "1 - 2 - 3",
    "100 / 10 / 5",
    "3.5 * (2 - -1)",
    "  42 ",
    "2 ** -1",
    "((((7))))",
    "8 / (3 - 1) ** 2 + 0.25",
]


@pytest.mark.parametrize("expr", VALID)
def test_matches_python(expr):
    expected = eval(expr)  # fine in a test: we trust these strings
    result = evaluate(expr)
    assert result == expected
    assert type(result) is type(expected)  # 6 / 3 is 2.0, but 2 * 3 is 6


INVALID = [
    "",
    "   ",
    "1 +",
    "(1 + 2",
    "1 + 2)",
    "2 * * 3",
    "1 2",
    "3..2",
    "()",
    "abc",
    "1 / 0",
    "1 / (2 - 2)",
]


@pytest.mark.parametrize("expr", INVALID)
def test_rejects_bad_input(expr):
    with pytest.raises(CalcError):
        evaluate(expr)


def test_no_eval_used():
    import inspect

    import c03

    source = inspect.getsource(c03)
    assert "eval(" not in source.replace("evaluate(", "")
    assert "import ast" not in source
