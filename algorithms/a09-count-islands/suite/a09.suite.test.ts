import { expect, test } from "vitest";

import { numIslands } from "./a09.ts";

const TIME_LIMIT = 1.0;

/** One island that winds through every row, as long as a path can be. */
function snake(size: number): string[] {
  return Array.from({ length: size }, (_, row) => {
    if (row % 2 === 0) {
      return "1".repeat(size);
    }
    return row % 4 === 1 ? "0".repeat(size - 1) + "1" : "1" + "0".repeat(size - 1);
  });
}

function checkerboard(size: number): string[] {
  const even = "10".repeat(size).slice(0, size);
  const odd = "01".repeat(size).slice(0, size);
  return Array.from({ length: size }, (_, row) => (row % 2 === 0 ? even : odd));
}

test.each([
  [["0"], 0],
  [["000", "000"], 0],
  [["10101"], 3],
  [["1", "0", "1"], 2],
  [["111"], 1],
  [["1", "1", "1"], 1],
  // Edges don't wrap around to the other side.
  [["1001"], 2],
  [["1", "0", "0", "1"], 2],
  // Diagonal neighbours are separate islands.
  [["10", "01"], 2],
  [["01", "10"], 2],
  // Non-square grids, in both orientations.
  [["11", "00", "11", "00", "01"], 3],
  [["10001", "11011"], 2],
  // Water inside an island doesn't split it.
  [["111", "101", "111"], 1],
  [["11111", "10001", "10101", "10001", "11111"], 2],
])("edge case numIslands(%j) is %d", (grid, expected) => {
  expect(numIslands(grid)).toBe(expected);
});

test("does not mutate input", () => {
  const grid = ["11000", "11000", "00100", "00011"];
  numIslands(grid);
  expect(grid, "input was mutated").toEqual(["11000", "11000", "00100", "00011"]);
});

test("long snake is one island", () => {
  expect(numIslands(snake(300))).toBe(1);
});

test("checkerboard has no connections", () => {
  expect(numIslands(checkerboard(300))).toBe(45_000);
});

test.each([
  ["snake", snake(300), 1],
  ["checkerboard", checkerboard(300), 45_000],
  ["full", Array(300).fill("1".repeat(300)), 1],
])("large grid is fast: %s", (_name, grid, expected) => {
  const started = performance.now();
  const result = numIslands(grid);
  const elapsed = (performance.now() - started) / 1000;
  expect(result).toBe(expected);
  expect(elapsed, `took ${elapsed.toFixed(3)}s - visit each cell once`).toBeLessThan(TIME_LIMIT);
});
