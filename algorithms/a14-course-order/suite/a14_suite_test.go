//go:build suite

package a14

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

const timeLimit = time.Second

func orderIsValid(n int, prereqs [][2]int, order []int) bool {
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

// randomDAG returns edges that all point forward along a hidden random order of the courses.
func randomDAG(rng *rand.Rand, n, edges int) [][2]int {
	hidden := rng.Perm(n)
	prereqs := make([][2]int, 0, edges)
	for range edges {
		first, second := rng.IntN(n), rng.IntN(n-1)
		if second >= first {
			second++
		}
		if first > second {
			first, second = second, first
		}
		prereqs = append(prereqs, [2]int{hidden[second], hidden[first]})
	}
	return prereqs
}

func TestSuiteValidOrders(t *testing.T) {
	tests := []struct {
		name    string
		n       int
		prereqs [][2]int
	}{
		{"repeated pairs", 2, [][2]int{{1, 0}, {1, 0}}},
		{"repeated pairs among others", 3, [][2]int{{2, 0}, {2, 1}, {2, 0}}},
		{"isolated courses still appear", 5, [][2]int{{1, 0}}},
		{"separate components", 6, [][2]int{{1, 0}, {3, 2}, {5, 4}}},
		{"numbered against the dependency direction", 4, [][2]int{{0, 1}, {1, 2}, {2, 3}}},
		{"fan-in", 6, [][2]int{{5, 0}, {5, 1}, {5, 2}, {5, 3}, {5, 4}}},
		{"fan-out", 6, [][2]int{{1, 0}, {2, 0}, {3, 0}, {4, 0}, {5, 0}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CourseOrder(tt.n, tt.prereqs); !orderIsValid(tt.n, tt.prereqs, got) {
				t.Errorf("CourseOrder(%d, %v) = %v, not a valid order", tt.n, tt.prereqs, got)
			}
		})
	}
}

func TestSuiteCyclesReturnEmpty(t *testing.T) {
	tests := []struct {
		name    string
		n       int
		prereqs [][2]int
	}{
		{"the cycle is in a component that doesn't contain course 0", 4, [][2]int{{1, 0}, {3, 2}, {2, 3}}},
		{"the cycle is downstream of a valid chain", 4, [][2]int{{1, 0}, {2, 1}, {3, 2}, {1, 3}}},
		{"a self-loop among ordinary prerequisites", 3, [][2]int{{1, 0}, {2, 2}}},
		{"a cycle through every course", 5, [][2]int{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 0}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CourseOrder(tt.n, tt.prereqs); len(got) != 0 {
				t.Errorf("CourseOrder(%d, %v) = %v, want empty", tt.n, tt.prereqs, got)
			}
		})
	}
}

func TestSuiteNoCourses(t *testing.T) {
	if got := CourseOrder(0, nil); len(got) != 0 {
		t.Errorf("CourseOrder(0, nil) = %v, want empty", got)
	}
}

func TestSuiteDoesNotMutateInput(t *testing.T) {
	prereqs := [][2]int{{3, 1}, {1, 0}, {3, 2}, {2, 0}}
	before := slices.Clone(prereqs)
	CourseOrder(4, prereqs)
	if !slices.Equal(prereqs, before) {
		t.Errorf("input was mutated: %v, was %v", prereqs, before)
	}
}

func TestSuiteRandomGraphs(t *testing.T) {
	rng := rand.New(rand.NewPCG(14, 0))
	for range 200 {
		n := 2 + rng.IntN(11)
		prereqs := randomDAG(rng, n, rng.IntN(21))
		if got := CourseOrder(n, prereqs); !orderIsValid(n, prereqs, got) {
			t.Fatalf("CourseOrder(%d, %v) = %v, not a valid order", n, prereqs, got)
		}
		if len(prereqs) > 0 {
			// Adding any existing edge in reverse closes a cycle.
			edge := prereqs[rng.IntN(len(prereqs))]
			cyclic := append(slices.Clone(prereqs), [2]int{edge[1], edge[0]})
			if got := CourseOrder(n, cyclic); len(got) != 0 {
				t.Fatalf("CourseOrder(%d, %v) = %v, want empty", n, cyclic, got)
			}
		}
	}
}

func TestSuiteLongChainNumberedBackwards(t *testing.T) {
	const n = 100_000
	chain := make([][2]int, 0, n-1)
	want := make([]int, n)
	for i := range n - 1 {
		chain = append(chain, [2]int{i, i + 1})
	}
	for i := range n {
		want[i] = n - 1 - i
	}
	if got := CourseOrder(n, chain); !slices.Equal(got, want) {
		t.Error("CourseOrder is not the chain in reverse numbering")
	}
}

func TestSuiteLongCycle(t *testing.T) {
	const n = 100_000
	cycle := make([][2]int, 0, n)
	for i := 1; i < n; i++ {
		cycle = append(cycle, [2]int{i, i - 1})
	}
	cycle = append(cycle, [2]int{0, n - 1})
	if got := CourseOrder(n, cycle); len(got) != 0 {
		t.Errorf("CourseOrder returned %d courses, want none", len(got))
	}
}

func TestSuiteDenseGraphIsFast(t *testing.T) {
	rng := rand.New(rand.NewPCG(140, 0))
	const n = 20_000
	prereqs := randomDAG(rng, n, 200_000)
	started := time.Now()
	order := CourseOrder(n, prereqs)
	elapsed := time.Since(started)
	if !orderIsValid(n, prereqs, order) {
		t.Fatal("CourseOrder is not a valid order")
	}
	if elapsed >= timeLimit {
		t.Errorf("took %v - aim for O(V + E)", elapsed)
	}
}
