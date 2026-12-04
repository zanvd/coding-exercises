package a10

import (
	"slices"
	"testing"
)

// equalLevels compares level lists; nil and empty are the same.
func equalLevels(a, b [][]int) bool {
	return slices.EqualFunc(a, b, slices.Equal[[]int])
}

func TestMaxDepth(t *testing.T) {
	t1 := BuildTree([]any{3, 9, 20, nil, nil, 15, 7})
	if got := MaxDepth(t1); got != 3 {
		t.Errorf("MaxDepth(t1) = %d, want 3", got)
	}
	if got := MaxDepth(nil); got != 0 {
		t.Errorf("MaxDepth(nil) = %d, want 0", got)
	}
	t2 := BuildTree([]any{1, 2, nil, 3, nil, 4})
	if got := MaxDepth(t2); got != 4 {
		t.Errorf("MaxDepth(t2) = %d, want 4", got)
	}
}

func TestLevelOrder(t *testing.T) {
	tests := []struct {
		name string
		root *TreeNode
		want [][]int
	}{
		{"t1", BuildTree([]any{3, 9, 20, nil, nil, 15, 7}), [][]int{{3}, {9, 20}, {15, 7}}},
		{"nil", nil, [][]int{}},
		{"skewed chain", BuildTree([]any{1, 2, nil, 3, nil, 4}), [][]int{{1}, {2}, {3}, {4}}},
	}
	for _, tt := range tests {
		if got := LevelOrder(tt.root); !equalLevels(got, tt.want) {
			t.Errorf("%s: LevelOrder = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestLevelOrderCompleteTree(t *testing.T) {
	t3 := BuildTree([]any{1, 2, 3, 4, 5, 6, 7})
	want := [][]int{{1}, {2, 3}, {4, 5, 6, 7}}
	if got := LevelOrder(t3); !equalLevels(got, want) {
		t.Errorf("LevelOrder = %v, want %v", got, want)
	}
}
