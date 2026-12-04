import { expect, test } from "vitest";

import { maxProfit } from "./a03.ts";

test.each([
  [[7, 1, 5, 3, 6, 4], 5],
  [[7, 6, 4, 3, 1], 0],
  [[], 0],
  [[2, 4, 1], 2],
  [[3, 2, 6, 5, 0, 3], 4],
])("maxProfit(%j) is %s", (prices, expected) => {
  expect(maxProfit(prices)).toBe(expected);
});
