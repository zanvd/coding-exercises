/** A11 — Fewest coins: reference solution. */

/**
 * Returns the minimum number of coins summing to amount, or -1.
 *
 * Bottom-up DP over amounts: O(amount × coins) time, O(amount) space.
 */
export function coinChange(coins: number[], amount: number): number {
  const fewest = new Float64Array(amount + 1).fill(Infinity);
  fewest[0] = 0;
  for (let current = 1; current <= amount; current++) {
    for (const coin of coins) {
      if (coin <= current) {
        fewest[current] = Math.min(fewest[current], fewest[current - coin] + 1);
      }
    }
  }
  return Number.isFinite(fewest[amount]) ? fewest[amount] : -1;
}
