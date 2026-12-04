//go:build suite

package a13

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"
	"time"
)

const timeLimit = time.Second

type graphT = map[string]map[string]int

func routeCost(graph graphT, path []string) int {
	total := 0
	for i := 1; i < len(path); i++ {
		total += graph[path[i-1]][path[i]]
	}
	return total
}

func TestSuiteEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		graph    graphT
		wantCost int
		wantPath []string
	}{
		{"the cheapest first edge doesn't lead to the cheapest route",
			graphT{"S": {"A": 1, "B": 2}, "A": {"G": 10}, "B": {"G": 1}}, 3, []string{"S", "B", "G"}},
		{"fewest edges isn't cheapest",
			graphT{"S": {"G": 10, "A": 1}, "A": {"B": 1}, "B": {"G": 1}}, 3, []string{"S", "A", "B", "G"}},
		{"a node first reached expensively must be relaxed when a cheaper way appears",
			graphT{"S": {"A": 5, "B": 1}, "B": {"A": 1}, "A": {"G": 1}}, 3, []string{"S", "B", "A", "G"}},
		{"stop when the goal is settled, not when it's first discovered",
			graphT{"S": {"G": 10, "A": 1}, "A": {"G": 1}}, 2, []string{"S", "A", "G"}},
		{"zero-cost edges",
			graphT{"S": {"A": 0}, "A": {"G": 0}}, 0, []string{"S", "A", "G"}},
		{"cycles don't loop forever",
			graphT{"S": {"A": 1}, "A": {"S": 1, "G": 5}}, 6, []string{"S", "A", "G"}},
		{"zero-cost cycles don't loop forever",
			graphT{"S": {"A": 0}, "A": {"S": 0, "G": 1}}, 1, []string{"S", "A", "G"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cost, path, ok := ShortestPath(tt.graph, "S", "G")
			if !ok || cost != tt.wantCost || !slices.Equal(path, tt.wantPath) {
				t.Errorf("ShortestPath = (%d, %v, %v), want (%d, %v, true)", cost, path, ok, tt.wantCost, tt.wantPath)
			}
		})
	}
}

func TestSuiteUnreachable(t *testing.T) {
	tests := []struct {
		name        string
		graph       graphT
		start, goal string
	}{
		{"edges are directed", graphT{"A": {"B": 1}}, "B", "A"},
		{"the start has no outgoing edges", graphT{"A": {"B": 1}}, "C", "A"},
		{"the goal isn't in the graph at all", graphT{"A": {"B": 1}}, "A", "Z"},
		{"empty graph", graphT{}, "A", "B"},
		{"nil graph", nil, "A", "B"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cost, path, ok := ShortestPath(tt.graph, tt.start, tt.goal)
			if ok || cost != 0 || len(path) != 0 {
				t.Errorf("ShortestPath = (%d, %v, %v), want (0, [], false)", cost, path, ok)
			}
		})
	}
}

func TestSuiteStartEqualsGoalOutsideTheGraph(t *testing.T) {
	cost, path, ok := ShortestPath(graphT{}, "X", "X")
	if !ok || cost != 0 || !slices.Equal(path, []string{"X"}) {
		t.Errorf("ShortestPath = (%d, %v, %v), want (0, [X], true)", cost, path, ok)
	}
}

func TestSuiteTiesReturnAnyCheapestRoute(t *testing.T) {
	graph := graphT{"S": {"A": 2, "B": 1}, "A": {"G": 1}, "B": {"G": 2}}
	cost, path, ok := ShortestPath(graph, "S", "G")
	if !ok || cost != 3 {
		t.Fatalf("ShortestPath = (%d, %v, %v), want cost 3", cost, path, ok)
	}
	if !slices.Equal(path, []string{"S", "A", "G"}) && !slices.Equal(path, []string{"S", "B", "G"}) {
		t.Errorf("path = %v, want S-A-G or S-B-G", path)
	}
}

func TestSuiteDoesNotMutateInput(t *testing.T) {
	graph := graphT{"A": {"B": 4, "C": 2}, "B": {"D": 5}, "C": {"B": 1, "D": 8}}
	before := make(graphT)
	for node, edges := range graph {
		before[node] = maps.Clone(edges)
	}
	ShortestPath(graph, "A", "D")
	ShortestPath(graph, "A", "Z")
	if !maps.EqualFunc(before, graph, maps.Equal) {
		t.Errorf("the graph was mutated: %v, was %v", graph, before)
	}
}

// bellmanFord returns the cheapest cost from start to every reachable node.
func bellmanFord(graph graphT, start string) map[string]int {
	costs := map[string]int{start: 0}
	for range len(graph) + 1 {
		for node, edges := range graph {
			nodeCost, reached := costs[node]
			if !reached {
				continue
			}
			for neighbour, weight := range edges {
				if known, ok := costs[neighbour]; !ok || nodeCost+weight < known {
					costs[neighbour] = nodeCost + weight
				}
			}
		}
	}
	return costs
}

func TestSuiteRandomGraphsMatchBellmanFord(t *testing.T) {
	rng := rand.New(rand.NewPCG(13, 0))
	for range 100 {
		nodes := make([]string, 3+rng.IntN(7))
		for i := range nodes {
			nodes[i] = fmt.Sprintf("n%d", i)
		}
		graph := graphT{}
		for _, node := range nodes {
			graph[node] = map[string]int{}
			for _, i := range rng.Perm(len(nodes))[:rng.IntN(4)] {
				graph[node][nodes[i]] = rng.IntN(10)
			}
		}
		start, goal := nodes[rng.IntN(len(nodes))], nodes[rng.IntN(len(nodes))]
		want, reachable := bellmanFord(graph, start)[goal]
		cost, path, ok := ShortestPath(graph, start, goal)
		if ok != reachable {
			t.Fatalf("ShortestPath(%v, %q, %q) ok = %v, want %v", graph, start, goal, ok, reachable)
		}
		if !reachable {
			if len(path) != 0 {
				t.Errorf("path = %v, want empty for %v, %q, %q", path, graph, start, goal)
			}
			continue
		}
		if cost != want {
			t.Fatalf("ShortestPath(%v, %q, %q) cost = %d, want %d", graph, start, goal, cost, want)
		}
		if path[0] != start || path[len(path)-1] != goal || routeCost(graph, path) != cost {
			t.Errorf("path %v is not a route from %q to %q of cost %d in %v", path, start, goal, cost, graph)
		}
	}
}

func TestSuiteLargeGridIsFast(t *testing.T) {
	const size = 200
	key := func(row, col int) string { return fmt.Sprintf("%d,%d", row, col) }
	graph := graphT{}
	for row := range size {
		for col := range size {
			edges := map[string]int{}
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				r, c := row+d[0], col+d[1]
				if 0 <= r && r < size && 0 <= c && c < size {
					edges[key(r, c)] = 1
				}
			}
			graph[key(row, col)] = edges
		}
	}
	started := time.Now()
	cost, path, ok := ShortestPath(graph, key(0, 0), key(size-1, size-1))
	elapsed := time.Since(started)
	if !ok || cost != 2*(size-1) {
		t.Fatalf("ShortestPath = (%d, _, %v), want (%d, _, true)", cost, ok, 2*(size-1))
	}
	if routeCost(graph, path) != cost {
		t.Errorf("the route's cost is %d, want %d", routeCost(graph, path), cost)
	}
	if elapsed >= timeLimit {
		t.Errorf("took %v - use a priority queue", elapsed)
	}
}

func TestSuiteLongChainIsFast(t *testing.T) {
	const n = 100_000
	graph := make(graphT, n)
	want := make([]string, n+1)
	for i := range n {
		graph[strconv.Itoa(i)] = map[string]int{strconv.Itoa(i + 1): 1}
		want[i] = strconv.Itoa(i)
	}
	want[n] = strconv.Itoa(n)
	started := time.Now()
	cost, path, ok := ShortestPath(graph, "0", strconv.Itoa(n))
	elapsed := time.Since(started)
	if !ok || cost != n {
		t.Fatalf("ShortestPath = (%d, _, %v), want (%d, _, true)", cost, ok, n)
	}
	if !slices.Equal(path, want) {
		t.Error("the route is not the whole chain in order")
	}
	if elapsed >= timeLimit {
		t.Errorf("took %v - rebuild the route iteratively", elapsed)
	}
}
