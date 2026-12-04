import { expect, test } from "vitest";

import { firstOccurrence } from "./a04.ts";

const TIME_LIMIT = 1.0;

test.each([
  [[1, 2, 2, 2, 3], 2, 1],
  [[1, 2, 3], 4, -1],
  [[], 1, -1],
  [[5, 5, 5], 5, 0],
  [[1, 3, 5, 7], 0, -1],
])("firstOccurrence(%j, %j) is %s", (nums, target, expected) => {
  expect(firstOccurrence(nums, target)).toBe(expected);
});

test("large input is fast", () => {
  const big = [...new Array<number>(1_000_000).fill(0), ...new Array<number>(1_000_000).fill(1)];
  const started = performance.now();
  for (let i = 0; i < 1000; i++) {
    expect(firstOccurrence(big, 1)).toBe(1_000_000);
  }
  const elapsed = (performance.now() - started) / 1000;
  expect(elapsed, `took ${elapsed.toFixed(3)}s - aim for O(log n)`).toBeLessThan(TIME_LIMIT);
});
