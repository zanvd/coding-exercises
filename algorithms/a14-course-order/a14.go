// Package a14 is A14 — Course order.
//
// Return a valid order for courses 0..n-1 given {course, prereq} pairs, or nil if the
// prerequisites contain a cycle.
package a14

// CourseOrder returns any valid topological order, or nil when no order exists. Each
// prereqs entry is a {course, prereq} pair: prereq must come before course.
func CourseOrder(n int, prereqs [][2]int) []int {
	panic("implement CourseOrder")
}
