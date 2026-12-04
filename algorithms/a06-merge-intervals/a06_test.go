package a06

import (
	"slices"
	"testing"
)

// equal reports whether a and b hold the same intervals; nil and empty are the same.
func equal(a, b [][]int) bool {
	return slices.EqualFunc(a, b, slices.Equal[[]int])
}

func TestMergeIntervals(t *testing.T) {
	tests := []struct {
		intervals [][]int
		want      [][]int
	}{
		{[][]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}}, [][]int{{1, 6}, {8, 10}, {15, 18}}},
		{[][]int{{1, 4}, {4, 5}}, [][]int{{1, 5}}},
		{[][]int{{5, 6}, {1, 2}}, [][]int{{1, 2}, {5, 6}}},
		{[][]int{}, [][]int{}},
		{[][]int{{1, 10}, {2, 3}, {4, 5}}, [][]int{{1, 10}}},
	}
	for _, tt := range tests {
		if got := MergeIntervals(tt.intervals); !equal(got, tt.want) {
			t.Errorf("MergeIntervals(%v) = %v, want %v", tt.intervals, got, tt.want)
		}
	}
}

func TestMergeIntervalsDoesNotMutateInput(t *testing.T) {
	data := [][]int{{2, 3}, {1, 2}}
	MergeIntervals(data)
	if want := [][]int{{2, 3}, {1, 2}}; !equal(data, want) {
		t.Errorf("input was mutated: got %v, want %v", data, want)
	}
}
