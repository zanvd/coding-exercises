// Package c05 is C5 — Sudoku solver.
//
// Parse, validate, solve and format 9 × 9 Sudoku puzzles.
package c05

// Grid is a 9 × 9 Sudoku grid, with 0 for blanks. It is an array, so assigning or passing
// a Grid copies it.
type Grid [9][9]int

// Parse parses 81 cells (1-9, 0 or . for blanks) into a grid, ignoring whitespace.
func Parse(puzzle string) (Grid, error) {
	panic("implement Parse")
}

// IsValid reports whether no row, column or 3 × 3 box repeats a digit.
func IsValid(grid Grid) bool {
	panic("implement IsValid")
}

// Solve returns the solved grid, or false if the puzzle is invalid or unsolvable.
func Solve(grid Grid) (Grid, bool) {
	panic("implement Solve")
}

// FormatGrid renders a grid with dots for blanks, box bars and band separators.
func FormatGrid(grid Grid) string {
	panic("implement FormatGrid")
}
