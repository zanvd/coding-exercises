//go:build suite

package a06

import (
	"math/rand"
	"slices"
	"testing"
	"time"
)

const timeLimit = time.Second

func bruteForce(intervals [][]int) [][]int {
	// Doubled coordinates keep touching intervals connected and gaps apart.
	covered := map[int]bool{}
	for _, iv := range intervals {
		for p := 2 * iv[0]; p <= 2*iv[1]; p++ {
			covered[p] = true
		}
	}
	points := make([]int, 0, len(covered))
	for p := range covered {
		points = append(points, p)
	}
	slices.Sort(points)
	var merged [][]int
	for _, p := range points {
		if n := len(merged); n > 0 && p == merged[n-1][1]+1 {
			merged[n-1][1] = p
		} else {
			merged = append(merged, []int{p, p})
		}
	}
	for _, iv := range merged {
		iv[0], iv[1] = iv[0]/2, iv[1]/2 // both ends are even, so this is exact
	}
	return merged
}

func TestSuiteEdgeCases(t *testing.T) {
	tests := []struct {
		intervals [][]int
		want      [][]int
	}{
		{nil, [][]int{}},
		{[][]int{{3, 7}}, [][]int{{3, 7}}},
		{[][]int{{3, 3}}, [][]int{{3, 3}}},
		{[][]int{{1, 1}, {1, 1}}, [][]int{{1, 1}}},
		// Adjacent integers are not touching.
		{[][]int{{1, 2}, {3, 4}}, [][]int{{1, 2}, {3, 4}}},
		// Merges only show up after sorting.
		{[][]int{{6, 8}, {1, 3}, {2, 6}}, [][]int{{1, 8}}},
		{[][]int{{4, 5}, {1, 4}, {0, 0}}, [][]int{{0, 0}, {1, 5}}},
		// The merged end is the max, not the last end seen.
		{[][]int{{1, 10}, {2, 3}, {4, 12}}, [][]int{{1, 12}}},
		{[][]int{{1, 4}, {1, 2}}, [][]int{{1, 4}}},
		{[][]int{{1, 2}, {1, 4}}, [][]int{{1, 4}}},
		{[][]int{{-5, -1}, {-2, 3}}, [][]int{{-5, 3}}},
		{[][]int{{0, 0}, {0, 5}, {5, 5}}, [][]int{{0, 5}}},
	}
	for _, tt := range tests {
		if got := MergeIntervals(tt.intervals); !equal(got, tt.want) {
			t.Errorf("MergeIntervals(%v) = %v, want %v", tt.intervals, got, tt.want)
		}
	}
}

func TestSuiteDoesNotMutateInputOrInnerSlices(t *testing.T) {
	data := [][]int{{8, 10}, {1, 3}, {2, 6}, {15, 18}}
	inner := slices.Clone(data)
	MergeIntervals(data)
	if want := [][]int{{8, 10}, {1, 3}, {2, 6}, {15, 18}}; !equal(data, want) {
		t.Errorf("input was mutated: got %v, want %v", data, want)
	}
	for i := range data {
		if &data[i][0] != &inner[i][0] {
			t.Errorf("input's inner slice %d was replaced", i)
		}
	}
}

func TestSuiteResultDoesNotAliasInput(t *testing.T) {
	data := [][]int{{5, 6}, {1, 2}}
	result := MergeIntervals(data)
	for _, out := range result {
		for _, original := range data {
			if &out[0] == &original[0] {
				t.Fatal("result shares an inner slice with the input")
			}
		}
	}
	result[0][1] = 99
	if want := [][]int{{5, 6}, {1, 2}}; !equal(data, want) {
		t.Errorf("changing the result changed the input: %v", data)
	}
}

func TestSuiteRandomListsMatchBruteForce(t *testing.T) {
	rng := rand.New(rand.NewSource(6))
	for range 300 {
		intervals := make([][]int, rng.Intn(13))
		for i := range intervals {
			start := rng.Intn(41) - 10
			intervals[i] = []int{start, start + rng.Intn(7)}
		}
		if got, want := MergeIntervals(intervals), bruteForce(intervals); !equal(got, want) {
			t.Fatalf("MergeIntervals(%v) = %v, want %v", intervals, got, want)
		}
	}
}

func TestSuiteLargeInputIsFast(t *testing.T) {
	rng := rand.New(rand.NewSource(60))
	// Disjoint pairs [4i, 4i + 1] in random order: nothing merges.
	intervals := make([][]int, 100_000)
	for i := range intervals {
		intervals[i] = []int{4 * i, 4*i + 1}
	}
	rng.Shuffle(len(intervals), func(i, j int) { intervals[i], intervals[j] = intervals[j], intervals[i] })
	started := time.Now()
	result := MergeIntervals(intervals)
	elapsed := time.Since(started)
	if len(result) != 100_000 || !slices.Equal(result[len(result)-1], []int{399_996, 399_997}) {
		t.Fatalf("got %d intervals, last %v; want 100000, [399996 399997]", len(result), result[len(result)-1])
	}
	if elapsed >= timeLimit {
		t.Errorf("took %v - aim for O(n log n)", elapsed)
	}
}
