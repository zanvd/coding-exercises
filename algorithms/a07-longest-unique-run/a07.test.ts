import { expect, test } from "vitest";

import { longestUniqueSubstring } from "./a07.ts";

const TIME_LIMIT = 1.0;

test.each([
  ["abcabcbb", 3],
  ["bbbbb", 1],
  ["pwwkew", 3],
  ["", 0],
  ["abba", 2],
  ["dvdf", 3],
])("longestUniqueSubstring(%j) is %d", (s, expected) => {
  expect(longestUniqueSubstring(s)).toBe(expected);
});

test("large input is fast", () => {
  const s = Array.from({ length: 20_000 }, (_, i) => String.fromCodePoint(i)).join("").repeat(2);
  const started = performance.now();
  const result = longestUniqueSubstring(s);
  const elapsed = (performance.now() - started) / 1000;
  expect(result).toBe(20_000);
  expect(elapsed, `took ${elapsed.toFixed(3)}s - aim for O(n)`).toBeLessThan(TIME_LIMIT);
});
