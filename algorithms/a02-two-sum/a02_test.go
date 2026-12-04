package a02

import (
	"testing"
	"time"
)

const timeLimit = time.Second

func TestTwoSum(t *testing.T) {
	tests := []struct {
		nums   []int
		target int
		wantI  int
		wantJ  int
	}{
		{[]int{2, 7, 11, 15}, 9, 0, 1},
		{[]int{3, 2, 4}, 6, 1, 2},
		{[]int{3, 3}, 6, 0, 1},
		{[]int{-1, -2, -3, -4, -5}, -8, 2, 4},
	}
	for _, tt := range tests {
		i, j, err := TwoSum(tt.nums, tt.target)
		if err != nil || i != tt.wantI || j != tt.wantJ {
			t.Errorf("TwoSum(%v, %d) = (%d, %d, %v), want (%d, %d, nil)",
				tt.nums, tt.target, i, j, err, tt.wantI, tt.wantJ)
		}
	}
}

func TestTwoSumLargeInputIsFast(t *testing.T) {
	nums := make([]int, 100_000)
	for i := range nums {
		nums[i] = i
	}
	started := time.Now()
	i, j, err := TwoSum(nums, 199_997)
	elapsed := time.Since(started)
	if err != nil || i != 99_998 || j != 99_999 {
		t.Fatalf("TwoSum = (%d, %d, %v), want (99998, 99999, nil)", i, j, err)
	}
	if elapsed >= timeLimit {
		t.Errorf("took %v - aim for O(n)", elapsed)
	}
}
