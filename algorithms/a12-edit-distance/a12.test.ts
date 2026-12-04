import { expect, test } from "vitest";

import { editDistance } from "./a12.ts";

const TIME_LIMIT = 2.0;

test.each([
  ["horse", "ros", 3],
  ["intention", "execution", 5],
  ["", "abc", 3],
  ["same", "same", 0],
  ["kitten", "sitting", 3],
])("editDistance(%j, %j) is %i", (a, b, expected) => {
  expect(editDistance(a, b)).toBe(expected);
});

test("large input is fast", () => {
  const started = performance.now();
  const result = editDistance("a".repeat(500), "b".repeat(500));
  const elapsed = (performance.now() - started) / 1000;
  expect(result).toBe(500);
  expect(elapsed, `took ${elapsed.toFixed(3)}s - use O(min(n, m)) memory and a tight loop`).toBeLessThan(TIME_LIMIT);
});
