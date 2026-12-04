"""C3 — Calculator: reference solution."""


_NUMBER_CHARS = set("0123456789.")


class CalcError(Exception):
    """Raised for every malformed expression and every division by zero."""


def tokenize(expr: str) -> list[str]:
    """Split expr into number and operator tokens, raising CalcError on bad input."""
    tokens: list[str] = []
    index = 0
    length = len(expr)

    while index < length:
        char = expr[index]

        if char.isspace():
            index += 1
            continue

        if char in _NUMBER_CHARS:
            end = index
            while end < length and expr[end] in _NUMBER_CHARS:
                end += 1
            number = expr[index:end]
            if number == "." or number.count(".") > 1:
                raise CalcError(f"invalid number {number!r}")
            tokens.append(number)
            index = end
            continue

        if char == "*" and index + 1 < length and expr[index + 1] == "*":
            tokens.append("**")
            index += 2
            continue

        if char in "+-*/()":
            tokens.append(char)
            index += 1
            continue

        raise CalcError(f"unexpected character {char!r}")

    return tokens


def _apply(operator: str, left, right):
    try:
        if operator == "+":
            return left + right
        if operator == "-":
            return left - right
        if operator == "*":
            return left * right
        if operator == "/":
            return left / right
        result = left**right
    except (OverflowError, ZeroDivisionError) as exc:
        raise CalcError(str(exc)) from exc
    if isinstance(result, complex):  # a negative base to a fractional power
        raise CalcError("result is not a real number")
    return result


class _Parser:
    def __init__(self, tokens: list[str]) -> None:
        self.tokens = tokens
        self.position = 0

    def peek(self) -> str | None:
        if self.position < len(self.tokens):
            return self.tokens[self.position]
        return None

    def advance(self) -> str | None:
        token = self.peek()
        self.position += 1
        return token

    def parse(self):
        if not self.tokens:
            raise CalcError("empty expression")
        value = self.expression()
        if self.peek() is not None:
            raise CalcError(f"unexpected token {self.peek()!r}")
        return value

    def expression(self):
        value = self.term()
        while self.peek() in ("+", "-"):
            operator = self.advance()
            value = _apply(operator, value, self.term())
        return value

    def term(self):
        value = self.unary()
        while self.peek() in ("*", "/"):
            operator = self.advance()
            value = _apply(operator, value, self.unary())
        return value

    def unary(self):
        token = self.peek()
        if token in ("+", "-"):
            self.advance()
            value = self.unary()
            return -value if token == "-" else +value
        return self.power()

    def power(self):
        value = self.primary()
        if self.peek() == "**":
            self.advance()
            value = _apply("**", value, self.unary())
        return value

    def primary(self):
        token = self.advance()
        if token is None:
            raise CalcError("unexpected end of expression")
        if token == "(":
            value = self.expression()
            if self.advance() != ")":
                raise CalcError("missing closing parenthesis")
            return value
        if token in {"+", "-", "*", "/", "**", ")"}:
            raise CalcError(f"unexpected operator {token!r}")
        try:
            return float(token) if "." in token else int(token)
        except ValueError as exc:
            raise CalcError(f"invalid number {token!r}") from exc


def evaluate(expr: str) -> int | float:
    """Evaluate expr with Python's arithmetic semantics, raising CalcError on errors."""
    return _Parser(tokenize(expr)).parse()
