import { expect, test } from "vitest";

import { twoSum } from "./a02.ts";

const TIME_LIMIT = 1.0;

test.each([
  [[2, 7, 11, 15], 9, [0, 1]],
  [[3, 2, 4], 6, [1, 2]],
  [[3, 3], 6, [0, 1]],
  [[-1, -2, -3, -4, -5], -8, [2, 4]],
])("twoSum(%j, %j) is %j", (nums, target, expected) => {
  expect(twoSum(nums, target)).toEqual(expected);
});

test("large input is fast", () => {
  const nums = Array.from({ length: 100_000 }, (_, i) => i);
  const started = performance.now();
  const result = twoSum(nums, 199_997);
  const elapsed = (performance.now() - started) / 1000;
  expect(result).toEqual([99_998, 99_999]);
  expect(elapsed, `took ${elapsed.toFixed(3)}s - aim for O(n)`).toBeLessThan(TIME_LIMIT);
});
