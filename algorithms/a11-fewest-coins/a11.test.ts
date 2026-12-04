import { expect, test } from "vitest";

import { coinChange } from "./a11.ts";

const TIME_LIMIT = 1.0;

test.each([
  [[1, 2, 5], 11, 3],
  [[2], 3, -1],
  [[1], 0, 0],
  [[1, 3, 4], 6, 2],
  [[3, 7], 11, -1],
  [[186, 419, 83, 408], 6249, 20],
])("coinChange(%j, %d) is %d", (coins, amount, expected) => {
  expect(coinChange(coins, amount)).toBe(expected);
});

test("large amount is fast", () => {
  const started = performance.now();
  const result = coinChange([1, 5, 10, 25], 10_000);
  const elapsed = (performance.now() - started) / 1000;
  expect(result).toBe(400);
  expect(elapsed, `took ${elapsed.toFixed(3)}s - aim for O(amount x coins)`).toBeLessThan(TIME_LIMIT);
});
