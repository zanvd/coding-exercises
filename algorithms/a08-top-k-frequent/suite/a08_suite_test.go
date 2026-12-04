//go:build suite

package a08

import (
	"cmp"
	"maps"
	"math/rand"
	"slices"
	"testing"
	"time"
)

const timeLimit = time.Second

func TestSuiteEdgeCases(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want []int
	}{
		// All tied: the smallest values win.
		{[]int{4, 3, 2, 1}, 2, []int{1, 2}},
		// Ties are broken by value, not by first appearance.
		{[]int{5, 3, 5, 3}, 2, []int{3, 5}},
		{[]int{9, 9, 1, 1, 5}, 1, []int{1}},
		{[]int{10, 9, 10, 9}, 2, []int{9, 10}},
		{[]int{-1, 2, -1, 2, 3}, 2, []int{-1, 2}},
		{[]int{-5, 3, 3, -5, 0}, 3, []int{-5, 3, 0}},
		// Count first, then value.
		{[]int{1, 2, 2, 3, 3, 3}, 3, []int{3, 2, 1}},
		{[]int{0, 0, 0}, 1, []int{0}},
	}
	for _, tt := range tests {
		if got := TopKFrequent(tt.nums, tt.k); !slices.Equal(got, tt.want) {
			t.Errorf("TopKFrequent(%v, %d) = %v, want %v", tt.nums, tt.k, got, tt.want)
		}
	}
}

func TestSuiteDoesNotMutateInput(t *testing.T) {
	nums := []int{3, 1, 2, 2, 3, 1}
	TopKFrequent(nums, 2)
	if want := []int{3, 1, 2, 2, 3, 1}; !slices.Equal(nums, want) {
		t.Errorf("input was mutated: %v", nums)
	}
}

func TestSuiteRandomListsMatchBruteForce(t *testing.T) {
	rng := rand.New(rand.NewSource(8))
	for range 300 {
		nums := make([]int, 1+rng.Intn(30))
		for i := range nums {
			nums[i] = rng.Intn(13) - 6
		}
		k := 1 + rng.Intn(len(distinct(nums)))
		want := bruteForce(nums, k)
		if got := TopKFrequent(nums, k); !slices.Equal(got, want) {
			t.Errorf("TopKFrequent(%v, %d) = %v, want %v", nums, k, got, want)
		}
	}
}

func TestSuiteManyDistinctValuesIsFast(t *testing.T) {
	// Counting each distinct value with a scan of nums is O(n * distinct).
	rng := rand.New(rand.NewSource(80))
	nums := make([]int, 200_000)
	for i := range nums {
		nums[i] = rng.Intn(50_000)
	}
	want := bruteForce(nums, 10)
	started := time.Now()
	got := TopKFrequent(nums, 10)
	elapsed := time.Since(started)
	if !slices.Equal(got, want) {
		t.Fatalf("TopKFrequent = %v, want %v", got, want)
	}
	if elapsed >= timeLimit {
		t.Errorf("took %v - count in one pass", elapsed)
	}
}

func distinct(nums []int) []int {
	return slices.Collect(maps.Keys(counts(nums)))
}

func counts(nums []int) map[int]int {
	c := map[int]int{}
	for _, n := range nums {
		c[n]++
	}
	return c
}

func bruteForce(nums []int, k int) []int {
	c := counts(nums)
	values := slices.Collect(maps.Keys(c))
	slices.SortFunc(values, func(a, b int) int {
		return cmp.Or(cmp.Compare(c[b], c[a]), cmp.Compare(a, b))
	})
	return values[:k]
}
