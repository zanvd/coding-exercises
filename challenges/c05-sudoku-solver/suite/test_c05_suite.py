"""Suite tests for C5 — Sudoku solver (challenges/c05-sudoku-solver)."""

import copy
import time

import pytest

from c05 import format_grid, is_valid, parse, solve

TIME_LIMIT = 2.0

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
EASY_FORMATTED = [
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
]
HARD_PUZZLES = {
    "hard": "8..........36......7..9.2...5...7.......457.....1...3...1....68..85...1..9....4..",
    "brute-force-trap": (
        "..............3.85..1.2.......5.7.....4...1...9.......5......73..2.1........4...9"
    ),
    "escargot": "1....7.9..3..2...8..96..5....53..9...1..8...26....4...3......1..4......7..7...3..",
    "sparse": "4.....8.5.3..........7......2.....6.....8.4......1.......6.3.7.5..2.....1.4......",
    "empty": "." * 81,
}
# Valid, but cell (4, 4) has no legal digit: its row holds 1-3, its column 4-6 and
# its box 7-9. Filling cells in reading order only finds out after the first four rows.
DEAD_CENTRE = (
    "....4...." "....5...." "....6...." "...7.9..." "123......" ".....8..." + "." * 27
)


def check_solution(puzzle, solution):
    assert solution is not None
    assert all(sorted(row) == list(range(1, 10)) for row in solution)
    assert is_valid(solution)
    for r in range(9):
        for c in range(9):
            if puzzle[r][c]:
                assert solution[r][c] == puzzle[r][c], "a given digit was changed"


def test_parse_ignores_every_kind_of_whitespace():
    expected = parse(EASY)
    assert parse(" ".join(EASY)) == expected
    assert parse(EASY.replace("\n", "\t")) == expected
    assert parse(EASY.replace("\n", "\r\n")) == expected


def test_parse_mixes_blank_markers():
    assert parse("0." * 40 + "9") == [[0] * 9] * 8 + [[0] * 8 + [9]]


@pytest.mark.parametrize(
    "bad",
    [
        "1" * 80,
        "1" * 81 + "x",
        "-" * 81,
        "1" * 80 + "*",
        # Only the ASCII digits 1-9 are cell values.
        "٥" + "." * 80,
        "５" + "." * 80,
        "\n".join(EASY_FORMATTED),  # the formatted output isn't valid input
    ],
)
def test_parse_rejects(bad):
    with pytest.raises(ValueError):
        parse(bad)


def test_parse_rows_are_independent():
    grid = parse("0" * 81)
    grid[0][0] = 1
    assert grid[1][0] == 0, "rows share one list"


def test_is_valid_box_boundaries():
    grid = parse("0" * 81)
    grid[0][3] = 5  # top-middle box
    grid[3][0] = 5  # middle-left box
    assert is_valid(grid) is True
    grid[8][8] = 9
    grid[6][6] = 9  # same bottom-right box
    assert is_valid(grid) is False


def test_is_valid_accepts_a_full_solution_and_does_not_mutate():
    solution = solve(parse(EASY))
    before = copy.deepcopy(solution)
    assert is_valid(solution) is True
    assert solution == before


@pytest.mark.parametrize(
    "puzzle",
    [
        "5" + "." * 26 + "5" + "." * 53,  # column
        "5" + "." * 9 + "5" + "." * 70,  # box
    ],
)
def test_solve_rejects_invalid_givens(puzzle):
    assert solve(parse(puzzle)) is None


def test_solve_returns_a_new_grid_for_a_solved_puzzle():
    solved = solve(parse(EASY))
    result = solve(solved)
    assert result == solved
    assert result is not solved
    assert all(new is not old for new, old in zip(result, solved))
    result[0][0] = 0
    assert solved[0][0] != 0


def test_solve_one_blank():
    puzzle = solve(parse(EASY))
    puzzle[4][4] = 0
    check_solution(puzzle, solve(puzzle))


def test_solve_does_not_mutate_on_failure():
    puzzle = parse(DEAD_CENTRE)
    before = copy.deepcopy(puzzle)
    assert solve(puzzle) is None
    assert puzzle == before


def test_format_grid_full_output():
    text = format_grid(parse(EASY))
    assert text.splitlines() == EASY_FORMATTED
    assert all(line == line.rstrip() for line in text.splitlines())


def test_format_grid_of_a_solution_and_does_not_mutate():
    solution = solve(parse(EASY))
    before = copy.deepcopy(solution)
    lines = format_grid(solution).splitlines()
    assert solution == before
    assert lines[0] == "5 3 4 | 6 7 8 | 9 1 2"
    assert "." not in "".join(lines)


@pytest.mark.parametrize("name", HARD_PUZZLES)
def test_hard_puzzles_are_fast(name):
    puzzle = parse(HARD_PUZZLES[name])
    started = time.perf_counter()
    solution = solve(puzzle)
    elapsed = time.perf_counter() - started
    check_solution(puzzle, solution)
    assert elapsed < TIME_LIMIT, f"took {elapsed:.1f}s - prune the search"


def test_dead_cell_is_found_fast():
    puzzle = parse(DEAD_CENTRE)
    started = time.perf_counter()
    result = solve(puzzle)
    elapsed = time.perf_counter() - started
    assert result is None
    assert elapsed < TIME_LIMIT, f"took {elapsed:.1f}s - fill the most constrained cell first"
