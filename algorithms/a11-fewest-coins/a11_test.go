package a11

import (
	"testing"
	"time"
)

const timeLimit = time.Second

func TestCoinChange(t *testing.T) {
	tests := []struct {
		coins  []int
		amount int
		want   int
	}{
		{[]int{1, 2, 5}, 11, 3},
		{[]int{2}, 3, -1},
		{[]int{1}, 0, 0},
		{[]int{1, 3, 4}, 6, 2},
		{[]int{3, 7}, 11, -1},
		{[]int{186, 419, 83, 408}, 6249, 20},
	}
	for _, tt := range tests {
		if got := CoinChange(tt.coins, tt.amount); got != tt.want {
			t.Errorf("CoinChange(%v, %d) = %d, want %d", tt.coins, tt.amount, got, tt.want)
		}
	}
}

func TestCoinChangeLargeAmountIsFast(t *testing.T) {
	started := time.Now()
	got := CoinChange([]int{1, 5, 10, 25}, 10_000)
	elapsed := time.Since(started)
	if got != 400 {
		t.Fatalf("CoinChange = %d, want 400", got)
	}
	if elapsed >= timeLimit {
		t.Errorf("took %v - aim for O(amount x coins)", elapsed)
	}
}
