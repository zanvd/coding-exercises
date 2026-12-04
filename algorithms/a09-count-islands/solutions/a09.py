"""A9 — Count islands: reference solution."""


def num_islands(grid: list[str]) -> int:
    """Return the number of four-directionally connected land masses.

    Iterative flood fill over a mutable copy: O(rows × cols) time and space.
    """
    if not grid:
        return 0

    cells = [list(row) for row in grid]
    rows, cols = len(cells), len(cells[0])
    islands = 0

    for start_row in range(rows):
        for start_col in range(cols):
            if cells[start_row][start_col] != "1":
                continue
            islands += 1
            stack = [(start_row, start_col)]
            cells[start_row][start_col] = "0"
            while stack:
                row, col = stack.pop()
                for dr, dc in ((1, 0), (-1, 0), (0, 1), (0, -1)):
                    nr, nc = row + dr, col + dc
                    if 0 <= nr < rows and 0 <= nc < cols and cells[nr][nc] == "1":
                        cells[nr][nc] = "0"
                        stack.append((nr, nc))

    return islands
