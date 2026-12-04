//go:build suite

package a02

import (
	"math/rand"
	"slices"
	"testing"
	"time"
)

func TestSuiteEdgeCases(t *testing.T) {
	tests := []struct {
		nums   []int
		target int
		wantI  int
		wantJ  int
	}{
		// Half of the target appears once: it must not be paired with itself.
		{[]int{4, 3, 5}, 8, 1, 2},
		{[]int{1, 4, 6, 4}, 8, 1, 3},
		// The pair is far apart, not adjacent.
		{[]int{1, 5, 9, 3}, 4, 0, 3},
		{[]int{0, 4, 3, 0}, 0, 0, 3},
		{[]int{-3, 4, 3, 90}, 0, 0, 2},
		{[]int{5, -10, 7, 20}, 10, 1, 3},
		{[]int{1e12, 7, -1e12 + 1}, 1, 0, 2},
	}
	for _, tt := range tests {
		i, j, err := TwoSum(tt.nums, tt.target)
		if err != nil || i != tt.wantI || j != tt.wantJ {
			t.Errorf("TwoSum(%v, %d) = (%d, %d, %v), want (%d, %d, nil)",
				tt.nums, tt.target, i, j, err, tt.wantI, tt.wantJ)
		}
	}
}

func TestSuiteNoPairReturnsError(t *testing.T) {
	if i, j, err := TwoSum([]int{1, 2, 3}, 10); err == nil {
		t.Errorf("TwoSum([1 2 3], 10) = (%d, %d, nil), want an error", i, j)
	}
	if i, j, err := TwoSum(nil, 0); err == nil {
		t.Errorf("TwoSum(nil, 0) = (%d, %d, nil), want an error", i, j)
	}
}

// Go has no tuple type to check at run time: the compiler enforces the (i, j, error) shape
// through this assertion, and the test checks the pair comes back in order, i < j.
var _ func(nums []int, target int) (i, j int, err error) = TwoSum

func TestSuiteReturnsAnOrderedIndexPair(t *testing.T) {
	i, j, err := TwoSum([]int{15, 11, 7, 2}, 9)
	if err != nil || i != 2 || j != 3 {
		t.Errorf("TwoSum([15 11 7 2], 9) = (%d, %d, %v), want (2, 3, nil)", i, j, err)
	}
}

func TestSuiteDoesNotMutateInput(t *testing.T) {
	nums := []int{15, 11, 7, 2}
	if _, _, err := TwoSum(nums, 9); err != nil {
		t.Fatalf("TwoSum returned error: %v", err)
	}
	if want := []int{15, 11, 7, 2}; !slices.Equal(nums, want) {
		t.Errorf("input was mutated: got %v, want %v", nums, want)
	}
}

func TestSuiteRandomListsMatchBruteForce(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	for range 300 {
		n := 2 + rng.Intn(29)
		// Distinct multiples of 4 plus two values that are 1 mod 4: only those two sum
		// to 2 mod 4, so the answer is unique.
		nums := make([]int, n)
		for k, v := range rng.Perm(200)[:n] {
			nums[k] = -400 + 4*v
		}
		pair := rng.Perm(n)[:2]
		i, j := min(pair[0], pair[1]), max(pair[0], pair[1])
		nums[i] = -399 + 4*rng.Intn(200)
		nums[j] = -399 + 4*rng.Intn(200)
		gotI, gotJ, err := TwoSum(nums, nums[i]+nums[j])
		if err != nil || gotI != i || gotJ != j {
			t.Fatalf("TwoSum(%v, %d) = (%d, %d, %v), want (%d, %d, nil)",
				nums, nums[i]+nums[j], gotI, gotJ, err, i, j)
		}
	}
}

func TestSuitePairInTheMiddleIsFast(t *testing.T) {
	const n = 100_000
	nums := make([]int, n)
	for k := range nums {
		nums[k] = 2 * k
	}
	i, j := n/3, 2*n/3
	nums[i], nums[j] = 1e9+1, 1e9+3 // the only odd values
	started := time.Now()
	gotI, gotJ, err := TwoSum(nums, 2e9+4)
	elapsed := time.Since(started)
	if err != nil || gotI != i || gotJ != j {
		t.Fatalf("TwoSum = (%d, %d, %v), want (%d, %d, nil)", gotI, gotJ, err, i, j)
	}
	if elapsed >= timeLimit {
		t.Errorf("took %v - aim for O(n)", elapsed)
	}
}
