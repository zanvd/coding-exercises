import { expect, test } from "vitest";

import { mergeIntervals } from "./a06.ts";

const TIME_LIMIT = 1.0;

test.each([
  [[[3, 7]], [[3, 7]]],
  [[[3, 3]], [[3, 3]]],
  [[[1, 1], [1, 1]], [[1, 1]]],
  // Adjacent integers are not touching.
  [
    [[1, 2], [3, 4]],
    [[1, 2], [3, 4]],
  ],
  // Merges only show up after sorting.
  [[[6, 8], [1, 3], [2, 6]], [[1, 8]]],
  [
    [[4, 5], [1, 4], [0, 0]],
    [[0, 0], [1, 5]],
  ],
  // The merged end is the max, not the last end seen.
  [[[1, 10], [2, 3], [4, 12]], [[1, 12]]],
  [[[1, 4], [1, 2]], [[1, 4]]],
  [[[1, 2], [1, 4]], [[1, 4]]],
  [[[-5, -1], [-2, 3]], [[-5, 3]]],
  [[[0, 0], [0, 5], [5, 5]], [[0, 5]]],
])("edge case mergeIntervals(%j) is %j", (intervals, expected) => {
  expect(mergeIntervals(intervals)).toEqual(expected);
});

test("does not mutate input or inner arrays", () => {
  const data = [[8, 10], [1, 3], [2, 6], [15, 18]];
  const before = structuredClone(data);
  const inner = [...data];
  mergeIntervals(data);
  expect(data, "input was mutated").toEqual(before);
  data.forEach((interval, i) => {
    expect(interval, "input's inner arrays were replaced").toBe(inner[i]);
  });
});

test("result does not alias input", () => {
  const data = [[5, 6], [1, 2]];
  const result = mergeIntervals(data);
  for (const out of result) {
    for (const original of data) {
      expect(out).not.toBe(original);
    }
  }
  result[0][1] = 99;
  expect(data, "changing the result changed the input").toEqual([[5, 6], [1, 2]]);
});

test("random arrays match brute force", () => {
  const rng = mulberry32(6);
  for (let round = 0; round < 300; round++) {
    const intervals = Array.from({ length: Math.floor(rng() * 13) }, () => {
      const start = Math.floor(rng() * 41) - 10;
      return [start, start + Math.floor(rng() * 7)];
    });
    expect(mergeIntervals(intervals), JSON.stringify(intervals)).toEqual(bruteForce(intervals));
  }
});

test("large input is fast", () => {
  const rng = mulberry32(60);
  // Disjoint pairs [4i, 4i + 1] in random order: nothing merges.
  const intervals = Array.from({ length: 100_000 }, (_, i) => [4 * i, 4 * i + 1]);
  for (let i = intervals.length - 1; i > 0; i--) {
    const j = Math.floor(rng() * (i + 1));
    [intervals[i], intervals[j]] = [intervals[j], intervals[i]];
  }
  const started = performance.now();
  const result = mergeIntervals(intervals);
  const elapsed = (performance.now() - started) / 1000;
  expect(result).toHaveLength(100_000);
  expect(result.at(-1)).toEqual([399_996, 399_997]);
  expect(elapsed, `took ${elapsed.toFixed(3)}s - aim for O(n log n)`).toBeLessThan(TIME_LIMIT);
});

/** Returns the merged intervals by marking every covered point. */
function bruteForce(intervals: number[][]): number[][] {
  const covered = new Set<number>();
  for (const [start, end] of intervals) {
    // Doubled coordinates keep touching intervals connected and gaps apart.
    for (let point = 2 * start; point <= 2 * end; point++) {
      covered.add(point);
    }
  }
  const merged: number[][] = [];
  for (const point of [...covered].sort((a, b) => a - b)) {
    const last = merged.at(-1);
    if (last !== undefined && point === last[1] + 1) {
      last[1] = point;
    } else {
      merged.push([point, point]);
    }
  }
  return merged.map(([start, end]) => [Math.floor(start / 2), Math.floor(end / 2)]);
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
