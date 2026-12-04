/**
 * C3 — Calculator.
 *
 * Tokenize arithmetic expressions and evaluate them with Python's arithmetic semantics, without using JavaScript's own
 * parser. A test rejects eval and the Function constructor here, so implement the parser by hand.
 *
 * Python has separate int and float types; here an int is a bigint and a float is a number. So 4 / 2 is the number 2
 * (Python's 2.0), while 2 * 2 is the bigint 4n (Python's 4).
 */

/** Thrown for every malformed expression and every division by zero. */
export class CalcError extends Error {
  name = "CalcError";
}

/** Splits expr into number and operator tokens, throwing CalcError on bad input. */
export function tokenize(expr: string): string[] {
  throw new Error("implement tokenize");
}

/** Evaluates expr with Python's arithmetic semantics, throwing CalcError on errors. */
export function evaluate(expr: string): bigint | number {
  throw new Error("implement evaluate");
}
