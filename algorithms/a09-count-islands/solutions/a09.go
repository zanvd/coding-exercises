// Package a09 is A9 — Count islands: reference solution.
package a09

// NumIslands returns the number of four-directionally connected land masses in grid.
//
// Iterative flood fill over a mutable copy: O(rows × cols) time and space.
func NumIslands(grid []string) int {
	if len(grid) == 0 {
		return 0
	}

	cells := make([][]byte, len(grid))
	for i, row := range grid {
		cells[i] = []byte(row)
	}
	rows, cols := len(cells), len(cells[0])

	type point struct{ row, col int }
	directions := [...]point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

	islands := 0
	for startRow := range rows {
		for startCol := range cols {
			if cells[startRow][startCol] != '1' {
				continue
			}
			islands++
			stack := []point{{startRow, startCol}}
			cells[startRow][startCol] = '0'
			for len(stack) > 0 {
				p := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				for _, d := range directions {
					nr, nc := p.row+d.row, p.col+d.col
					if nr >= 0 && nr < rows && nc >= 0 && nc < cols && cells[nr][nc] == '1' {
						cells[nr][nc] = '0'
						stack = append(stack, point{nr, nc})
					}
				}
			}
		}
	}
	return islands
}
