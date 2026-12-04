import { expect, test } from "vitest";

import { mergeIntervals } from "./a06.ts";

test.each([
  [
    [[1, 3], [2, 6], [8, 10], [15, 18]],
    [[1, 6], [8, 10], [15, 18]],
  ],
  [[[1, 4], [4, 5]], [[1, 5]]],
  [
    [[5, 6], [1, 2]],
    [[1, 2], [5, 6]],
  ],
  [[], []],
  [[[1, 10], [2, 3], [4, 5]], [[1, 10]]],
])("mergeIntervals(%j) is %j", (intervals, expected) => {
  expect(mergeIntervals(intervals)).toEqual(expected);
});

test("does not mutate input", () => {
  const data = [[2, 3], [1, 2]];
  mergeIntervals(data);
  expect(data, "input was mutated").toEqual([[2, 3], [1, 2]]);
});
