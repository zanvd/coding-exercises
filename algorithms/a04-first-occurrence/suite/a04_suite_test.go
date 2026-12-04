//go:build suite

package a04

import (
	"go/parser"
	"go/token"
	"math/rand"
	"slices"
	"strconv"
	"testing"
	"time"
)

func TestSuiteEdgeCases(t *testing.T) {
	tests := []struct {
		nums   []int
		target int
		want   int
	}{
		{nil, 4, -1},
		{[]int{4}, 4, 0},
		{[]int{4}, 3, -1},
		{[]int{4}, 5, -1},
		{[]int{1, 2, 3, 4, 5}, 1, 0},
		{[]int{1, 2, 3, 4, 5}, 5, 4},
		{[]int{1, 3, 5}, 4, -1},
		{[]int{1, 3, 5}, 6, -1},
		{[]int{1, 2, 2, 2, 2, 2, 2}, 2, 1},
		{[]int{2, 2, 2, 2, 2, 2, 3}, 2, 0},
		{[]int{1, 1, 2, 2, 3, 3}, 3, 4},
		{[]int{-5, -3, -3, 0, 0, 0, 7}, -3, 1},
		{[]int{-5, -3, -3, 0, 0, 0, 7}, 0, 3},
	}
	for _, tt := range tests {
		if got := FirstOccurrence(tt.nums, tt.target); got != tt.want {
			t.Errorf("FirstOccurrence(%v, %d) = %d, want %d", tt.nums, tt.target, got, tt.want)
		}
	}
}

func TestSuiteDoesNotMutateInput(t *testing.T) {
	nums := []int{1, 2, 2, 2, 3}
	FirstOccurrence(nums, 2)
	if want := []int{1, 2, 2, 2, 3}; !slices.Equal(nums, want) {
		t.Errorf("input was mutated: got %v, want %v", nums, want)
	}
}

func TestSuiteRandomSlicesMatchLinearScan(t *testing.T) {
	rng := rand.New(rand.NewSource(4))
	for range 500 {
		nums := make([]int, rng.Intn(21))
		for i := range nums {
			nums[i] = rng.Intn(11) - 5
		}
		slices.Sort(nums)
		for target := -7; target <= 7; target++ {
			want := slices.Index(nums, target)
			if got := FirstOccurrence(nums, target); got != want {
				t.Fatalf("FirstOccurrence(%v, %d) = %d, want %d", nums, target, got, want)
			}
		}
	}
}

func TestSuiteNoLibrarySearch(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "a04.go", nil, parser.ImportsOnly)
	if err != nil {
		t.Fatalf("parse a04.go: %v", err)
	}
	for _, spec := range file.Imports {
		path, _ := strconv.Unquote(spec.Path.Value)
		if path == "sort" || path == "slices" {
			t.Errorf("don't import %q - write the binary search by hand", path)
		}
	}
}

func TestSuiteLongRunOfDuplicatesIsFast(t *testing.T) {
	// A search that finds any copy and then walks left is O(n) here.
	same := make([]int, 2_000_000)
	for i := range same {
		same[i] = 7
	}
	started := time.Now()
	for range 1000 {
		if got := FirstOccurrence(same, 7); got != 0 {
			t.Fatalf("FirstOccurrence = %d, want 0", got)
		}
	}
	if elapsed := time.Since(started); elapsed >= timeLimit {
		t.Errorf("took %v - aim for O(log n)", elapsed)
	}
}

func TestSuiteAbsentTargetIsFast(t *testing.T) {
	evens := make([]int, 2_000_000)
	for i := range evens {
		evens[i] = 2 * i
	}
	started := time.Now()
	for target := 1; target < 2001; target += 2 {
		if got := FirstOccurrence(evens, target); got != -1 {
			t.Fatalf("FirstOccurrence(evens, %d) = %d, want -1", target, got)
		}
	}
	if elapsed := time.Since(started); elapsed >= timeLimit {
		t.Errorf("took %v - aim for O(log n)", elapsed)
	}
}
