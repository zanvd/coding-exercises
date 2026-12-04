//go:build suite

package a03

import (
	"math/rand"
	"slices"
	"testing"
	"time"
)

const timeLimit = time.Second

func bruteForce(prices []int) int {
	best := 0
	for i := range prices {
		for j := i + 1; j < len(prices); j++ {
			best = max(best, prices[j]-prices[i])
		}
	}
	return best
}

func TestSuiteEdgeCases(t *testing.T) {
	tests := []struct {
		prices []int
		want   int
	}{
		{nil, 0},
		{[]int{5}, 0},
		{[]int{5, 5, 5}, 0},
		{[]int{0, 0}, 0},
		{[]int{1, 2}, 1},
		{[]int{2, 1}, 0},
		// The global minimum comes after the global maximum.
		{[]int{2, 10, 1, 3}, 8},
		{[]int{3, 8, 1, 2}, 5},
		// One trade only: summing every rise is wrong.
		{[]int{1, 5, 3, 6}, 5},
		{[]int{1, 2, 1, 2, 1, 2}, 1},
		// The best trade starts at a later, lower minimum.
		{[]int{4, 6, 1, 9}, 8},
		{[]int{1e12, 1, 1e12}, 1e12 - 1},
	}
	for _, tt := range tests {
		if got := MaxProfit(tt.prices); got != tt.want {
			t.Errorf("MaxProfit(%v) = %d, want %d", tt.prices, got, tt.want)
		}
	}
}

func TestSuiteDoesNotMutateInput(t *testing.T) {
	prices := []int{7, 1, 5, 3, 6, 4}
	MaxProfit(prices)
	if want := []int{7, 1, 5, 3, 6, 4}; !slices.Equal(prices, want) {
		t.Errorf("input was mutated: got %v, want %v", prices, want)
	}
}

func TestSuiteRandomListsMatchBruteForce(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	for range 300 {
		prices := make([]int, rng.Intn(26))
		for i := range prices {
			prices[i] = rng.Intn(51)
		}
		if got, want := MaxProfit(prices), bruteForce(prices); got != want {
			t.Fatalf("MaxProfit(%v) = %d, want %d", prices, got, want)
		}
	}
}

func TestSuiteLargeInputIsFast(t *testing.T) {
	const n = 1_000_000
	prices := make([]int, n)
	for i := range prices {
		prices[i] = (i * 7919) % 100_003
	}
	const want = 100_002 // day 0 costs 0 and a later day reaches 100_002
	started := time.Now()
	got := MaxProfit(prices)
	elapsed := time.Since(started)
	if got != want {
		t.Fatalf("MaxProfit = %d, want %d", got, want)
	}
	if elapsed >= timeLimit {
		t.Errorf("took %v - aim for one O(n) pass", elapsed)
	}
}
