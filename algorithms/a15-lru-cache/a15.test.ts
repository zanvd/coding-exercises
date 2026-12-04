import { expect, test } from "vitest";

import { LRUCache } from "./a15.ts";

const TIME_LIMIT = 1.0;

test("eviction and use order", () => {
  const c = new LRUCache<number, number>(2);
  c.put(1, 1);
  c.put(2, 2);
  expect(c.get(1)).toBe(1); // 1 is now most recently used
  c.put(3, 3); // evicts 2
  expect(c.get(2)).toBe(-1);
  c.put(4, 4); // evicts 1
  expect(c.get(1)).toBe(-1);
  expect(c.get(3)).toBe(3);
  expect(c.get(4)).toBe(4);
  c.put(3, 30); // an update counts as a use
  c.put(5, 5); // evicts 4
  expect(c.get(4)).toBe(-1);
  expect(c.get(3)).toBe(30);
  expect(c.get(5)).toBe(5);
  expect(c.size).toBe(2);
});

test("capacity one", () => {
  const one = new LRUCache<string, number>(1);
  one.put("a", 1);
  one.put("b", 2);
  expect(one.get("a")).toBe(-1);
  expect(one.get("b")).toBe(2);
});

test("many operations are fast", () => {
  const big = new LRUCache<number, number>(1000);
  let seed = 0;
  const started = performance.now();
  for (let i = 0; i < 200_000; i++) {
    seed = (Math.imul(seed, 1103515245) + 12345) >>> 0;
    const k = seed % 5000;
    if (i % 2) {
      big.put(k, i);
    } else {
      big.get(k);
    }
  }
  const elapsed = (performance.now() - started) / 1000;
  expect(big.size).toBe(1000);
  expect(elapsed, `took ${elapsed.toFixed(3)}s - aim for O(1) per operation`).toBeLessThan(TIME_LIMIT);
});
