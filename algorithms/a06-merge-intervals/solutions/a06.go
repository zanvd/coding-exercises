// Package a06 is A6 — Merge intervals: reference solution.
package a06

import (
	"cmp"
	"slices"
)

// MergeIntervals returns merged intervals sorted by start, leaving the input untouched.
//
// Sort a copy of the outer slice by start, then sweep while extending the last merged
// interval: O(n log n) time, O(n) space.
func MergeIntervals(intervals [][]int) [][]int {
	sorted := slices.Clone(intervals)
	slices.SortFunc(sorted, func(a, b []int) int { return cmp.Compare(a[0], b[0]) })
	merged := make([][]int, 0, len(sorted))
	for _, iv := range sorted {
		start, end := iv[0], iv[1]
		if n := len(merged); n > 0 && start <= merged[n-1][1] {
			merged[n-1][1] = max(merged[n-1][1], end)
		} else {
			merged = append(merged, []int{start, end})
		}
	}
	return merged
}
