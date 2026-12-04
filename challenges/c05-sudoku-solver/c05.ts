/**
 * C5 — Sudoku solver.
 *
 * Parse, validate, solve and format 9 × 9 Sudoku puzzles.
 */

/** Nine rows of nine digits, 0 for a blank. */
export type Grid = number[][];

/** Parses 81 cells (1-9, 0 or . for blanks) into a 9 × 9 grid, throwing an Error on bad input. */
export function parse(puzzle: string): Grid {
  throw new Error("implement parse");
}

/** Returns false if any row, column or 3 × 3 box repeats a digit. */
export function isValid(grid: Grid): boolean {
  throw new Error("implement isValid");
}

/** Returns a new solved grid, or null if the puzzle is invalid or unsolvable. */
export function solve(grid: Grid): Grid | null {
  throw new Error("implement solve");
}

/** Renders a grid with dots for blanks, box bars and band separators. */
export function formatGrid(grid: Grid): string {
  throw new Error("implement formatGrid");
}
