/** A6 — Merge intervals: reference solution. */

/**
 * Returns merged intervals sorted by start, leaving the input untouched.
 *
 * Sort by start, then sweep while extending the last merged interval:
 * O(n log n) time, O(n) space.
 */
export function mergeIntervals(intervals: number[][]): number[][] {
  const merged: number[][] = [];
  for (const [start, end] of intervals.toSorted((a, b) => a[0] - b[0])) {
    const last = merged.at(-1);
    if (last !== undefined && start <= last[1]) {
      last[1] = Math.max(last[1], end);
    } else {
      merged.push([start, end]);
    }
  }
  return merged;
}
