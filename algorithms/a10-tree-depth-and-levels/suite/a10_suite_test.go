//go:build suite

package a10

import (
	"reflect"
	"slices"
	"testing"
)

// suiteEqualLevels compares level lists; nil and empty are the same.
func suiteEqualLevels(a, b [][]int) bool {
	return slices.EqualFunc(a, b, slices.Equal[[]int])
}

func TestSuiteShapes(t *testing.T) {
	tests := []struct {
		name   string
		values []any
		depth  int
		levels [][]int
	}{
		{"single node", []any{42}, 1, [][]int{{42}}},
		{"right-skewed chain", []any{1, nil, 2, nil, 3}, 3, [][]int{{1}, {2}, {3}}},
		{"deeper side on the right", []any{1, 2, 3, nil, nil, 4, nil, 5}, 4, [][]int{{1}, {2, 3}, {4}, {5}}},
		// Gaps inside a level are skipped, not filled.
		{"gap in the middle", []any{1, 2, 3, 4, nil, nil, 5}, 3, [][]int{{1}, {2, 3}, {4, 5}}},
		{"gap at the start", []any{1, 2, 3, nil, 4, 5}, 3, [][]int{{1}, {2, 3}, {4, 5}}},
		// Zero, negative and repeated values are ordinary values.
		{"zero and negative", []any{0, -1, 0, 0}, 3, [][]int{{0}, {-1, 0}, {0}}},
		{"all equal", []any{7, 7, 7, 7, 7, 7, 7}, 3, [][]int{{7}, {7, 7}, {7, 7, 7, 7}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := BuildTree(tt.values)
			if got := MaxDepth(root); got != tt.depth {
				t.Errorf("MaxDepth = %d, want %d", got, tt.depth)
			}
			if got := LevelOrder(root); !suiteEqualLevels(got, tt.levels) {
				t.Errorf("LevelOrder = %v, want %v", got, tt.levels)
			}
		})
	}
}

func TestSuiteDoesNotModifyTheTree(t *testing.T) {
	values := []any{3, 9, 20, nil, nil, 15, 7}
	root := BuildTree(values)
	MaxDepth(root)
	LevelOrder(root)
	if !reflect.DeepEqual(root, BuildTree(values)) {
		t.Error("the tree was modified")
	}
}

func TestSuiteCallsDoNotShareState(t *testing.T) {
	first := LevelOrder(BuildTree([]any{1, 2}))
	second := LevelOrder(BuildTree([]any{3}))
	if want := [][]int{{1}, {2}}; !suiteEqualLevels(first, want) {
		t.Errorf("first = %v, want %v", first, want)
	}
	if want := [][]int{{3}}; !suiteEqualLevels(second, want) {
		t.Errorf("second = %v, want %v", second, want)
	}
	if got := LevelOrder(nil); len(got) != 0 {
		t.Errorf("LevelOrder(nil) = %v, want empty", got)
	}
}

func TestSuiteCompleteTree(t *testing.T) {
	const height = 12
	values := make([]any, 1<<height-1)
	for i := range values {
		values[i] = i
	}
	root := BuildTree(values)
	if got := MaxDepth(root); got != height {
		t.Errorf("MaxDepth = %d, want %d", got, height)
	}
	levels := LevelOrder(root)
	if len(levels) != height {
		t.Fatalf("got %d levels, want %d", len(levels), height)
	}
	for i, level := range levels {
		if len(level) != 1<<i {
			t.Errorf("level %d has %d values, want %d", i, len(level), 1<<i)
		}
	}
	var wantLast []int
	for v := 1<<(height-1) - 1; v < 1<<height-1; v++ {
		wantLast = append(wantLast, v)
	}
	if !slices.Equal(levels[height-1], wantLast) {
		t.Errorf("last level = %v, want %v", levels[height-1], wantLast)
	}
}

func TestSuiteLongSkewedChain(t *testing.T) {
	const depth = 500
	values := []any{0}
	for i := 1; i < depth; i++ {
		values = append(values, i, nil)
	}
	root := BuildTree(values)
	if got := MaxDepth(root); got != depth {
		t.Errorf("MaxDepth = %d, want %d", got, depth)
	}
	var want [][]int
	for i := range depth {
		want = append(want, []int{i})
	}
	if got := LevelOrder(root); !suiteEqualLevels(got, want) {
		t.Errorf("LevelOrder = %v, want %v", got, want)
	}
}
