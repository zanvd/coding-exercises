// Package a13 is A13 — Cheapest route: reference solution.
package a13

import (
	"container/heap"
	"slices"
)

type entry struct {
	node string
	cost int
}

// minHeap is a container/heap min-heap of entries ordered by cost.
type minHeap []entry

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i].cost < h[j].cost }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(x any)        { *h = append(*h, x.(entry)) }
func (h *minHeap) Pop() any {
	old := *h
	last := old[len(old)-1]
	*h = old[:len(old)-1]
	return last
}

// ShortestPath returns the cheapest cost and the route from start to goal. If goal is
// unreachable it returns ok == false and a nil path.
//
// Dijkstra with predecessor links: O((V + E) log V) time, O(V) space.
func ShortestPath(graph map[string]map[string]int, start, goal string) (cost int, path []string, ok bool) {
	if start == goal {
		return 0, []string{start}, true
	}

	distances := map[string]int{start: 0}
	previous := map[string]string{}
	queue := &minHeap{{start, 0}}

	for queue.Len() > 0 {
		current := heap.Pop(queue).(entry)
		if current.node == goal {
			break
		}
		if current.cost > distances[current.node] { // stale entry, a cheaper one was already handled
			continue
		}
		for neighbour, weight := range graph[current.node] {
			candidate := current.cost + weight
			if known, seen := distances[neighbour]; !seen || candidate < known {
				distances[neighbour] = candidate
				previous[neighbour] = current.node
				heap.Push(queue, entry{neighbour, candidate})
			}
		}
	}

	total, reached := distances[goal]
	if !reached {
		return 0, nil, false
	}
	route := []string{goal}
	for route[len(route)-1] != start {
		route = append(route, previous[route[len(route)-1]])
	}
	slices.Reverse(route)
	return total, route, true
}
