/** A4 — First occurrence: reference solution. */

/**
 * Returns the index of the first target in the sorted array, or -1.
 *
 * Hand-rolled lower-bound binary search: O(log n) time, O(1) space.
 */
export function firstOccurrence(nums: number[], target: number): number {
  let lo = 0;
  let hi = nums.length;
  while (lo < hi) {
    const mid = (lo + hi) >>> 1;
    if (nums[mid] < target) {
      lo = mid + 1;
    } else {
      hi = mid;
    }
  }
  return lo < nums.length && nums[lo] === target ? lo : -1;
}
