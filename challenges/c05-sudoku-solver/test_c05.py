"""Tests for C5 — Sudoku solver (challenges/c05-sudoku-solver)."""

import time

import pytest

from c05 import format_grid, is_valid, parse, solve

TIME_LIMIT = 10.0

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
HARD = "8..........36......7..9.2...5...7.......457.....1...3...1....68..85...1..9....4.."
BRUTE_FORCE_TRAP = (
    "..............3.85..1.2.......5.7.....4...1...9.......5......73..2.1........4...9"
)
NO_SOLUTION = (
    "12345678." + "........9" + "." * 63
)  # cell (0, 8) has no legal digit
DUPLICATE = "55" + "." * 79


def check_solution(puzzle, solution):
    assert all(sorted(row) == list(range(1, 10)) for row in solution)
    assert is_valid(solution)
    for r in range(9):
        for c in range(9):
            if puzzle[r][c]:
                assert solution[r][c] == puzzle[r][c], "a given digit was changed"


def test_parse():
    grid = parse(EASY)
    assert len(grid) == 9 and all(len(row) == 9 for row in grid)
    assert grid[0] == [5, 3, 0, 0, 7, 0, 0, 0, 0]
    assert parse("0" * 81) == [[0] * 9 for _ in range(9)]
    for bad in ["123", "x" * 81, "1" * 82]:
        with pytest.raises(ValueError):
            parse(bad)


def test_is_valid():
    assert is_valid(parse(EASY))
    assert not is_valid(parse(DUPLICATE))  # two 5s in row 0
    assert not is_valid(parse("5" + "." * 26 + "5" + "." * 53))  # two 5s in column 0
    assert not is_valid(parse("5" + "." * 9 + "5" + "." * 70))  # two 5s in the top-left box


def test_solve_easy_and_does_not_mutate():
    puzzle = parse(EASY)
    before = [row[:] for row in puzzle]
    solution = solve(puzzle)
    assert puzzle == before, "solve() must not modify its input"
    check_solution(puzzle, solution)
    assert solution[0] == [5, 3, 4, 6, 7, 8, 9, 1, 2]


def test_solve_hard():
    puzzle = parse(HARD)
    check_solution(puzzle, solve(puzzle))


def test_solve_brute_force_trap_quickly():
    puzzle = parse(BRUTE_FORCE_TRAP)
    started = time.perf_counter()
    solution = solve(puzzle)
    elapsed = time.perf_counter() - started
    check_solution(puzzle, solution)
    assert elapsed < TIME_LIMIT, f"took {elapsed:.1f}s - prune the search"


def test_unsolvable_and_invalid():
    assert solve(parse(NO_SOLUTION)) is None
    assert solve(parse(DUPLICATE)) is None


def test_format_grid():
    lines = format_grid(parse(EASY)).splitlines()
    assert len(lines) == 11
    assert lines[0] == "5 3 . | . 7 . | . . ."
    assert lines[3] == "------+-------+------"
    assert lines[4] == "8 . . | . 6 . | . . 3"
