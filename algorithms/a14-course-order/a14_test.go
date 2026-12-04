package a14

import (
	"slices"
	"testing"
)

func isValidOrder(n int, prereqs [][2]int, order []int) bool {
	if len(order) != n {
		return false
	}
	pos := make([]int, n)
	seen := make([]bool, n)
	for i, course := range order {
		if course < 0 || course >= n || seen[course] {
			return false
		}
		seen[course] = true
		pos[course] = i
	}
	for _, p := range prereqs {
		if pos[p[1]] >= pos[p[0]] {
			return false
		}
	}
	return true
}

func TestSimpleChain(t *testing.T) {
	if got, want := CourseOrder(2, [][2]int{{1, 0}}), []int{0, 1}; !slices.Equal(got, want) {
		t.Errorf("CourseOrder = %v, want %v", got, want)
	}
}

func TestDiamondReturnsAValidOrder(t *testing.T) {
	prereqs := [][2]int{{1, 0}, {2, 0}, {3, 1}, {3, 2}}
	if got := CourseOrder(4, prereqs); !isValidOrder(4, prereqs, got) {
		t.Errorf("CourseOrder = %v, not a valid order of %v", got, prereqs)
	}
}

func TestTwoCourseCycleReturnsEmpty(t *testing.T) {
	if got := CourseOrder(2, [][2]int{{1, 0}, {0, 1}}); len(got) != 0 {
		t.Errorf("CourseOrder = %v, want empty", got)
	}
}

func TestNoPrerequisites(t *testing.T) {
	got := CourseOrder(3, nil)
	slices.Sort(got)
	if want := []int{0, 1, 2}; !slices.Equal(got, want) {
		t.Errorf("sorted CourseOrder = %v, want %v", got, want)
	}
}

func TestSelfLoopReturnsEmpty(t *testing.T) {
	if got := CourseOrder(1, [][2]int{{0, 0}}); len(got) != 0 {
		t.Errorf("CourseOrder = %v, want empty", got)
	}
}

func TestThreeCourseCycleReturnsEmpty(t *testing.T) {
	if got := CourseOrder(3, [][2]int{{1, 0}, {2, 1}, {1, 2}}); len(got) != 0 {
		t.Errorf("CourseOrder = %v, want empty", got)
	}
}

func TestLongChain(t *testing.T) {
	const n = 100_000
	chain := make([][2]int, 0, n-1)
	for i := 1; i < n; i++ {
		chain = append(chain, [2]int{i, i - 1})
	}
	if !isValidOrder(n, chain, CourseOrder(n, chain)) {
		t.Error("CourseOrder is not a valid order of the chain")
	}
}
