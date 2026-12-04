/** C3 — Calculator: reference solution. */

/** Thrown for every malformed expression and every division by zero. */
export class CalcError extends Error {
  name = "CalcError";
}

/** Python's int is a bigint here and its float a number. */
type Value = bigint | number;

const NUMBER_CHARS = /[0-9.]/;

/** Splits expr into number and operator tokens, throwing CalcError on bad input. */
export function tokenize(expr: string): string[] {
  const tokens: string[] = [];
  let index = 0;

  while (index < expr.length) {
    const char = expr[index];

    if (/\s/.test(char)) {
      index++;
    } else if (NUMBER_CHARS.test(char)) {
      let end = index;
      while (end < expr.length && NUMBER_CHARS.test(expr[end])) {
        end++;
      }
      const number = expr.slice(index, end);
      if (number === "." || number.indexOf(".") !== number.lastIndexOf(".")) {
        throw new CalcError(`invalid number ${JSON.stringify(number)}`);
      }
      tokens.push(number);
      index = end;
    } else if (expr.startsWith("**", index)) {
      tokens.push("**");
      index += 2;
    } else if ("+-*/()".includes(char)) {
      tokens.push(char);
      index++;
    } else {
      throw new CalcError(`unexpected character ${JSON.stringify(char)}`);
    }
  }

  return tokens;
}

/** Evaluates expr with Python's arithmetic semantics, throwing CalcError on errors. */
export function evaluate(expr: string): Value {
  return new Parser(tokenize(expr)).parse();
}

/** Recursive descent, one method per precedence level. */
class Parser {
  private position = 0;
  private readonly tokens: string[];

  constructor(tokens: string[]) {
    this.tokens = tokens;
  }

  parse(): Value {
    if (this.tokens.length === 0) {
      throw new CalcError("empty expression");
    }
    const value = this.expression();
    if (this.peek() !== undefined) {
      throw new CalcError(`unexpected token ${JSON.stringify(this.peek())}`);
    }
    return value;
  }

  private peek(): string | undefined {
    return this.tokens[this.position];
  }

  private advance(): string | undefined {
    return this.tokens[this.position++];
  }

  private expression(): Value {
    let value = this.term();
    while (this.peek() === "+" || this.peek() === "-") {
      const operator = this.advance()!;
      value = apply(operator, value, this.term());
    }
    return value;
  }

  private term(): Value {
    let value = this.unary();
    while (this.peek() === "*" || this.peek() === "/") {
      const operator = this.advance()!;
      value = apply(operator, value, this.unary());
    }
    return value;
  }

  private unary(): Value {
    const token = this.peek();
    if (token === "+" || token === "-") {
      this.advance();
      const value = this.unary();
      // Unary + throws a TypeError on a bigint, so it is left out.
      return token === "-" ? -value : value;
    }
    return this.power();
  }

  private power(): Value {
    const base = this.primary();
    if (this.peek() === "**") {
      this.advance();
      // The exponent is a unary, so 2 ** -1 works and ** groups right to left.
      return apply("**", base, this.unary());
    }
    return base;
  }

  private primary(): Value {
    const token = this.advance();
    if (token === undefined) {
      throw new CalcError("unexpected end of expression");
    }
    if (token === "(") {
      const value = this.expression();
      if (this.advance() !== ")") {
        throw new CalcError("missing closing parenthesis");
      }
      return value;
    }
    if (!NUMBER_CHARS.test(token[0])) {
      throw new CalcError(`unexpected operator ${JSON.stringify(token)}`);
    }
    return token.includes(".") ? Number(token) : BigInt(token);
  }
}

/** Applies a binary operator: two ints give an int, except through / or a negative power, and anything else a float. */
function apply(operator: string, left: Value, right: Value): Value {
  if (typeof left === "bigint" && typeof right === "bigint" && operator !== "/" && !(operator === "**" && right < 0n)) {
    try {
      switch (operator) {
        case "+":
          return left + right;
        case "-":
          return left - right;
        case "*":
          return left * right;
        default:
          return left ** right;
      }
    } catch (error) {
      // BigInt throws a RangeError for a result past its maximum size.
      throw new CalcError(`result too large: ${(error as Error).message}`);
    }
  }

  const a = toFloat(left);
  const b = toFloat(right);
  switch (operator) {
    case "+":
      return a + b;
    case "-":
      return a - b;
    case "*":
      return a * b;
    case "/":
      if (b === 0) {
        throw new CalcError("division by zero");
      }
      return a / b;
    default:
      return power(a, b);
  }
}

/** Float power with Python's errors, where JavaScript would return Infinity or NaN. */
function power(base: number, exponent: number): number {
  if (base === 0 && exponent < 0) {
    throw new CalcError("zero to a negative power");
  }
  const result = base ** exponent;
  if (Number.isNaN(result) && !Number.isNaN(base) && !Number.isNaN(exponent)) {
    // A negative base to a fractional power: Python gives a complex number.
    throw new CalcError("complex result");
  }
  if (!Number.isFinite(result) && Number.isFinite(base) && Number.isFinite(exponent)) {
    throw new CalcError("result too large");
  }
  return result;
}

/** Converts an int to a float, as Python does in mixed arithmetic. */
function toFloat(value: Value): number {
  const result = Number(value);
  if (typeof value === "bigint" && !Number.isFinite(result)) {
    throw new CalcError("int too large to convert to float");
  }
  return result;
}
