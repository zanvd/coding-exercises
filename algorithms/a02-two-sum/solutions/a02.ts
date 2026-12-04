/** A2 — Two sum: reference solution. */

/**
 * Returns indices [i, j], i < j, of the pair summing to target.
 *
 * One pass with a value-to-index Map: O(n) time, O(n) space.
 */
export function twoSum(nums: number[], target: number): [number, number] {
  const seen = new Map<number, number>();
  for (const [index, value] of nums.entries()) {
    const earlier = seen.get(target - value);
    if (earlier !== undefined) {
      return [earlier, index];
    }
    seen.set(value, index);
  }
  throw new Error("no valid pair");
}
