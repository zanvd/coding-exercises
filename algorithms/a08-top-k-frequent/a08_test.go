package a08

import (
	"slices"
	"testing"
)

func TestTopKFrequent(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want []int
	}{
		{[]int{1, 1, 1, 2, 2, 3}, 2, []int{1, 2}},
		{[]int{4, 4, 5, 5, 6}, 2, []int{4, 5}},
		{[]int{7}, 1, []int{7}},
		{[]int{3, 1, 2, 2, 3, 1}, 3, []int{1, 2, 3}},
		{[]int{5, 5, 4, 4, 4, 6}, 1, []int{4}},
	}
	for _, tt := range tests {
		if got := TopKFrequent(tt.nums, tt.k); !slices.Equal(got, tt.want) {
			t.Errorf("TopKFrequent(%v, %d) = %v, want %v", tt.nums, tt.k, got, tt.want)
		}
	}
}
