package a07

import (
	"testing"
	"time"
)

const timeLimit = time.Second

func TestLongestUniqueSubstring(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{"abcabcbb", 3},
		{"bbbbb", 1},
		{"pwwkew", 3},
		{"", 0},
		{"abba", 2},
		{"dvdf", 3},
	}
	for _, tt := range tests {
		if got := LongestUniqueSubstring(tt.s); got != tt.want {
			t.Errorf("LongestUniqueSubstring(%q) = %d, want %d", tt.s, got, tt.want)
		}
	}
}

func TestLongestUniqueSubstringLargeInputIsFast(t *testing.T) {
	var runes []rune
	for range 2 {
		for i := range 20_000 {
			runes = append(runes, rune(i))
		}
	}
	s := string(runes)
	started := time.Now()
	got := LongestUniqueSubstring(s)
	elapsed := time.Since(started)
	if got != 20_000 {
		t.Fatalf("LongestUniqueSubstring = %d, want 20000", got)
	}
	if elapsed >= timeLimit {
		t.Errorf("took %v - aim for O(n)", elapsed)
	}
}
