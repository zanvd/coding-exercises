import { expect, test } from "vitest";

import { topKFrequent } from "./a08.ts";

const TIME_LIMIT = 1.0;

function bruteForce(nums: number[], k: number): number[] {
  const counts = new Map<number, number>();
  for (const n of nums) {
    counts.set(n, (counts.get(n) ?? 0) + 1);
  }
  return [...counts.keys()].sort((a, b) => counts.get(b)! - counts.get(a)! || a - b).slice(0, k);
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
  // All tied: the smallest values win.
  [[4, 3, 2, 1], 2, [1, 2]],
  // Ties are broken by value, not by first appearance.
  [[5, 3, 5, 3], 2, [3, 5]],
  [[9, 9, 1, 1, 5], 1, [1]],
  // Numeric order, not string order.
  [[10, 9, 10, 9], 2, [9, 10]],
  [[-1, 2, -1, 2, 3], 2, [-1, 2]],
  [[-5, 3, 3, -5, 0], 3, [-5, 3, 0]],
  // Count first, then value.
  [[1, 2, 2, 3, 3, 3], 3, [3, 2, 1]],
  [[0, 0, 0], 1, [0]],
])("edge case topKFrequent(%j, %d) is %j", (nums, k, expected) => {
  expect(topKFrequent(nums, k)).toEqual(expected);
});

test("does not mutate input", () => {
  const nums = [3, 1, 2, 2, 3, 1];
  topKFrequent(nums, 2);
  expect(nums, "input was mutated").toEqual([3, 1, 2, 2, 3, 1]);
});

test("random lists match brute force", () => {
  const random = seededRandom(8);
  for (let n = 0; n < 300; n++) {
    const nums = Array.from({ length: 1 + Math.floor(random() * 30) }, () => Math.floor(random() * 13) - 6);
    const k = 1 + Math.floor(random() * new Set(nums).size);
    expect(topKFrequent(nums, k), JSON.stringify([nums, k])).toEqual(bruteForce(nums, k));
  }
});

test("many distinct values is fast", () => {
  // Counting every distinct value with a filter over nums is O(n * distinct).
  const random = seededRandom(80);
  const nums = Array.from({ length: 200_000 }, () => Math.floor(random() * 50_000));
  const expected = bruteForce(nums, 10);
  const started = performance.now();
  const result = topKFrequent(nums, 10);
  const elapsed = (performance.now() - started) / 1000;
  expect(result).toEqual(expected);
  expect(elapsed, `took ${elapsed.toFixed(3)}s - count in one pass`).toBeLessThan(TIME_LIMIT);
});
