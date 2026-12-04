//go:build suite

package a11

import (
	"math/rand"
	"slices"
	"testing"
	"time"
)

const suiteTimeLimit = time.Second

func TestSuiteEdgeCases(t *testing.T) {
	tests := []struct {
		coins  []int
		amount int
		want   int
	}{
		{nil, 0, 0},
		{[]int{}, 0, 0},
		{nil, 5, -1},
		{[]int{7}, 14, 2},
		{[]int{7}, 3, -1},
		{[]int{10, 1}, 3, 3},
		// Greedy picks too many coins, or gets stuck.
		{[]int{1, 5, 6, 9}, 11, 2},
		{[]int{2, 5}, 6, 3},
		{[]int{3, 5}, 9, 3},
		{[]int{3, 7, 405, 436}, 8839, 25},
		// Order and duplicates in the coin list don't matter.
		{[]int{5, 1, 5, 2}, 11, 3},
		{[]int{25, 10, 1}, 30, 3},
	}
	for _, tt := range tests {
		if got := CoinChange(tt.coins, tt.amount); got != tt.want {
			t.Errorf("CoinChange(%v, %d) = %d, want %d", tt.coins, tt.amount, got, tt.want)
		}
	}
}

func TestSuiteDoesNotMutateInput(t *testing.T) {
	coins := []int{5, 2, 1}
	CoinChange(coins, 11)
	if want := []int{5, 2, 1}; !slices.Equal(coins, want) {
		t.Errorf("input was mutated: %v", coins)
	}
}

func TestSuiteRandomCasesMatchBruteForce(t *testing.T) {
	rng := rand.New(rand.NewSource(11))
	for range 200 {
		coins := rng.Perm(29)[:1+rng.Intn(4)]
		for i := range coins {
			coins[i]++ // distinct values in 1..29
		}
		amount := rng.Intn(121)
		if got, want := CoinChange(coins, amount), suiteBruteForce(coins, amount); got != want {
			t.Errorf("CoinChange(%v, %d) = %d, want %d", coins, amount, got, want)
		}
	}
}

func TestSuiteLargerAmountIsFast(t *testing.T) {
	started := time.Now()
	got := CoinChange([]int{1, 5, 10, 25, 50, 100}, 100_000)
	elapsed := time.Since(started)
	if got != 1000 {
		t.Fatalf("CoinChange = %d, want 1000", got)
	}
	if elapsed >= suiteTimeLimit {
		t.Errorf("took %v - aim for O(amount x coins)", elapsed)
	}
}

func TestSuiteUnreachableLargeAmountIsFast(t *testing.T) {
	started := time.Now()
	got := CoinChange([]int{4, 6, 10}, 99_999) // all even, odd amount
	elapsed := time.Since(started)
	if got != -1 {
		t.Fatalf("CoinChange = %d, want -1", got)
	}
	if elapsed >= suiteTimeLimit {
		t.Errorf("took %v - aim for O(amount x coins)", elapsed)
	}
}

// suiteBruteForce does a breadth-first search over remaining amounts: the first hit uses
// the fewest coins.
func suiteBruteForce(coins []int, amount int) int {
	frontier := map[int]bool{amount: true}
	seen := map[int]bool{amount: true}
	for steps := 0; len(frontier) > 0; steps++ {
		if frontier[0] {
			return steps
		}
		next := map[int]bool{}
		for left := range frontier {
			for _, c := range coins {
				if left-c >= 0 && !seen[left-c] {
					next[left-c] = true
				}
			}
		}
		for left := range next {
			seen[left] = true
		}
		frontier = next
	}
	return -1
}
