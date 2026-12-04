import { expect, test } from "vitest";

import { coinChange } from "./a11.ts";

const TIME_LIMIT = 1.0;

/** Breadth-first search over remaining amounts: the first hit uses the fewest coins. */
function bruteForce(coins: number[], amount: number): number {
  let frontier = new Set([amount]);
  const seen = new Set(frontier);
  for (let steps = 0; frontier.size > 0; steps++) {
    if (frontier.has(0)) {
      return steps;
    }
    const next = new Set<number>();
    for (const left of frontier) {
      for (const coin of coins) {
        if (left - coin >= 0 && !seen.has(left - coin)) {
          next.add(left - coin);
          seen.add(left - coin);
        }
      }
    }
    frontier = next;
  }
  return -1;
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
  [[], 0, 0],
  [[], 5, -1],
  [[7], 14, 2],
  [[7], 3, -1],
  [[10, 1], 3, 3],
  // Greedy picks too many coins, or gets stuck.
  [[1, 5, 6, 9], 11, 2],
  [[2, 5], 6, 3],
  [[3, 5], 9, 3],
  [[3, 7, 405, 436], 8839, 25],
  // Order and duplicates in the coin list don't matter.
  [[5, 1, 5, 2], 11, 3],
  [[25, 10, 1], 30, 3],
])("edge case coinChange(%j, %d) is %d", (coins, amount, expected) => {
  expect(coinChange(coins, amount)).toBe(expected);
});

test("does not mutate input", () => {
  const coins = [5, 2, 1];
  coinChange(coins, 11);
  expect(coins, "input was mutated").toEqual([5, 2, 1]);
});

test("random cases match brute force", () => {
  const random = seededRandom(11);
  for (let n = 0; n < 200; n++) {
    const pool = Array.from({ length: 29 }, (_, i) => i + 1);
    const coins: number[] = [];
    for (let count = 1 + Math.floor(random() * 4); count > 0; count--) {
      coins.push(...pool.splice(Math.floor(random() * pool.length), 1));
    }
    const amount = Math.floor(random() * 121);
    expect(coinChange(coins, amount), JSON.stringify([coins, amount])).toBe(bruteForce(coins, amount));
  }
});

test("larger amount is fast", () => {
  const started = performance.now();
  const result = coinChange([1, 5, 10, 25, 50, 100], 100_000);
  const elapsed = (performance.now() - started) / 1000;
  expect(result).toBe(1000);
  expect(elapsed, `took ${elapsed.toFixed(3)}s - aim for O(amount x coins)`).toBeLessThan(TIME_LIMIT);
});

test("unreachable large amount is fast", () => {
  const started = performance.now();
  const result = coinChange([4, 6, 10], 99_999); // all even, odd amount
  const elapsed = (performance.now() - started) / 1000;
  expect(result).toBe(-1);
  expect(elapsed, `took ${elapsed.toFixed(3)}s - aim for O(amount x coins)`).toBeLessThan(TIME_LIMIT);
});
