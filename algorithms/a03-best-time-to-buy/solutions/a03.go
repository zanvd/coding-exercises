// Package a03 is A3 — Best time to buy: reference solution.
package a03

import "math"

// MaxProfit returns the best profit from one buy followed by one later sell.
//
// Track the minimum price so far and the best profit: O(n) time, O(1) space.
func MaxProfit(prices []int) int {
	cheapest := math.MaxInt
	best := 0
	for _, price := range prices {
		if price < cheapest {
			cheapest = price
		} else {
			best = max(best, price-cheapest)
		}
	}
	return best
}
