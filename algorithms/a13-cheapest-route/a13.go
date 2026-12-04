// Package a13 is A13 — Cheapest route.
//
// Find the cheapest directed route between two nodes with non-negative edge costs.
// Return the total cost and the path, or ok == false when the goal is unreachable.
package a13

// ShortestPath returns the cheapest cost and the route from start to goal. The graph maps
// each node to its neighbours and the cost of the edge to each. If goal is unreachable it
// returns ok == false and a nil path.
func ShortestPath(graph map[string]map[string]int, start, goal string) (cost int, path []string, ok bool) {
	panic("implement ShortestPath")
}
