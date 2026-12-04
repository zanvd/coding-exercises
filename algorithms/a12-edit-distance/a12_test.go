package a12

import (
	"strings"
	"testing"
	"time"
)

const timeLimit = 2 * time.Second

func TestEditDistance(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"horse", "ros", 3},
		{"intention", "execution", 5},
		{"", "abc", 3},
		{"same", "same", 0},
		{"kitten", "sitting", 3},
	}
	for _, tt := range tests {
		if got := EditDistance(tt.a, tt.b); got != tt.want {
			t.Errorf("EditDistance(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestEditDistanceLargeInputIsFast(t *testing.T) {
	a, b := strings.Repeat("a", 500), strings.Repeat("b", 500)
	started := time.Now()
	got := EditDistance(a, b)
	elapsed := time.Since(started)
	if got != 500 {
		t.Errorf("EditDistance = %d, want 500", got)
	}
	if elapsed >= timeLimit {
		t.Errorf("took %v - use O(min(n, m)) memory and a tight loop", elapsed)
	}
}
