/** A1 — Clean palindrome: reference solution. */

const ALNUM = /[\p{L}\p{N}]/u;

/**
 * Returns true if s is a palindrome ignoring case and non-alphanumerics.
 *
 * Two indices move inward one character (code point) at a time, skipping ignored characters, so no
 * cleaned copy is built: O(n) time, O(1) extra space.
 */
export function isPalindrome(s: string): boolean {
  let left = 0;
  let right = s.length; // s.slice(left, right) is the part not checked yet
  while (left < right) {
    const l = charAt(s, left);
    if (!ALNUM.test(l)) {
      left += l.length;
      continue;
    }
    const r = charBefore(s, right);
    if (!ALNUM.test(r)) {
      right -= r.length;
      continue;
    }
    if (l !== r && l.toLowerCase() !== r.toLowerCase()) {
      return false;
    }
    left += l.length;
    right -= r.length;
  }
  return true;
}

/** Returns the character that starts at index i: one UTF-16 code unit, or two for a surrogate pair. */
function charAt(s: string, i: number): string {
  return String.fromCodePoint(s.codePointAt(i)!);
}

/** Returns the character that ends just before index end. */
function charBefore(s: string, end: number): string {
  const pair = end >= 2 && s.codePointAt(end - 2)! > 0xffff;
  return s.slice(pair ? end - 2 : end - 1, end);
}
