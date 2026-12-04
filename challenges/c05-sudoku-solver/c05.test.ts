import { expect, test } from "vitest";

import { type Grid, formatGrid, isValid, parse, solve } from "./c05.ts";

const TIME_LIMIT = 10.0;

const EASY = `
53..7....
6..195...
.98....6.
8...6...3
4..8.3..1
7...2...6
.6....28.
...419..5
....8..79
`;
const HARD = "8..........36......7..9.2...5...7.......457.....1...3...1....68..85...1..9....4..";
const BRUTE_FORCE_TRAP = "..............3.85..1.2.......5.7.....4...1...9.......5......73..2.1........4...9";
const NO_SOLUTION = "12345678." + "........9" + ".".repeat(63); // cell (0, 8) has no legal digit
const DUPLICATE = "55" + ".".repeat(79);

function checkSolution(puzzle: Grid, solution: Grid | null): void {
  expect(solution).not.toBeNull();
  for (const row of solution!) {
    expect([...row].sort((a, b) => a - b)).toEqual([1, 2, 3, 4, 5, 6, 7, 8, 9]);
  }
  expect(isValid(solution!)).toBe(true);
  for (let r = 0; r < 9; r++) {
    for (let c = 0; c < 9; c++) {
      if (puzzle[r][c]) {
        expect(solution![r][c], "a given digit was changed").toBe(puzzle[r][c]);
      }
    }
  }
}

test("parse", () => {
  const grid = parse(EASY);
  expect(grid).toHaveLength(9);
  expect(grid.every((row) => row.length === 9)).toBe(true);
  expect(grid[0]).toEqual([5, 3, 0, 0, 7, 0, 0, 0, 0]);
  expect(parse("0".repeat(81))).toEqual(Array.from({ length: 9 }, () => new Array(9).fill(0)));
  for (const bad of ["123", "x".repeat(81), "1".repeat(82)]) {
    expect(() => parse(bad), bad).toThrow();
  }
});

test("isValid", () => {
  expect(isValid(parse(EASY))).toBe(true);
  expect(isValid(parse(DUPLICATE))).toBe(false); // two 5s in row 0
  expect(isValid(parse("5" + ".".repeat(26) + "5" + ".".repeat(53)))).toBe(false); // two 5s in column 0
  expect(isValid(parse("5" + ".".repeat(9) + "5" + ".".repeat(70)))).toBe(false); // two 5s in the top-left box
});

test("solve EASY without mutating it", () => {
  const puzzle = parse(EASY);
  const before = structuredClone(puzzle);
  const solution = solve(puzzle);
  expect(puzzle, "solve() must not modify its input").toEqual(before);
  checkSolution(puzzle, solution);
  expect(solution![0]).toEqual([5, 3, 4, 6, 7, 8, 9, 1, 2]);
});

test("solve HARD", () => {
  const puzzle = parse(HARD);
  checkSolution(puzzle, solve(puzzle));
});

test("solve BRUTE_FORCE_TRAP quickly", () => {
  const puzzle = parse(BRUTE_FORCE_TRAP);
  const started = performance.now();
  const solution = solve(puzzle);
  const elapsed = (performance.now() - started) / 1000;
  checkSolution(puzzle, solution);
  expect(elapsed, `took ${elapsed.toFixed(1)}s - prune the search`).toBeLessThan(TIME_LIMIT);
});

test("unsolvable and invalid puzzles", () => {
  expect(solve(parse(NO_SOLUTION))).toBeNull();
  expect(solve(parse(DUPLICATE))).toBeNull();
});

test("formatGrid", () => {
  const lines = formatGrid(parse(EASY)).split("\n");
  expect(lines).toHaveLength(11);
  expect(lines[0]).toBe("5 3 . | . 7 . | . . .");
  expect(lines[3]).toBe("------+-------+------");
  expect(lines[4]).toBe("8 . . | . 6 . | . . 3");
});
