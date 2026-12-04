import { expect, test } from "vitest";

import { courseOrder } from "./a14.ts";

/** Returns true if order is a permutation of 0..n-1 that puts every prerequisite before its course. */
function isValidOrder(n: number, prereqs: [number, number][], order: number[]): boolean {
  if (order.length !== n || [...order].sort((a, b) => a - b).some((course, i) => course !== i)) {
    return false;
  }
  const pos = new Map(order.map((course, i) => [course, i]));
  return prereqs.every(([course, prereq]) => pos.get(prereq)! < pos.get(course)!);
}

test("simple chain", () => {
  expect(courseOrder(2, [[1, 0]])).toEqual([0, 1]);
});

test("diamond returns a valid order", () => {
  const prereqs: [number, number][] = [[1, 0], [2, 0], [3, 1], [3, 2]];
  expect(isValidOrder(4, prereqs, courseOrder(4, prereqs))).toBe(true);
});

test("two-course cycle returns empty", () => {
  expect(courseOrder(2, [[1, 0], [0, 1]])).toEqual([]);
});

test("no prerequisites", () => {
  expect(courseOrder(3, []).sort()).toEqual([0, 1, 2]);
});

test("self-loop returns empty", () => {
  expect(courseOrder(1, [[0, 0]])).toEqual([]);
});

test("three-course cycle returns empty", () => {
  expect(courseOrder(3, [[1, 0], [2, 1], [1, 2]])).toEqual([]);
});

test("long chain", () => {
  const n = 100_000;
  const chain: [number, number][] = Array.from({ length: n - 1 }, (_, i) => [i + 1, i]);
  expect(isValidOrder(n, chain, courseOrder(n, chain))).toBe(true);
});
