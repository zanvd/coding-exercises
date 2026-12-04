/** A7 — Longest unique run: reference solution. */

/**
 * Returns the length of the longest substring without repeated characters.
 *
 * Sliding window with last-seen positions: O(n) time, O(alphabet) space.
 */
export function longestUniqueSubstring(s: string): number {
  const lastSeen = new Map<string, number>();
  let left = 0;
  let best = 0;
  let right = 0; // the index in characters (code points), not in UTF-16 code units
  for (const char of s) {
    const previous = lastSeen.get(char);
    if (previous !== undefined && previous >= left) {
      left = previous + 1;
    }
    lastSeen.set(char, right);
    best = Math.max(best, right - left + 1);
    right++;
  }
  return best;
}
