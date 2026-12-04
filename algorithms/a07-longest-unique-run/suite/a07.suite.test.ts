import { expect, test } from "vitest";

import { longestUniqueSubstring } from "./a07.ts";

const TIME_LIMIT = 1.0;

function bruteForce(s: string): number {
  const chars = [...s];
  let best = 0;
  for (let i = 0; i < chars.length; i++) {
    for (let j = i; j < chars.length; j++) {
      if (new Set(chars.slice(i, j + 1)).size === j - i + 1) {
        best = Math.max(best, j - i + 1);
      }
    }
  }
  return best;
}

/** Returns a deterministic generator of floats in [0, 1) (mulberry32). */
function seededRandom(seed: number): () => number {
  let state = seed;
  return () => {
    state = (state + 0x6d2b79f5) | 0;
    let t = Math.imul(state ^ (state >>> 15), 1 | state);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 2 ** 32;
  };
}

test.each([
  ["a", 1],
  ["abcdef", 6],
  ["aab", 2],
  ["cdd", 2],
  ["abcb", 3],
  ["anviaj", 5],
  // The left edge must never move backwards.
  ["tmmzuxt", 5],
  ["abcbda", 4],
  // Every character counts, including spaces and case.
  ["a b c", 3],
  ["aA", 2],
  ["  ", 1],
  // Characters outside the BMP are two UTF-16 code units, a surrogate pair, and still one character.
  ["😀😀a😀", 2],
  ["😀🙂😀", 2],
  ["😀🙂😃", 3],
])("edge case longestUniqueSubstring(%j) is %d", (s, expected) => {
  expect(longestUniqueSubstring(s)).toBe(expected);
});

test("random strings match brute force", () => {
  const random = seededRandom(7);
  for (let n = 0; n < 500; n++) {
    const length = Math.floor(random() * 21);
    const s = Array.from({ length }, () => "abcde"[Math.floor(random() * 5)]).join("");
    expect(longestUniqueSubstring(s), s).toBe(bruteForce(s));
  }
});

test("wide window is fast", () => {
  // Scanning the current window for each new character is O(n * window), even with a fast built-in search.
  // The surrogate range is skipped, so that neighbouring characters never merge into a pair.
  const s = Array.from({ length: 300_000 }, (_, i) => String.fromCodePoint(i < 0xd800 ? i : i + 0x800))
    .join("")
    .repeat(2);
  const started = performance.now();
  const result = longestUniqueSubstring(s);
  const elapsed = (performance.now() - started) / 1000;
  expect(result).toBe(300_000);
  expect(elapsed, `took ${elapsed.toFixed(3)}s - aim for O(n)`).toBeLessThan(TIME_LIMIT);
});
