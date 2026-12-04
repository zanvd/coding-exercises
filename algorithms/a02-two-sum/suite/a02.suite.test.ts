import { expect, test } from "vitest";

import { twoSum } from "./a02.ts";

const TIME_LIMIT = 1.0;

test.each([
  // Half of the target appears once: it must not be paired with itself.
  [[4, 3, 5], 8, [1, 2]],
  [[1, 4, 6, 4], 8, [1, 3]],
  // The pair is far apart, not adjacent.
  [[1, 5, 9, 3], 4, [0, 3]],
  [[0, 4, 3, 0], 0, [0, 3]],
  [[-3, 4, 3, 90], 0, [0, 2]],
  [[5, -10, 7, 20], 10, [1, 3]],
  [[10 ** 12, 7, -(10 ** 12) + 1], 1, [0, 2]],
])("edge case twoSum(%j, %j) is %j", (nums, target, expected) => {
  expect(twoSum(nums, target)).toEqual(expected);
});

test("returns a pair", () => {
  const result = twoSum([2, 7, 11, 15], 9);
  expect(Array.isArray(result)).toBe(true);
  expect(result).toHaveLength(2);
});

test("does not mutate input", () => {
  const nums = [15, 11, 7, 2];
  twoSum(nums, 9);
  expect(nums, "input was mutated").toEqual([15, 11, 7, 2]);
});

test("random arrays match the planted pair", () => {
  const rng = mulberry32(2);
  for (let round = 0; round < 300; round++) {
    const n = randInt(rng, 2, 30);
    // Distinct multiples of 4 plus two values that are 1 mod 4: only those two sum to 2 mod 4, so the answer is
    // unique.
    const nums = sample(rng, range(-400, 400, 4), n);
    const [i, j] = sample(rng, range(0, n, 1), 2).sort((a, b) => a - b);
    nums[i] = -399 + 4 * randInt(rng, 0, 199);
    nums[j] = -399 + 4 * randInt(rng, 0, 199);
    expect(twoSum(nums, nums[i] + nums[j]), JSON.stringify(nums)).toEqual([i, j]);
  }
});

test("pair in the middle is fast", () => {
  const n = 100_000;
  const nums = Array.from({ length: n }, (_, i) => 2 * i);
  const i = Math.floor(n / 3);
  const j = Math.floor((2 * n) / 3);
  nums[i] = 10 ** 9 + 1; // the only odd values
  nums[j] = 10 ** 9 + 3;
  const started = performance.now();
  const result = twoSum(nums, 2 * 10 ** 9 + 4);
  const elapsed = (performance.now() - started) / 1000;
  expect(result).toEqual([i, j]);
  expect(elapsed, `took ${elapsed.toFixed(3)}s - aim for O(n)`).toBeLessThan(TIME_LIMIT);
});

/** Returns a seeded random number generator, so a failure can be reproduced. */
function mulberry32(seed: number): () => number {
  return () => {
    seed = (seed + 0x6d2b79f5) | 0;
    let t = Math.imul(seed ^ (seed >>> 15), seed | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 2 ** 32;
  };
}

/** Returns a random integer from lo to hi, both included. */
function randInt(rng: () => number, lo: number, hi: number): number {
  return lo + Math.floor(rng() * (hi - lo + 1));
}

/** Returns the integers from lo up to but excluding hi, step apart. */
function range(lo: number, hi: number, step: number): number[] {
  const values: number[] = [];
  for (let v = lo; v < hi; v += step) {
    values.push(v);
  }
  return values;
}

/** Returns k distinct random items of values, in random order. */
function sample(rng: () => number, values: number[], k: number): number[] {
  const pool = [...values];
  for (let i = 0; i < k; i++) {
    const pick = randInt(rng, i, pool.length - 1);
    [pool[i], pool[pick]] = [pool[pick], pool[i]];
  }
  return pool.slice(0, k);
}
