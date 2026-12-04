import { expect, test } from "vitest";

import { isBalanced } from "./a05.ts";

const TIME_LIMIT = 1.0;

test.each([
  // Closers with an empty stack.
  [")", false],
  ["]", false],
  ["a)b", false],
  ["())", false],
  // Counting alone is not enough: order matters.
  [")(", false],
  ["())(", false],
  ["][", false],
  // Mismatched types.
  ["(]", false],
  ["{)", false],
  ["[}", false],
  ["[(])", false],
  // Unclosed openers after a balanced prefix.
  ["()(", false],
  ["{[]", false],
  ["(((())", false],
  // Nested and sequential.
  ["{[()()]}", true],
  ["()[]{}", true],
  ["((()))", true],
  // No brackets at all, and characters that look like brackets but aren't.
  ["hello world", true],
  ["<(>)", true],
  ["<<", true],
  ["if (a < b) { x[i] = '>'; }", true],
])("edge case isBalanced(%j) is %s", (s, expected) => {
  expect(isBalanced(s)).toBe(expected);
});

test("deep nesting", () => {
  const depth = 100_000;
  expect(isBalanced("([{".repeat(depth) + "}])".repeat(depth))).toBe(true);
  expect(isBalanced("([{".repeat(depth) + "}])".repeat(depth - 1) + "})]")).toBe(false);
});

test("large input is fast", () => {
  // Repeatedly deleting "()" pairs from the string is O(n^2) on deep nesting.
  const depth = 250_000;
  const s = "(".repeat(depth) + "[x]" + ")".repeat(depth);
  const started = performance.now();
  const result = isBalanced(s);
  const elapsed = (performance.now() - started) / 1000;
  expect(result).toBe(true);
  expect(elapsed, `took ${elapsed.toFixed(3)}s - aim for one O(n) pass`).toBeLessThan(TIME_LIMIT);
});
