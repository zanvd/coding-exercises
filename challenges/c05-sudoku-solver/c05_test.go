package c05

import (
	"slices"
	"strings"
	"testing"
	"time"
)

const timeLimit = 10 * time.Second

const (
	easy = `
53..7....
6..195...
.98....6.
8...6...3
4..8.3..1
7...2...6
.6....28.
...419..5
....8..79
`
	hard           = "8..........36......7..9.2...5...7.......457.....1...3...1....68..85...1..9....4.."
	bruteForceTrap = "..............3.85..1.2.......5.7.....4...1...9.......5......73..2.1........4...9"
)

var (
	// Cell (0, 8) has no legal digit.
	noSolution = "12345678." + "........9" + strings.Repeat(".", 63)
	duplicate  = "55" + strings.Repeat(".", 79)
)

// mustParse parses puzzle, failing the test on an error.
func mustParse(t *testing.T, puzzle string) Grid {
	t.Helper()
	grid, err := Parse(puzzle)
	if err != nil {
		t.Fatalf("Parse(%q) returned error: %v", puzzle, err)
	}
	return grid
}

// checkSolution checks that solution is a full, valid grid that keeps puzzle's givens.
func checkSolution(t *testing.T, puzzle, solution Grid, ok bool) {
	t.Helper()
	if !ok {
		t.Fatal("Solve returned false, want a solution")
	}
	for _, row := range solution {
		sorted := slices.Sorted(slices.Values(row[:]))
		if !slices.Equal(sorted, []int{1, 2, 3, 4, 5, 6, 7, 8, 9}) {
			t.Fatalf("row %v does not hold the digits 1-9", row)
		}
	}
	if !IsValid(solution) {
		t.Fatalf("solution is not valid:\n%v", solution)
	}
	for r := range 9 {
		for c := range 9 {
			if puzzle[r][c] != 0 && solution[r][c] != puzzle[r][c] {
				t.Fatalf("the given digit at (%d, %d) was changed", r, c)
			}
		}
	}
}

func TestParse(t *testing.T) {
	grid := mustParse(t, easy)
	if want := [9]int{5, 3, 0, 0, 7, 0, 0, 0, 0}; grid[0] != want {
		t.Errorf("Parse(easy)[0] = %v, want %v", grid[0], want)
	}
	if got := mustParse(t, strings.Repeat("0", 81)); got != (Grid{}) {
		t.Errorf("Parse of 81 zeros = %v, want a grid of zeros", got)
	}
	for _, bad := range []string{"123", strings.Repeat("x", 81), strings.Repeat("1", 82)} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("Parse(%q) returned no error", bad)
		}
	}
}

func TestIsValid(t *testing.T) {
	if !IsValid(mustParse(t, easy)) {
		t.Error("IsValid(easy) = false, want true")
	}
	tests := []struct{ name, puzzle string }{
		{"row", duplicate},
		{"column", "5" + strings.Repeat(".", 26) + "5" + strings.Repeat(".", 53)},
		{"top-left box", "5" + strings.Repeat(".", 9) + "5" + strings.Repeat(".", 70)},
	}
	for _, tt := range tests {
		if IsValid(mustParse(t, tt.puzzle)) {
			t.Errorf("IsValid with two 5s in a %s = true, want false", tt.name)
		}
	}
}

func TestSolveEasyAndDoesNotMutate(t *testing.T) {
	puzzle := mustParse(t, easy)
	before := puzzle
	solution, ok := Solve(puzzle)
	if puzzle != before {
		t.Error("Solve must not modify its input")
	}
	checkSolution(t, puzzle, solution, ok)
	if want := [9]int{5, 3, 4, 6, 7, 8, 9, 1, 2}; solution[0] != want {
		t.Errorf("solution[0] = %v, want %v", solution[0], want)
	}
}

func TestSolveHard(t *testing.T) {
	puzzle := mustParse(t, hard)
	solution, ok := Solve(puzzle)
	checkSolution(t, puzzle, solution, ok)
}

func TestSolveBruteForceTrapQuickly(t *testing.T) {
	puzzle := mustParse(t, bruteForceTrap)
	started := time.Now()
	solution, ok := Solve(puzzle)
	elapsed := time.Since(started)
	checkSolution(t, puzzle, solution, ok)
	if elapsed >= timeLimit {
		t.Errorf("took %v - prune the search", elapsed)
	}
}

func TestUnsolvableAndInvalid(t *testing.T) {
	for _, puzzle := range []string{noSolution, duplicate} {
		if _, ok := Solve(mustParse(t, puzzle)); ok {
			t.Errorf("Solve(%q) found a solution, want false", puzzle)
		}
	}
}

func TestFormatGrid(t *testing.T) {
	lines := strings.Split(FormatGrid(mustParse(t, easy)), "\n")
	if len(lines) != 11 {
		t.Fatalf("FormatGrid gave %d lines, want 11", len(lines))
	}
	for i, want := range map[int]string{
		0: "5 3 . | . 7 . | . . .",
		3: "------+-------+------",
		4: "8 . . | . 6 . | . . 3",
	} {
		if lines[i] != want {
			t.Errorf("line %d = %q, want %q", i, lines[i], want)
		}
	}
}
