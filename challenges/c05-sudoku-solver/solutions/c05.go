// Package c05 is C5 — Sudoku solver: reference solution.
package c05

import (
	"fmt"
	"math/bits"
	"strings"
	"unicode"
)

// Grid is a 9 × 9 Sudoku grid, with 0 for blanks. It is an array, so assigning or passing
// a Grid copies it.
type Grid [9][9]int

const full = 1<<10 - 2 // bits 1..9

// Parse parses 81 cells (1-9, 0 or . for blanks) into a grid, ignoring whitespace.
func Parse(puzzle string) (Grid, error) {
	var cells []int
	for _, r := range puzzle {
		switch {
		case unicode.IsSpace(r):
		case r == '0' || r == '.':
			cells = append(cells, 0)
		case '1' <= r && r <= '9':
			cells = append(cells, int(r-'0'))
		default:
			return Grid{}, fmt.Errorf("invalid cell %q", r)
		}
	}
	if len(cells) != 81 {
		return Grid{}, fmt.Errorf("expected 81 cells, got %d", len(cells))
	}
	var grid Grid
	for i, value := range cells {
		grid[i/9][i%9] = value
	}
	return grid, nil
}

func box(row, col int) int { return row/3*3 + col/3 }

// IsValid reports whether no row, column or 3 × 3 box repeats a digit.
func IsValid(grid Grid) bool {
	var rows, cols, boxes [9]int
	for row := range 9 {
		for col := range 9 {
			value := grid[row][col]
			if value == 0 {
				continue
			}
			bit := 1 << value
			b := box(row, col)
			if rows[row]&bit != 0 || cols[col]&bit != 0 || boxes[b]&bit != 0 {
				return false
			}
			rows[row] |= bit
			cols[col] |= bit
			boxes[b] |= bit
		}
	}
	return true
}

type solver struct {
	board             Grid
	rows, cols, boxes [9]int
	empties           [][2]int
}

func (s *solver) toggle(row, col, bit int) {
	s.rows[row] ^= bit
	s.cols[col] ^= bit
	s.boxes[box(row, col)] ^= bit
}

// backtrack fills the most constrained empty cell first.
func (s *solver) backtrack() bool {
	bestRow, bestCol, bestMask, bestCount := -1, -1, 0, 10
	for _, cell := range s.empties {
		row, col := cell[0], cell[1]
		if s.board[row][col] != 0 {
			continue
		}
		mask := full &^ (s.rows[row] | s.cols[col] | s.boxes[box(row, col)])
		count := bits.OnesCount(uint(mask))
		if count == 0 {
			return false
		}
		if count < bestCount {
			bestRow, bestCol, bestMask, bestCount = row, col, mask, count
			if count == 1 {
				break
			}
		}
	}
	if bestRow < 0 {
		return true
	}

	for mask := bestMask; mask != 0; mask &= mask - 1 {
		bit := mask & -mask
		s.board[bestRow][bestCol] = bits.TrailingZeros(uint(bit))
		s.toggle(bestRow, bestCol, bit)
		if s.backtrack() {
			return true
		}
		s.toggle(bestRow, bestCol, bit)
	}
	s.board[bestRow][bestCol] = 0
	return false
}

// Solve returns the solved grid, or false if the puzzle is invalid or unsolvable.
func Solve(grid Grid) (Grid, bool) {
	if !IsValid(grid) {
		return Grid{}, false
	}
	// grid is a copy, so the search can fill it in place.
	s := &solver{board: grid}
	for row := range 9 {
		for col := range 9 {
			if value := grid[row][col]; value != 0 {
				s.toggle(row, col, 1<<value)
			} else {
				s.empties = append(s.empties, [2]int{row, col})
			}
		}
	}
	if !s.backtrack() {
		return Grid{}, false
	}
	return s.board, true
}

// FormatGrid renders a grid with dots for blanks, box bars and band separators.
func FormatGrid(grid Grid) string {
	lines := make([]string, 0, 11)
	for row := range 9 {
		if row > 0 && row%3 == 0 {
			lines = append(lines, "------+-------+------")
		}
		var line strings.Builder
		for col, value := range grid[row] {
			switch {
			case col > 0 && col%3 == 0:
				line.WriteString(" | ")
			case col > 0:
				line.WriteString(" ")
			}
			if value == 0 {
				line.WriteString(".")
			} else {
				fmt.Fprint(&line, value)
			}
		}
		lines = append(lines, line.String())
	}
	return strings.Join(lines, "\n")
}
