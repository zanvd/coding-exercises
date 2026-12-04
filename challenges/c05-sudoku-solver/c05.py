"""C5 — Sudoku solver.

Parse, validate, solve and format 9 × 9 Sudoku puzzles.
"""

Grid = list[list[int]]


def parse(puzzle: str) -> Grid:
    """Parse 81 cells (1-9, 0 or . for blanks) into a 9 × 9 grid of ints."""
    raise NotImplementedError("implement parse")


def is_valid(grid: Grid) -> bool:
    """Return False if any row, column or 3 × 3 box repeats a digit."""
    raise NotImplementedError("implement is_valid")


def solve(grid: Grid) -> Grid | None:
    """Return a new solved grid, or None if the puzzle is invalid or unsolvable."""
    raise NotImplementedError("implement solve")


def format_grid(grid: Grid) -> str:
    """Render a grid with dots for blanks, box bars and band separators."""
    raise NotImplementedError("implement format_grid")
