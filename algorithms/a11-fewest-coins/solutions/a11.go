// Package a11 is A11 — Fewest coins: reference solution.
package a11

// CoinChange returns the minimum number of coins summing to amount, or -1 if it can't be
// done.
//
// Bottom-up table where fewest[i] is the answer for amount i: O(amount × coins) time,
// O(amount) space.
func CoinChange(coins []int, amount int) int {
	unreachable := amount + 1 // more coins than any real answer can use
	fewest := make([]int, amount+1)
	for i := 1; i <= amount; i++ {
		fewest[i] = unreachable
		for _, coin := range coins {
			if coin <= i {
				fewest[i] = min(fewest[i], fewest[i-coin]+1)
			}
		}
	}
	if fewest[amount] == unreachable {
		return -1
	}
	return fewest[amount]
}
