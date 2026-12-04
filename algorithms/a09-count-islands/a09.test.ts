import { expect, test } from "vitest";

import { numIslands } from "./a09.ts";

test.each([
  [["11000", "11000", "00100", "00011"], 3],
  [["11110", "11010", "11000", "00000"], 1],
  [[], 0],
  [["1"], 1],
  [["101", "010", "101"], 5],
])("numIslands(%j) is %d", (grid, expected) => {
  expect(numIslands(grid)).toBe(expected);
});

test("a full 300 x 300 grid is one island", () => {
  expect(numIslands(Array(300).fill("1".repeat(300)))).toBe(1);
});
