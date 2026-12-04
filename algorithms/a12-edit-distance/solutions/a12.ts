/** A12 — Edit distance: reference solution. */

/**
 * Returns the Levenshtein distance between a and b.
 *
 * One-row dynamic programming over the longer string: O(n × m) time, O(min(n, m)) space.
 * Characters are code points, so a character outside the BMP counts as one.
 */
export function editDistance(a: string, b: string): number {
  if (a.length < b.length) {
    [a, b] = [b, a];
  }

  // b is the shorter string, so every row has chars.length + 1 entries.
  const chars = Array.from(b, (c) => c.codePointAt(0)!);
  let prev = Array.from({ length: chars.length + 1 }, (_, j) => j);
  let cur = new Array<number>(chars.length + 1);
  let i = 0;
  for (const charA of a) {
    const codeA = charA.codePointAt(0)!;
    i++;
    cur[0] = i;
    for (let j = 1; j <= chars.length; j++) {
      cur[j] = codeA === chars[j - 1] ? prev[j - 1] : 1 + Math.min(prev[j - 1], prev[j], cur[j - 1]);
    }
    [prev, cur] = [cur, prev];
  }
  return prev[chars.length];
}
