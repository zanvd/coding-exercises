package a09

import (
	"slices"
	"strings"
	"testing"
)

func TestNumIslands(t *testing.T) {
	tests := []struct {
		name string
		grid []string
		want int
	}{
		{"three islands", []string{"11000", "11000", "00100", "00011"}, 3},
		{"one island", []string{"11110", "11010", "11000", "00000"}, 1},
		{"empty grid", nil, 0},
		{"single land cell", []string{"1"}, 1},
		{"diagonals", []string{"101", "010", "101"}, 5},
		{"full 300x300", slices.Repeat([]string{strings.Repeat("1", 300)}, 300), 1},
	}
	for _, tt := range tests {
		if got := NumIslands(tt.grid); got != tt.want {
			t.Errorf("%s: NumIslands = %d, want %d", tt.name, got, tt.want)
		}
	}
}
