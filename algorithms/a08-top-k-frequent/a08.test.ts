import { expect, test } from "vitest";

import { topKFrequent } from "./a08.ts";

test.each([
  [[1, 1, 1, 2, 2, 3], 2, [1, 2]],
  [[4, 4, 5, 5, 6], 2, [4, 5]],
  [[7], 1, [7]],
  [[3, 1, 2, 2, 3, 1], 3, [1, 2, 3]],
  [[5, 5, 4, 4, 4, 6], 1, [4]],
])("topKFrequent(%j, %d) is %j", (nums, k, expected) => {
  expect(topKFrequent(nums, k)).toEqual(expected);
});
