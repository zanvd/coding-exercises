// Package a14 is A14 — Course order: reference solution.
package a14

// CourseOrder returns any valid topological order, or nil when no order exists.
//
// Kahn's algorithm, iterative so long chains are safe: O(V + E) time and space.
func CourseOrder(n int, prereqs [][2]int) []int {
	dependants := make([][]int, n)
	inDegree := make([]int, n)
	for _, p := range prereqs {
		course, prereq := p[0], p[1]
		dependants[prereq] = append(dependants[prereq], course)
		inDegree[course]++
	}

	// order doubles as the queue: order[head:] holds the courses that are ready.
	order := make([]int, 0, n)
	for course := range n {
		if inDegree[course] == 0 {
			order = append(order, course)
		}
	}
	for head := 0; head < len(order); head++ {
		for _, dependant := range dependants[order[head]] {
			inDegree[dependant]--
			if inDegree[dependant] == 0 {
				order = append(order, dependant)
			}
		}
	}

	if len(order) != n {
		return nil
	}
	return order
}
