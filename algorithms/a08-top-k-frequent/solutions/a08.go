// Package a08 is A8 — Top-k frequent: reference solution.
package a08

import (
	"cmp"
	"container/heap"
)

// TopKFrequent returns the k most frequent values, ties broken by smaller value.
//
// Count, then select k with a bounded heap: O(n log k) time, O(n) space.
func TopKFrequent(nums []int, k int) []int {
	counts := map[int]int{}
	for _, n := range nums {
		counts[n]++
	}

	// The heap keeps the k best entries seen so far, with the worst of them at the root.
	h := &entryHeap{}
	for value, count := range counts {
		heap.Push(h, entry{value, count})
		if h.Len() > k {
			heap.Pop(h)
		}
	}

	// Popping yields worst first, so fill the result from the back.
	result := make([]int, h.Len())
	for i := len(result) - 1; i >= 0; i-- {
		result[i] = heap.Pop(h).(entry).value
	}
	return result
}

type entry struct{ value, count int }

// worse reports whether e ranks below other: fewer occurrences, or a larger value on a tie.
func (e entry) worse(other entry) bool {
	return cmp.Or(cmp.Compare(e.count, other.count), cmp.Compare(other.value, e.value)) < 0
}

// entryHeap is a min-heap by rank, so its root is the worst entry.
type entryHeap []entry

func (h entryHeap) Len() int           { return len(h) }
func (h entryHeap) Less(i, j int) bool { return h[i].worse(h[j]) }
func (h entryHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *entryHeap) Push(x any)        { *h = append(*h, x.(entry)) }
func (h *entryHeap) Pop() any {
	old := *h
	last := old[len(old)-1]
	*h = old[:len(old)-1]
	return last
}
