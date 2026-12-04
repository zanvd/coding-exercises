// Package a04 is A4 — First occurrence: reference solution.
package a04

// FirstOccurrence returns the index of the first target in the sorted slice, or -1.
//
// Hand-rolled lower-bound binary search: O(log n) time, O(1) space.
func FirstOccurrence(nums []int, target int) int {
	lo, hi := 0, len(nums) // the answer is in [lo, hi]
	for lo < hi {
		mid := lo + (hi-lo)/2
		if nums[mid] < target {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < len(nums) && nums[lo] == target {
		return lo
	}
	return -1
}
