/** A3 — Best time to buy: reference solution. */

/**
 * Returns the best profit from one buy followed by one later sell.
 *
 * Track the minimum price so far and the best profit: O(n) time, O(1) space.
 */
export function maxProfit(prices: number[]): number {
  let cheapest = Infinity;
  let best = 0;
  for (const price of prices) {
    if (price < cheapest) {
      cheapest = price;
    } else if (price - cheapest > best) {
      best = price - cheapest;
    }
  }
  return best;
}
