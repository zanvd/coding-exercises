"""C5 — Sudoku solver: reference solution."""

import re

Grid = list[list[int]]

_FULL = (1 << 10) - 2  # bits 1..9
_BLANKS = set("0.")


def parse(puzzle: str) -> Grid:
    """Parse 81 cells (1-9, 0 or . for blanks) into a 9 × 9 grid of ints."""
    compact = re.sub(r"\s+", "", puzzle)
    if len(compact) != 81:
        raise ValueError(f"expected 81 cells, got {len(compact)}")

    cells: list[int] = []
    for char in compact:
        if char in _BLANKS:
            cells.append(0)
        elif char in "123456789":
            cells.append(int(char))
        else:
            raise ValueError(f"invalid cell {char!r}")

    return [cells[row * 9 : (row + 1) * 9] for row in range(9)]


def is_valid(grid: Grid) -> bool:
    """Return False if any row, column or 3 × 3 box repeats a digit."""
    for row in grid:
        digits = [value for value in row if value]
        if len(digits) != len(set(digits)):
            return False

    for col in range(9):
        digits = [grid[row][col] for row in range(9) if grid[row][col]]
        if len(digits) != len(set(digits)):
            return False

    for box_row in range(0, 9, 3):
        for box_col in range(0, 9, 3):
            digits = [
                grid[r][c]
                for r in range(box_row, box_row + 3)
                for c in range(box_col, box_col + 3)
                if grid[r][c]
            ]
            if len(digits) != len(set(digits)):
                return False

    return True


def solve(grid: Grid) -> Grid | None:
    """Return a new solved grid, or None if the puzzle is invalid or unsolvable."""
    board = [row[:] for row in grid]
    if not is_valid(board):
        return None

    rows = [0] * 9
    cols = [0] * 9
    boxes = [0] * 9
    empties: list[tuple[int, int]] = []

    for row in range(9):
        for col in range(9):
            value = board[row][col]
            box = (row // 3) * 3 + col // 3
            if value:
                bit = 1 << value
                rows[row] |= bit
                cols[col] |= bit
                boxes[box] |= bit
            else:
                empties.append((row, col))

    def candidates(row: int, col: int) -> int:
        box = (row // 3) * 3 + col // 3
        return _FULL & ~(rows[row] | cols[col] | boxes[box])

    def backtrack() -> bool:
        best: tuple[int, int] | None = None
        best_mask = 0
        best_count = 10

        for row, col in empties:
            if board[row][col]:
                continue
            mask = candidates(row, col)
            count = mask.bit_count()
            if count == 0:
                return False
            if count < best_count:
                best = (row, col)
                best_mask = mask
                best_count = count
                if count == 1:
                    break

        if best is None:
            return True

        row, col = best
        box = (row // 3) * 3 + col // 3
        mask = best_mask
        while mask:
            bit = mask & -mask
            mask ^= bit
            digit = bit.bit_length() - 1

            board[row][col] = digit
            rows[row] |= bit
            cols[col] |= bit
            boxes[box] |= bit

            if backtrack():
                return True

            board[row][col] = 0
            rows[row] &= ~bit
            cols[col] &= ~bit
            boxes[box] &= ~bit

        return False

    return board if backtrack() else None


def format_grid(grid: Grid) -> str:
    """Render a grid with dots for blanks, box bars and band separators."""
    lines: list[str] = []
    for row in range(9):
        if row and row % 3 == 0:
            lines.append("------+-------+------")
        cells = ["." if value == 0 else str(value) for value in grid[row]]
        lines.append(
            " | ".join(
                " ".join(cells[start : start + 3]) for start in (0, 3, 6)
            )
        )
    return "\n".join(lines)
