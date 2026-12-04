import { expect, test } from "vitest";

import { maxProfit } from "./a03.ts";

const TIME_LIMIT = 1.0;

test.each([
  [[5], 0],
  [[5, 5, 5], 0],
  [[0, 0], 0],
  [[1, 2], 1],
  [[2, 1], 0],
  // The global minimum comes after the global maximum.
  [[2, 10, 1, 3], 8],
  [[3, 8, 1, 2], 5],
  // One trade only: summing every rise is wrong.
  [[1, 5, 3, 6], 5],
  [[1, 2, 1, 2, 1, 2], 1],
  // The best trade starts at a later, lower minimum.
  [[4, 6, 1, 9], 8],
  [[10 ** 12, 1, 10 ** 12], 10 ** 12 - 1],
])("edge case maxProfit(%j) is %s", (prices, expected) => {
  expect(maxProfit(prices)).toBe(expected);
});

test("does not mutate input", () => {
  const prices = [7, 1, 5, 3, 6, 4];
  maxProfit(prices);
  expect(prices, "input was mutated").toEqual([7, 1, 5, 3, 6, 4]);
});

test("random arrays match brute force", () => {
  const rng = mulberry32(3);
  for (let round = 0; round < 300; round++) {
    const prices = Array.from({ length: Math.floor(rng() * 26) }, () => Math.floor(rng() * 51));
    expect(maxProfit(prices), JSON.stringify(prices)).toBe(bruteForce(prices));
  }
});

test("large input is fast", () => {
  const n = 1_000_000;
  const prices = Array.from({ length: n }, (_, i) => (i * 7919) % 100_003);
  const expected = 100_002; // day 0 costs 0 and a later day reaches 100_002
  const started = performance.now();
  const result = maxProfit(prices);
  const elapsed = (performance.now() - started) / 1000;
  expect(result).toBe(expected);
  expect(elapsed, `took ${elapsed.toFixed(3)}s - aim for one O(n) pass`).toBeLessThan(TIME_LIMIT);
});

/** Returns the best profit by trying every buy and sell day. */
function bruteForce(prices: number[]): number {
  let best = 0;
  for (let i = 0; i < prices.length; i++) {
    for (let j = i + 1; j < prices.length; j++) {
      best = Math.max(best, prices[j] - prices[i]);
    }
  }
  return best;
}

/** Returns a seeded random number generator, so a failure can be reproduced. */
function mulberry32(seed: number): () => number {
  return () => {
    seed = (seed + 0x6d2b79f5) | 0;
    let t = Math.imul(seed ^ (seed >>> 15), seed | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 2 ** 32;
  };
}
