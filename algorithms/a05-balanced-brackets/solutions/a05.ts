/** A5 — Balanced brackets: reference solution. */

const PAIRS = new Map([
  [")", "("],
  ["]", "["],
  ["}", "{"],
]);
const OPENERS = new Set(PAIRS.values());

/**
 * Returns true if the brackets in s are balanced and properly nested.
 *
 * One left-to-right scan with a stack: O(n) time, O(n) space.
 */
export function isBalanced(s: string): boolean {
  const stack: string[] = [];
  for (const char of s) {
    if (OPENERS.has(char)) {
      stack.push(char);
    } else if (PAIRS.has(char)) {
      if (stack.pop() !== PAIRS.get(char)) {
        return false;
      }
    }
  }
  return stack.length === 0;
}
