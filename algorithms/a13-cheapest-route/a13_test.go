package a13

import (
	"slices"
	"testing"
)

var graph = map[string]map[string]int{
	"A": {"B": 4, "C": 2},
	"B": {"D": 5},
	"C": {"B": 1, "D": 8, "E": 10},
	"D": {"E": 2, "F": 6},
	"E": {"F": 2},
	"F": {"H": 3},
	"G": {"A": 1},
}

func TestShortestPath(t *testing.T) {
	tests := []struct {
		start, goal string
		wantCost    int
		wantPath    []string
		wantOK      bool
	}{
		{"A", "F", 12, []string{"A", "C", "B", "D", "E", "F"}, true},
		{"C", "E", 8, []string{"C", "B", "D", "E"}, true},
		{"A", "H", 15, []string{"A", "C", "B", "D", "E", "F", "H"}, true},
		{"A", "A", 0, []string{"A"}, true},
		{"A", "G", 0, nil, false},
	}
	for _, tt := range tests {
		cost, path, ok := ShortestPath(graph, tt.start, tt.goal)
		if cost != tt.wantCost || !slices.Equal(path, tt.wantPath) || ok != tt.wantOK {
			t.Errorf("ShortestPath(graph, %q, %q) = (%d, %v, %v), want (%d, %v, %v)",
				tt.start, tt.goal, cost, path, ok, tt.wantCost, tt.wantPath, tt.wantOK)
		}
	}
}
