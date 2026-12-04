//go:build suite

package a09

import (
	"slices"
	"strings"
	"testing"
	"time"
)

const timeLimit = time.Second

func TestSuiteEdgeCases(t *testing.T) {
	tests := []struct {
		name string
		grid []string
		want int
	}{
		{"empty slice", []string{}, 0},
		{"single water cell", []string{"0"}, 0},
		{"all water", []string{"000", "000"}, 0},
		{"row with gaps", []string{"10101"}, 3},
		{"column with gaps", []string{"1", "0", "1"}, 2},
		{"row", []string{"111"}, 1},
		{"column", []string{"1", "1", "1"}, 1},
		// Edges don't wrap around to the other side.
		{"no horizontal wrap", []string{"1001"}, 2},
		{"no vertical wrap", []string{"1", "0", "0", "1"}, 2},
		// Diagonal neighbours are separate islands.
		{"diagonal down", []string{"10", "01"}, 2},
		{"diagonal up", []string{"01", "10"}, 2},
		// Non-square grids, in both orientations.
		{"tall", []string{"11", "00", "11", "00", "01"}, 3},
		{"wide", []string{"10001", "11011"}, 2},
		// Water inside an island doesn't split it.
		{"lake", []string{"111", "101", "111"}, 1},
		{"island in a lake", []string{"11111", "10001", "10101", "10001", "11111"}, 2},
	}
	for _, tt := range tests {
		if got := NumIslands(tt.grid); got != tt.want {
			t.Errorf("%s: NumIslands(%q) = %d, want %d", tt.name, tt.grid, got, tt.want)
		}
	}
}

func TestSuiteDoesNotMutateInput(t *testing.T) {
	want := []string{"11000", "11000", "00100", "00011"}
	grid := slices.Clone(want)
	NumIslands(grid)
	if !slices.Equal(grid, want) {
		t.Errorf("input was mutated: %q", grid)
	}
}

func TestSuiteLongSnakeIsOneIsland(t *testing.T) {
	if got := NumIslands(snake(300)); got != 1 {
		t.Errorf("NumIslands(snake) = %d, want 1", got)
	}
}

func TestSuiteCheckerboardHasNoConnections(t *testing.T) {
	if got := NumIslands(checkerboard(300)); got != 45_000 {
		t.Errorf("NumIslands(checkerboard) = %d, want 45000", got)
	}
}

func TestSuiteLargeGridsAreFast(t *testing.T) {
	tests := []struct {
		name string
		grid []string
		want int
	}{
		{"snake", snake(300), 1},
		{"checkerboard", checkerboard(300), 45_000},
		{"full", slices.Repeat([]string{strings.Repeat("1", 300)}, 300), 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			started := time.Now()
			got := NumIslands(tt.grid)
			elapsed := time.Since(started)
			if got != tt.want {
				t.Fatalf("NumIslands = %d, want %d", got, tt.want)
			}
			if elapsed >= timeLimit {
				t.Errorf("took %v - visit each cell once", elapsed)
			}
		})
	}
}

// snake is one island that winds through every row, as long as a path can be.
func snake(size int) []string {
	rows := make([]string, size)
	for row := range rows {
		switch {
		case row%2 == 0:
			rows[row] = strings.Repeat("1", size)
		case row%4 == 1:
			rows[row] = strings.Repeat("0", size-1) + "1"
		default:
			rows[row] = "1" + strings.Repeat("0", size-1)
		}
	}
	return rows
}

func checkerboard(size int) []string {
	even := strings.Repeat("10", size)[:size]
	odd := strings.Repeat("01", size)[:size]
	rows := make([]string, size)
	for row := range rows {
		if row%2 == 0 {
			rows[row] = even
		} else {
			rows[row] = odd
		}
	}
	return rows
}
