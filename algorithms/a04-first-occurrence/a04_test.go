package a04

import (
	"testing"
	"time"
)

const timeLimit = time.Second

func TestFirstOccurrence(t *testing.T) {
	tests := []struct {
		nums   []int
		target int
		want   int
	}{
		{[]int{1, 2, 2, 2, 3}, 2, 1},
		{[]int{1, 2, 3}, 4, -1},
		{[]int{}, 1, -1},
		{[]int{5, 5, 5}, 5, 0},
		{[]int{1, 3, 5, 7}, 0, -1},
	}
	for _, tt := range tests {
		if got := FirstOccurrence(tt.nums, tt.target); got != tt.want {
			t.Errorf("FirstOccurrence(%v, %d) = %d, want %d", tt.nums, tt.target, got, tt.want)
		}
	}
}

func TestFirstOccurrenceLargeInputIsFast(t *testing.T) {
	big := make([]int, 2_000_000)
	for i := 1_000_000; i < len(big); i++ {
		big[i] = 1
	}
	started := time.Now()
	for range 1000 {
		if got := FirstOccurrence(big, 1); got != 1_000_000 {
			t.Fatalf("FirstOccurrence = %d, want 1000000", got)
		}
	}
	if elapsed := time.Since(started); elapsed >= timeLimit {
		t.Errorf("took %v - aim for O(log n)", elapsed)
	}
}
