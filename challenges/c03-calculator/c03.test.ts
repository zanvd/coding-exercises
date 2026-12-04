import { readFileSync } from "node:fs";
import { expect, test } from "vitest";

import { CalcError, evaluate, tokenize } from "./c03.ts";

test("tokenize", () => {
  expect(tokenize("3.5*(2 - -1)")).toEqual(["3.5", "*", "(", "2", "-", "-", "1", ")"]);
  expect(tokenize("2**3")).toEqual(["2", "**", "3"]);
  expect(tokenize("2 * * 3")).toEqual(["2", "*", "*", "3"]);
  expect(() => tokenize("2 + x")).toThrow(CalcError);
});

// What Python gives, with an int as a bigint and a float as a number: 6 / 3 is 2.0, but 2 * 3 is 6.
test.each<[string, bigint | number]>([
  ["1 + 2 * 3", 7n],
  ["(1 + 2) * 3", 9n],
  ["10 / 4", 2.5],
  ["2 ** 3 ** 2", 512n],
  ["-2 ** 2", -4n],
  ["(-2) ** 2", 4n],
  ["2 * -3", -6n],
  ["--3", 3n],
  ["1 - 2 - 3", -4n],
  ["100 / 10 / 5", 2.0],
  ["3.5 * (2 - -1)", 10.5],
  ["  42 ", 42n],
  ["2 ** -1", 0.5],
  ["((((7))))", 7n],
  ["8 / (3 - 1) ** 2 + 0.25", 2.25],
])("evaluate(%j) is %s", (expr, expected) => {
  expect(evaluate(expr)).toBe(expected);
});

test.each([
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
])("evaluate(%j) throws CalcError", (expr) => {
  expect(() => evaluate(expr)).toThrow(CalcError);
});

test("no eval used", () => {
  const source = readFileSync(new URL("./c03.ts", import.meta.url), "utf8");
  expect(source.replaceAll("evaluate(", "")).not.toContain("eval(");
  expect(source).not.toContain("Function(");
});
