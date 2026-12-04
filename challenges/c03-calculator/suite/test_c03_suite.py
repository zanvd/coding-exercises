"""Suite tests for C3 — Calculator (challenges/c03-calculator)."""

import ast
import inspect
import random
import warnings

import pytest

import c03
from c03 import CalcError, evaluate, tokenize


def python_result(expr):
    """What Python makes of expr, or the exception it raises."""
    try:
        with warnings.catch_warnings():
            warnings.simplefilter("ignore")
            return eval(expr)  # fine in a test: the strings are generated here
    except Exception as exc:  # SyntaxError, ZeroDivisionError, TypeError, ...
        return exc


@pytest.mark.parametrize(
    ("expr", "tokens"),
    [
        ("", []),
        ("  \t ", []),
        ("12+3", ["12", "+", "3"]),
        (".5*5.", [".5", "*", "5."]),
        ("2***3", ["2", "**", "*", "3"]),
        ("((1))", ["(", "(", "1", ")", ")"]),
        ("10/-2", ["10", "/", "-", "2"]),
    ],
)
def test_tokenize_edge_cases(expr, tokens):
    assert tokenize(expr) == tokens


@pytest.mark.parametrize(
    "expr",
    ["3..2", "1.2.3", ".", "1 . 2", "1e5", "5 % 2", "1_000", "2 ^ 3", "a", "١", "٣.٥", "²"],
)
def test_tokenize_rejects(expr):
    with pytest.raises(CalcError):
        tokenize(expr)


VALID = [
    # Types: / always gives a float, everything else keeps ints exact.
    "6 / 3",
    "1.5 + 1.5",
    "2 ** 100",
    "123456789123456789 * 987654321987654321",
    "10 ** 20 + 1",
    "2 ** 0.5",
    "0 ** 0",
    # Unary operators and their precedence around **.
    "+-+3",
    "-(-(3))",
    "- 2 ** -2",
    "2 ** -2 ** 2",
    "-2 ** 2 ** 0",
    "2 ** -(1 + 1)",
    "-(2) ** 2",
    "+2 ** 2",
    # Precedence and associativity.
    "2 * 3 + 4 * 5",
    "2 + 3 * 4 ** 2 / 8 - 1",
    "(2 + 3) * (4 - 1) / 5",
    "10 - 2 - 3 - 4",
    "64 / 4 / 2 / 2",
    "2 * 3 / 4 * 5",
    "1 - - 1",
    "7 - -7",
    # Floats, including the dotted forms Python accepts.
    "0.1 + 0.2",
    ".5 * 2",
    "5. + 1",
    "3.0 * 2",
    "(" * 50 + "1" + ")" * 50,
]


@pytest.mark.parametrize("expr", VALID)
def test_matches_python(expr):
    expected = eval(expr)  # fine in a test: we trust these strings
    result = evaluate(expr)
    assert result == expected
    assert type(result) is type(expected)


def test_long_flat_expression():
    assert evaluate("1 + " * 5000 + "1") == 5001
    assert evaluate("10000 - " + " - ".join(["1"] * 5000)) == 5000


INVALID = [
    "+",
    "-",
    "*1",
    "1 *",
    "**2",
    "(",
    ")",
    ")(",
    "((1)",
    "(1))",
    "(1)(2)",
    "2(3)",
    "(2)3",
    "2 ** ** 3",
    "2 *** 3",
    "2 // 3",
    "1 + * 2",
    "1 / 0.0",
    "5 / (3 - 3.0)",
    "0 ** -1",
    "0.0 ** -2",
    "1 . 2",
    "١ + 1",
]


@pytest.mark.parametrize("expr", INVALID)
def test_rejects_bad_input(expr):
    with pytest.raises(CalcError):
        evaluate(expr)


def test_random_expressions_match_python():
    rng = random.Random(3)
    tokens = ["0", "1", "2", "3", "0.5", "3.5", ".5", ".", "+", "-", "*", "/", "**", "(", ")"]
    checked = 0
    while checked < 10_000:
        parts = [rng.choice(tokens) for _ in range(rng.randint(1, 9))]
        if parts.count("**") > 2:  # keep powers small
            continue
        expr = " ".join(parts)
        expected = python_result(expr)
        # an exception, () from "( )", or a complex from a negative base to a fractional power
        if type(expected) not in (int, float):
            with pytest.raises(CalcError):
                evaluate(expr)
        else:
            result = evaluate(expr)
            assert result == expected, expr
            assert type(result) is type(expected), expr
        checked += 1


def test_does_not_use_pythons_compiler():
    tree = ast.parse(inspect.getsource(c03))
    for node in ast.walk(tree):
        if isinstance(node, ast.Name):
            assert node.id not in {"eval", "exec", "compile"}, f"uses {node.id}"
        elif isinstance(node, ast.Attribute):
            assert node.attr not in {"eval", "exec"}, f"uses {node.attr}"
        elif isinstance(node, ast.Import):
            assert all(alias.name != "ast" for alias in node.names), "imports ast"
        elif isinstance(node, ast.ImportFrom):
            assert node.module != "ast", "imports from ast"
