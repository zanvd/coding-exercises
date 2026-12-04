//go:build suite

package c05

import (
	"strings"
	"testing"
	"time"
)

const suiteTimeLimit = 2 * time.Second

var suiteEasyFormatted = []string{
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
}

var suiteHardPuzzles = []struct{ name, puzzle string }{
	{"hard", hard},
	{"brute-force-trap", bruteForceTrap},
	{"escargot", "1....7.9..3..2...8..96..5....53..9...1..8...26....4...3......1..4......7..7...3.."},
	{"sparse", "4.....8.5.3..........7......2.....6.....8.4......1.......6.3.7.5..2.....1.4......"},
	{"empty", strings.Repeat(".", 81)},
}

// Valid, but cell (4, 4) has no legal digit: its row holds 1-3, its column 4-6 and its box
// 7-9. Filling cells in reading order only finds out after the first four rows.
var suiteDeadCentre = "....4...." + "....5...." + "....6...." + "...7.9..." + "123......" + ".....8..." +
	strings.Repeat(".", 27)

// Go has no separate list objects to check for sharing: Grid is an array, so Parse's rows
// are independent and Solve gets and returns copies. The compiler enforces that here.
var _ [9][9]int = Grid{}

func TestSuiteParseIgnoresEveryKindOfWhitespace(t *testing.T) {
	want := mustParse(t, easy)
	for _, puzzle := range []string{
		strings.Join(strings.Split(easy, ""), " "),
		strings.ReplaceAll(easy, "\n", "\t"),
		strings.ReplaceAll(easy, "\n", "\r\n"),
	} {
		if got := mustParse(t, puzzle); got != want {
			t.Errorf("Parse(%q) = %v, want %v", puzzle, got, want)
		}
	}
}

func TestSuiteParseMixesBlankMarkers(t *testing.T) {
	var want Grid
	want[8][8] = 9
	if got := mustParse(t, strings.Repeat("0.", 40)+"9"); got != want {
		t.Errorf("Parse = %v, want %v", got, want)
	}
}

func TestSuiteParseRejects(t *testing.T) {
	for _, bad := range []string{
		strings.Repeat("1", 80),
		strings.Repeat("1", 81) + "x",
		strings.Repeat("-", 81),
		strings.Repeat("1", 80) + "*",
		// Only the ASCII digits 1-9 are cell values.
		"٥" + strings.Repeat(".", 80),
		"５" + strings.Repeat(".", 80),
		strings.Join(suiteEasyFormatted, "\n"), // the formatted output isn't valid input
	} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("Parse(%q) returned no error", bad)
		}
	}
}

func TestSuiteIsValidBoxBoundaries(t *testing.T) {
	var grid Grid
	grid[0][3] = 5 // top-middle box
	grid[3][0] = 5 // middle-left box
	if !IsValid(grid) {
		t.Error("IsValid = false for 5s in different boxes, want true")
	}
	grid[8][8] = 9
	grid[6][6] = 9 // same bottom-right box
	if IsValid(grid) {
		t.Error("IsValid = true for two 9s in the bottom-right box, want false")
	}
}

func TestSuiteIsValidAcceptsAFullSolution(t *testing.T) {
	solution, ok := Solve(mustParse(t, easy))
	if !ok || !IsValid(solution) {
		t.Errorf("IsValid(Solve(easy)) = false (solved: %v), want true", ok)
	}
}

func TestSuiteSolveRejectsInvalidGivens(t *testing.T) {
	for _, puzzle := range []string{
		"5" + strings.Repeat(".", 26) + "5" + strings.Repeat(".", 53), // column
		"5" + strings.Repeat(".", 9) + "5" + strings.Repeat(".", 70),  // box
	} {
		if _, ok := Solve(mustParse(t, puzzle)); ok {
			t.Errorf("Solve(%q) found a solution, want false", puzzle)
		}
	}
}

func TestSuiteSolveASolvedPuzzle(t *testing.T) {
	solved, _ := Solve(mustParse(t, easy))
	if result, ok := Solve(solved); !ok || result != solved {
		t.Errorf("Solve(solved) = (%v, %v), want (solved, true)", result, ok)
	}
}

func TestSuiteSolveOneBlank(t *testing.T) {
	puzzle, _ := Solve(mustParse(t, easy))
	puzzle[4][4] = 0
	solution, ok := Solve(puzzle)
	checkSolution(t, puzzle, solution, ok)
}

func TestSuiteFormatGridFullOutput(t *testing.T) {
	text := FormatGrid(mustParse(t, easy))
	if want := strings.Join(suiteEasyFormatted, "\n"); text != want {
		t.Errorf("FormatGrid(easy) = %q, want %q", text, want)
	}
}

func TestSuiteFormatGridOfASolution(t *testing.T) {
	solution, _ := Solve(mustParse(t, easy))
	text := FormatGrid(solution)
	if first, _, _ := strings.Cut(text, "\n"); first != "5 3 4 | 6 7 8 | 9 1 2" {
		t.Errorf("first line = %q, want %q", first, "5 3 4 | 6 7 8 | 9 1 2")
	}
	if strings.Contains(text, ".") {
		t.Errorf("FormatGrid of a solution contains a blank:\n%s", text)
	}
}

func TestSuiteHardPuzzlesAreFast(t *testing.T) {
	for _, tt := range suiteHardPuzzles {
		t.Run(tt.name, func(t *testing.T) {
			puzzle := mustParse(t, tt.puzzle)
			started := time.Now()
			solution, ok := Solve(puzzle)
			elapsed := time.Since(started)
			checkSolution(t, puzzle, solution, ok)
			if elapsed >= suiteTimeLimit {
				t.Errorf("took %v - prune the search", elapsed)
			}
		})
	}
}

func TestSuiteDeadCellIsFoundFast(t *testing.T) {
	puzzle := mustParse(t, suiteDeadCentre)
	started := time.Now()
	_, ok := Solve(puzzle)
	elapsed := time.Since(started)
	if ok {
		t.Error("Solve found a solution, want false")
	}
	if elapsed >= suiteTimeLimit {
		t.Errorf("took %v - fill the most constrained cell first", elapsed)
	}
}
