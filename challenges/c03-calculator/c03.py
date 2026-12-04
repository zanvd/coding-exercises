"""C3 — Calculator.

Tokenize arithmetic expressions and evaluate them with Python's precedence, without
using Python's own expression compiler. The tests reject the built-in eval and the ast
module here, so implement the parser by hand.
"""


class CalcError(Exception):
    """Raised for every malformed expression and every division by zero."""


def tokenize(expr: str) -> list[str]:
    """Split expr into number and operator tokens, raising CalcError on bad input."""
    raise NotImplementedError("implement tokenize")


def evaluate(expr: str) -> int | float:
    """Evaluate expr with Python's arithmetic semantics, raising CalcError on errors."""
    raise NotImplementedError("implement evaluate")
