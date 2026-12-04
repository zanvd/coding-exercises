import { readFileSync } from "node:fs";

import { expect, test } from "vitest";

import { firstOccurrence } from "./a04.ts";

const TIME_LIMIT = 1.0;

test.each([
  [[4], 4, 0],
  [[4], 3, -1],
  [[4], 5, -1],
  [[1, 2, 3, 4, 5], 1, 0],
  [[1, 2, 3, 4, 5], 5, 4],
  [[1, 3, 5], 4, -1],
  [[1, 3, 5], 6, -1],
  [[1, 2, 2, 2, 2, 2, 2], 2, 1],
  [[2, 2, 2, 2, 2, 2, 3], 2, 0],
  [[1, 1, 2, 2, 3, 3], 3, 4],
  [[-5, -3, -3, 0, 0, 0, 7], -3, 1],
  [[-5, -3, -3, 0, 0, 0, 7], 0, 3],
])("edge case firstOccurrence(%j, %j) is %s", (nums, target, expected) => {
  expect(firstOccurrence(nums, target)).toBe(expected);
});

test("does not mutate input", () => {
  const nums = [1, 2, 2, 2, 3];
  firstOccurrence(nums, 2);
  expect(nums, "input was mutated").toEqual([1, 2, 2, 2, 3]);
});

test("random arrays match a linear scan", () => {
  const rng = mulberry32(4);
  for (let round = 0; round < 500; round++) {
    const nums = Array.from({ length: Math.floor(rng() * 21) }, () => Math.floor(rng() * 11) - 5).sort(
      (a, b) => a - b,
    );
    for (let target = -7; target <= 7; target++) {
      expect(firstOccurrence(nums, target), `${JSON.stringify(nums)}, ${target}`).toBe(nums.indexOf(target));
    }
  }
});

test("no library search", () => {
  // The comments are dropped first, as the task's own doc comment names the methods.
  const source = readFileSync(new URL("./a04.ts", import.meta.url), "utf8")
    .replace(/\/\*[\s\S]*?\*\//g, "")
    .replace(/\/\/.*$/gm, "");
  const used = /\.(indexOf|lastIndexOf|findIndex|findLastIndex|find|findLast|includes)\b/.exec(source);
  expect(used, `don't use ${used?.[1]}`).toBeNull();
});

test("long run of duplicates is fast", () => {
  // A search that finds any copy and then walks left is O(n) here.
  const same = new Array<number>(2_000_000).fill(7);
  const started = performance.now();
  for (let i = 0; i < 1000; i++) {
    expect(firstOccurrence(same, 7)).toBe(0);
  }
  const elapsed = (performance.now() - started) / 1000;
  expect(elapsed, `took ${elapsed.toFixed(3)}s - aim for O(log n)`).toBeLessThan(TIME_LIMIT);
});

test("absent target is fast", () => {
  const evens = Array.from({ length: 2_000_000 }, (_, i) => 2 * i);
  const started = performance.now();
  for (let target = 1; target < 2001; target += 2) {
    expect(firstOccurrence(evens, target)).toBe(-1);
  }
  const elapsed = (performance.now() - started) / 1000;
  expect(elapsed, `took ${elapsed.toFixed(3)}s - aim for O(log n)`).toBeLessThan(TIME_LIMIT);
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
