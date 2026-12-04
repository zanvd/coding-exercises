import { expect, test } from "vitest";

import { type Grid, formatGrid, isValid, parse, solve } from "./c05.ts";

const TIME_LIMIT = 2.0;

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
const EASY_FORMATTED = [
  "5 3 . | . 7 . | . . .",
  "6 . . | 1 9 5 | . . .",
  ". 9 8 | . . . | . 6 .",
  "------+-------+------",
  "8 . . | . 6 . | . . 3",
  "4 . . | 8 . 3 | . . 1",
  "7 . . | . 2 . | . . 6",
  "------+-------+------",
  ". 6 . | . . . | 2 8 .",
  ". . . | 4 1 9 | . . 5",
  ". . . | . 8 . | . 7 9",
];
const HARD_PUZZLES: Record<string, string> = {
  hard: "8..........36......7..9.2...5...7.......457.....1...3...1....68..85...1..9....4..",
  "brute-force-trap": "..............3.85..1.2.......5.7.....4...1...9.......5......73..2.1........4...9",
  escargot: "1....7.9..3..2...8..96..5....53..9...1..8...26....4...3......1..4......7..7...3..",
  sparse: "4.....8.5.3..........7......2.....6.....8.4......1.......6.3.7.5..2.....1.4......",
  empty: ".".repeat(81),
};
// Valid, but cell (4, 4) has no legal digit: its row holds 1-3, its column 4-6 and its box 7-9. Filling cells in
// reading order only finds out after the first four rows.
const DEAD_CENTRE =
  "....4...." + "....5...." + "....6...." + "...7.9..." + "123......" + ".....8..." + ".".repeat(27);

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

function zeros(): Grid {
  return Array.from({ length: 9 }, () => new Array(9).fill(0));
}

test("parse ignores every kind of whitespace", () => {
  const expected = parse(EASY);
  expect(parse([...EASY].join(" "))).toEqual(expected);
  expect(parse(EASY.replaceAll("\n", "\t"))).toEqual(expected);
  expect(parse(EASY.replaceAll("\n", "\r\n"))).toEqual(expected);
});

test("parse mixes blank markers", () => {
  const expected = zeros();
  expected[8][8] = 9;
  expect(parse("0.".repeat(40) + "9")).toEqual(expected);
});

test.each([
  "1".repeat(80),
  "1".repeat(81) + "x",
  "-".repeat(81),
  "1".repeat(80) + "*",
  // Only the ASCII digits 1-9 are cell values.
  "٥" + ".".repeat(80),
  "５" + ".".repeat(80),
  EASY_FORMATTED.join("\n"), // the formatted output isn't valid input
])("parse(%j) throws", (bad) => {
  expect(() => parse(bad)).toThrow(Error);
});

test("parse rows are independent", () => {
  const grid = parse("0".repeat(81));
  grid[0][0] = 1;
  expect(grid[1][0], "rows share one array").toBe(0);
});

test("isValid at box boundaries", () => {
  const grid = zeros();
  grid[0][3] = 5; // top-middle box
  grid[3][0] = 5; // middle-left box
  expect(isValid(grid)).toBe(true);
  grid[8][8] = 9;
  grid[6][6] = 9; // same bottom-right box
  expect(isValid(grid)).toBe(false);
});

test("isValid accepts a full solution and does not mutate it", () => {
  const solution = solve(parse(EASY))!;
  const before = structuredClone(solution);
  expect(isValid(solution)).toBe(true);
  expect(solution).toEqual(before);
});

test.each([
  "5" + ".".repeat(26) + "5" + ".".repeat(53), // column
  "5" + ".".repeat(9) + "5" + ".".repeat(70), // box
])("solve rejects invalid givens %#", (puzzle) => {
  expect(solve(parse(puzzle))).toBeNull();
});

test("solve returns a new grid for a solved puzzle", () => {
  const solved = solve(parse(EASY))!;
  const result = solve(solved)!;
  expect(result).toEqual(solved);
  expect(result).not.toBe(solved);
  for (const [i, row] of result.entries()) {
    expect(row).not.toBe(solved[i]);
  }
  result[0][0] = 0;
  expect(solved[0][0]).not.toBe(0);
});

test("solve one blank", () => {
  const puzzle = solve(parse(EASY))!;
  puzzle[4][4] = 0;
  checkSolution(puzzle, solve(puzzle));
});

test("solve does not mutate on failure", () => {
  const puzzle = parse(DEAD_CENTRE);
  const before = structuredClone(puzzle);
  expect(solve(puzzle)).toBeNull();
  expect(puzzle).toEqual(before);
});

test("formatGrid full output", () => {
  const text = formatGrid(parse(EASY));
  expect(text.split("\n")).toEqual(EASY_FORMATTED);
  expect(text.split("\n").every((line) => line === line.trimEnd())).toBe(true);
});

test("formatGrid of a solution does not mutate it", () => {
  const solution = solve(parse(EASY))!;
  const before = structuredClone(solution);
  const lines = formatGrid(solution).split("\n");
  expect(solution).toEqual(before);
  expect(lines[0]).toBe("5 3 4 | 6 7 8 | 9 1 2");
  expect(lines.join("")).not.toContain(".");
});

test.each(Object.keys(HARD_PUZZLES))("hard puzzle %s is fast", (name) => {
  const puzzle = parse(HARD_PUZZLES[name]);
  const started = performance.now();
  const solution = solve(puzzle);
  const elapsed = (performance.now() - started) / 1000;
  checkSolution(puzzle, solution);
  expect(elapsed, `took ${elapsed.toFixed(1)}s - prune the search`).toBeLessThan(TIME_LIMIT);
});

test("a dead cell is found fast", () => {
  const puzzle = parse(DEAD_CENTRE);
  const started = performance.now();
  const result = solve(puzzle);
  const elapsed = (performance.now() - started) / 1000;
  expect(result).toBeNull();
  expect(elapsed, `took ${elapsed.toFixed(1)}s - fill the most constrained cell first`).toBeLessThan(TIME_LIMIT);
});
