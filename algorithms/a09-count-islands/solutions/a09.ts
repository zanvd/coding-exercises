/** A9 — Count islands: reference solution. */

/**
 * Returns the number of four-directionally connected land masses.
 *
 * Iterative flood fill with a visited array, so the grid is left untouched: O(rows × cols) time and space.
 */
export function numIslands(grid: string[]): number {
  if (grid.length === 0) {
    return 0;
  }

  const rows = grid.length;
  const cols = grid[0].length;
  const visited = new Uint8Array(rows * cols); // cell (row, col) is at row * cols + col
  let islands = 0;

  for (let start = 0; start < rows * cols; start++) {
    if (visited[start] || grid[Math.floor(start / cols)][start % cols] !== "1") {
      continue;
    }
    islands++;
    visited[start] = 1;
    const stack = [start];
    while (stack.length > 0) {
      const cell = stack.pop()!;
      const row = Math.floor(cell / cols);
      const col = cell % cols;
      for (const [nr, nc] of [[row + 1, col], [row - 1, col], [row, col + 1], [row, col - 1]]) {
        if (nr >= 0 && nr < rows && nc >= 0 && nc < cols && !visited[nr * cols + nc] && grid[nr][nc] === "1") {
          visited[nr * cols + nc] = 1;
          stack.push(nr * cols + nc);
        }
      }
    }
  }

  return islands;
}
