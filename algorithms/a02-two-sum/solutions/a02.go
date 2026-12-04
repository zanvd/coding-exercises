// Package a02 is A2 — Two sum: reference solution.
package a02

import "errors"

// TwoSum returns indices (i, j), i < j, of the pair summing to target.
//
// One pass with a value-to-index map: O(n) time, O(n) space.
func TwoSum(nums []int, target int) (i, j int, err error) {
	seen := make(map[int]int, len(nums))
	for index, value := range nums {
		if first, ok := seen[target-value]; ok {
			return first, index, nil
		}
		seen[value] = index
	}
	return 0, 0, errors.New("no valid pair")
}
