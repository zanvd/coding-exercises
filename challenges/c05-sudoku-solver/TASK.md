---
id: c05
title: Sudoku solver
skills: [search, backtracking, constraint-propagation, performance]
est_time: "2-3 h"
---

# C5 — Sudoku solver

**Skills:** search, backtracking, constraint propagation, performance
**Est. time:** 2–3 h

## Task

Build a parser, validator, solver and formatter for 9 × 9 Sudoku puzzles.

## Contract

| Language | File | Public API |
| --- | --- | --- |
| Python | `c05.py` | `Grid`, `parse(puzzle: str) -> Grid`, `is_valid(grid: Grid) -> bool`, `solve(grid: Grid) -> Grid \| None`, `format_grid(grid: Grid) -> str` |
| Go | `c05.go` | `Grid` (`[9][9]int`), `Parse(puzzle string) (Grid, error)`, `IsValid(grid Grid) bool`, `Solve(grid Grid) (Grid, bool)`, `FormatGrid(grid Grid) string` |
| PHP | `C05.php` | `C05::parse(string $puzzle): array`, `C05::isValid(array $grid): bool`, `C05::solve(array $grid): ?array`, `C05::formatGrid(array $grid): string` |
| TypeScript | `c05.ts` | `Grid`, `parse(puzzle: string): Grid`, `isValid(grid: Grid): boolean`, `solve(grid: Grid): Grid \| null`, `formatGrid(grid: Grid): string` |

Rules and examples use the Python names; the Contract table gives each language's own.
`None` stands for the language's null, and `ValueError` for the language's invalid-input
error (Go returns an `error`, PHP throws `InvalidArgumentException`, TypeScript an
`Error`).

- Go: `Grid` is an array, so it is copied when passed and compared with `==`, and `Solve`
  reports no solution with `false`.
- PHP and TypeScript: a grid is a list of nine lists of nine ints.

In Python:

```python
Grid = list[list[int]]
```

## Rules and edge cases

1. `parse(puzzle)` accepts 81 cells, using digits `1`–`9` and `0` or `.` for blanks, and
   ignores all whitespace. It returns a 9 × 9 grid of ints, with `0` for blanks.
   Any other character, including other Unicode digits, raises `ValueError`, as does a
   cell count other than 81.
2. `is_valid(grid)` returns false if any row, column or 3 × 3 box repeats a digit.
   Blanks are ignored. It does not require the grid to be completely filled.
3. `solve(grid)` returns a *new* solved grid and never modifies its input. It returns
   `None` for an invalid or unsolvable puzzle.
4. `solve` must finish the `BRUTE_FORCE_TRAP` puzzle in under 10 seconds. That puzzle was
   designed to defeat cell-by-cell backtracking, which ran for over 4 minutes without
   finishing. Track used digits and fill the most constrained empty cell first.
5. A solved grid has each digit exactly once in every row, column and 3 × 3 box, and
   keeps every given digit in place.
6. `format_grid(grid)` renders the grid as follows:
   - blanks become `.`
   - one space between cells
   - `|` between the three-cell boxes in a row, surrounded by spaces
   - `------+-------+------` between bands of three boxes

## Examples

```python
EASY = """
53..7....
6..195...
.98....6.
8...6...3
4..8.3..1
7...2...6
.6....28.
...419..5
....8..79
"""
```

| Call | Result |
| --- | --- |
| `parse(EASY)[0]` | `[5, 3, 0, 0, 7, 0, 0, 0, 0]` |
| `parse("0" * 81)` | a 9 × 9 grid of zeros |
| `parse("123")`, `parse("x" * 81)`, `parse("1" * 82)` | raise `ValueError` |
| `is_valid(parse(EASY))` | true |
| `is_valid` on a row/column/box with two 5s | false |
| `solve(parse(EASY))[0]` | `[5, 3, 4, 6, 7, 8, 9, 1, 2]` |
| `format_grid(parse(EASY)).splitlines()[0]` | `"5 3 . \| . 7 . \| . . ."` |
| `format_grid(parse(EASY)).splitlines()[3]` | `"------+-------+------"` |

The formatted grid has 11 lines: nine rows and two separators.

The examples come from the course's test block and are illustrative, not the full test
set. The hidden suite in `suite/` checks more. The test file also solves `HARD` and the
`BRUTE_FORCE_TRAP`, and checks an unsolvable puzzle and a duplicate-digit puzzle.

## Stretch goals

These have no tests.

- Count solutions and report whether a puzzle has exactly one.
- Generate new puzzles that have a unique solution.
- Add constraint propagation and measure the speed-up on `BRUTE_FORCE_TRAP`.
