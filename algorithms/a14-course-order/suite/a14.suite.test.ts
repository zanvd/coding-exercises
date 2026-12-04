import { expect, test } from "vitest";

import { courseOrder } from "./a14.ts";

const TIME_LIMIT = 1.0;

type Prereqs = [number, number][];

/** Returns true if order is a permutation of 0..n-1 that puts every prerequisite before its course. */
function isValidOrder(n: number, prereqs: Prereqs, order: number[]): boolean {
  if (order.length !== n || [...order].sort((a, b) => a - b).some((course, i) => course !== i)) {
    return false;
  }
  const pos = new Map(order.map((course, i) => [course, i]));
  return prereqs.every(([course, prereq]) => pos.get(prereq)! < pos.get(course)!);
}

/** Returns a deterministic generator of numbers in [0, 1) (mulberry32). */
function seededRandom(seed: number): () => number {
  return () => {
    seed = (seed + 0x6d2b79f5) | 0;
    let t = Math.imul(seed ^ (seed >>> 15), 1 | seed);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 2 ** 32;
  };
}

/** Returns edges that all point forward along a hidden random order of the courses. */
function randomDag(random: () => number, n: number, edges: number): Prereqs {
  const hidden = Array.from({ length: n }, (_, i) => i);
  for (let i = n - 1; i > 0; i--) {
    const j = Math.floor(random() * (i + 1));
    [hidden[i], hidden[j]] = [hidden[j], hidden[i]];
  }
  const prereqs: Prereqs = [];
  while (prereqs.length < edges) {
    const a = Math.floor(random() * n);
    const b = Math.floor(random() * n);
    if (a !== b) {
      prereqs.push([hidden[Math.max(a, b)], hidden[Math.min(a, b)]]);
    }
  }
  return prereqs;
}

test.each<[number, Prereqs]>([
  // Repeated pairs must not count twice.
  [2, [[1, 0], [1, 0]]],
  [3, [[2, 0], [2, 1], [2, 0]]],
  // Courses with no prerequisites and no dependants still appear.
  [5, [[1, 0]]],
  // Separate components.
  [6, [[1, 0], [3, 2], [5, 4]]],
  // Numbered against the dependency direction.
  [4, [[0, 1], [1, 2], [2, 3]]],
  // Fan-in and fan-out.
  [6, [[5, 0], [5, 1], [5, 2], [5, 3], [5, 4]]],
  [6, [[1, 0], [2, 0], [3, 0], [4, 0], [5, 0]]],
])("valid order for %i courses and %j", (n, prereqs) => {
  expect(isValidOrder(n, prereqs, courseOrder(n, prereqs))).toBe(true);
});

test.each<[number, Prereqs]>([
  // The cycle is in a component that doesn't contain course 0.
  [4, [[1, 0], [3, 2], [2, 3]]],
  // The cycle is downstream of a valid chain.
  [4, [[1, 0], [2, 1], [3, 2], [1, 3]]],
  // A self-loop among ordinary prerequisites.
  [3, [[1, 0], [2, 2]]],
  [5, [[0, 1], [1, 2], [2, 3], [3, 4], [4, 0]]],
])("cycle among %i courses and %j returns empty", (n, prereqs) => {
  expect(courseOrder(n, prereqs)).toEqual([]);
});

test("no courses", () => {
  expect(courseOrder(0, [])).toEqual([]);
});

test("does not mutate the input", () => {
  const prereqs: Prereqs = [[3, 1], [1, 0], [3, 2], [2, 0]];
  courseOrder(4, prereqs);
  expect(prereqs, "input was mutated").toEqual([[3, 1], [1, 0], [3, 2], [2, 0]]);
});

test("random graphs", () => {
  const random = seededRandom(14);
  for (let i = 0; i < 200; i++) {
    const n = 2 + Math.floor(random() * 11);
    const prereqs = randomDag(random, n, Math.floor(random() * 21));
    expect(isValidOrder(n, prereqs, courseOrder(n, prereqs)), JSON.stringify([n, prereqs])).toBe(true);
    if (prereqs.length > 0) {
      // Adding any existing edge in reverse closes a cycle.
      const [course, prereq] = prereqs[Math.floor(random() * prereqs.length)];
      const cyclic: Prereqs = [...prereqs, [prereq, course]];
      expect(courseOrder(n, cyclic), JSON.stringify([n, cyclic])).toEqual([]);
    }
  }
});

test("long chain numbered backwards", () => {
  const n = 100_000;
  const chain: Prereqs = Array.from({ length: n - 1 }, (_, i) => [i, i + 1]);
  expect(courseOrder(n, chain)).toEqual(Array.from({ length: n }, (_, i) => n - 1 - i));
});

test("long cycle", () => {
  const n = 100_000;
  const cycle: Prereqs = Array.from({ length: n - 1 }, (_, i) => [i + 1, i]);
  cycle.push([0, n - 1]);
  expect(courseOrder(n, cycle)).toEqual([]);
});

test("dense graph is fast", () => {
  const n = 20_000;
  const prereqs = randomDag(seededRandom(140), n, 200_000);
  const started = performance.now();
  const order = courseOrder(n, prereqs);
  const elapsed = (performance.now() - started) / 1000;
  expect(isValidOrder(n, prereqs, order)).toBe(true);
  expect(elapsed, `took ${elapsed.toFixed(3)}s - aim for O(V + E)`).toBeLessThan(TIME_LIMIT);
});
