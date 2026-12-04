import { readFileSync } from "node:fs";

import { describe, expect, test } from "vitest";

import { LRUCache, MapLRUCache } from "./a15.ts";

const TIME_LIMIT = 1.0;

interface Cache<K, V> {
  get(key: K): V | -1;
  put(key: K, value: V): void;
  readonly size: number;
}

type CacheClass = new <K, V>(capacity: number) => Cache<K, V>;

const CACHES: [string, CacheClass][] = [
  ["LRUCache", LRUCache],
  ["MapLRUCache", MapLRUCache],
];

/** Plain array, least recently used first: slow but obviously right. */
class Model<K, V> implements Cache<K, V> {
  private items: [K, V][] = [];

  constructor(private readonly capacity: number) {}

  get(key: K): V | -1 {
    const i = this.items.findIndex(([k]) => k === key);
    if (i < 0) {
      return -1;
    }
    const [item] = this.items.splice(i, 1);
    this.items.push(item);
    return item[1];
  }

  put(key: K, value: V): void {
    this.items = this.items.filter(([k]) => k !== key);
    this.items.push([key, value]);
    if (this.items.length > this.capacity) {
      this.items.shift();
    }
  }

  get size(): number {
    return this.items.length;
  }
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

test("LRUCache uses its own linked list", () => {
  // Only the LRUCache class is checked, as MapLRUCache is meant to use the Map's order. The comments are dropped
  // first, as the task's own doc comment names the Map.
  const source = readFileSync(new URL("./a15.ts", import.meta.url), "utf8")
    .replace(/\/\*[\s\S]*?\*\//g, "")
    .replace(/\/\/.*$/gm, "");
  const body = /^export class LRUCache\b[\s\S]*?^}/m.exec(source)?.[0];
  expect(body, "LRUCache class not found").toBeDefined();
  // Reading the order out of a Map: its iterators, a for...of loop, a spread or Array.from.
  const used = /\.(keys|values|entries|forEach)\s*\(|\bfor\s*\([^)]*\bof\b|\.\.\.|Symbol\.iterator|Array\.from/.exec(
    body as string,
  );
  expect(used, `LRUCache must keep the order in a linked list, not read it from a Map (${used?.[0]})`).toBeNull();
});

describe.each(CACHES)("%s", (_name, CacheOf) => {
  test("starts empty", () => {
    const cache = new CacheOf<string, number>(3);
    expect(cache.size).toBe(0);
    expect(cache.get("missing")).toBe(-1);
  });

  test("a miss does not change the order or the size", () => {
    const cache = new CacheOf<number, number>(2);
    cache.put(1, 1);
    cache.put(2, 2);
    expect(cache.get(99)).toBe(-1);
    expect(cache.size).toBe(2);
    cache.put(3, 3); // 1 is still the least recently used
    expect(cache.get(1)).toBe(-1);
    expect(cache.get(2)).toBe(2);
  });

  test("an update does not grow or evict", () => {
    const cache = new CacheOf<number, number>(2);
    cache.put(1, 1);
    cache.put(2, 2);
    cache.put(1, 10);
    expect(cache.size).toBe(2);
    expect(cache.get(2)).toBe(2);
    expect(cache.get(1)).toBe(10);
  });

  test("repeated update of one key", () => {
    const cache = new CacheOf<string, number>(3);
    for (let value = 0; value < 10; value++) {
      cache.put("a", value);
    }
    expect(cache.size).toBe(1);
    expect(cache.get("a")).toBe(9);
  });

  test("falsy values are stored", () => {
    const cache = new CacheOf<string, unknown>(4);
    cache.put("zero", 0);
    cache.put("empty", "");
    cache.put("null", null);
    cache.put("undefined", undefined);
    expect(cache.get("zero")).toBe(0);
    expect(cache.get("empty")).toBe("");
    expect(cache.get("null")).toBeNull();
    expect(cache.get("undefined")).toBeUndefined();
    expect(cache.size).toBe(4);
  });

  test("any key type", () => {
    const pair = [1, 2];
    const cache = new CacheOf<unknown, string>(4);
    cache.put(pair, "array");
    cache.put("1", "string");
    cache.put(1, "number");
    cache.put(NaN, "NaN");
    expect(cache.get(pair)).toBe("array");
    expect(cache.get("1")).toBe("string");
    expect(cache.get(1)).toBe("number");
    expect(cache.get(NaN)).toBe("NaN");
  });

  test("capacity one: update, then insert", () => {
    const cache = new CacheOf<string, number>(1);
    cache.put("a", 1);
    cache.put("a", 2);
    expect(cache.get("a")).toBe(2);
    cache.put("b", 3);
    expect(cache.get("a")).toBe(-1);
    expect(cache.get("b")).toBe(3);
    expect(cache.size).toBe(1);
  });

  test("instances are independent", () => {
    const first = new CacheOf<string, number>(2);
    const second = new CacheOf<string, number>(2);
    first.put("a", 1);
    expect(second.get("a")).toBe(-1);
    expect(second.size).toBe(0);
  });

  test("random operations match the model", () => {
    const random = seededRandom(15);
    for (const capacity of [1, 2, 3, 5, 8]) {
      const cache = new CacheOf<number, number>(capacity);
      const model = new Model<number, number>(capacity);
      for (let step = 0; step < 2000; step++) {
        const key = Math.floor(random() * capacity * 2);
        if (random() < 0.5) {
          cache.put(key, step);
          model.put(key, step);
        } else {
          expect(cache.get(key), `capacity ${capacity}, step ${step}`).toBe(model.get(key));
        }
        expect(cache.size).toBe(model.size);
      }
    }
  });

  test("large capacity is fast", () => {
    // Moving keys around in a plain array costs O(capacity) per operation.
    const random = seededRandom(150);
    const keys = Array.from({ length: 300_000 }, () => Math.floor(random() * 100_000));
    const cache = new CacheOf<number, number>(50_000);
    const started = performance.now();
    keys.forEach((key, i) => {
      if (i % 2) {
        cache.put(key, i);
      } else {
        cache.get(key);
      }
    });
    const elapsed = (performance.now() - started) / 1000;
    expect(cache.size).toBe(50_000);
    expect(elapsed, `took ${elapsed.toFixed(3)}s - aim for O(1) per operation`).toBeLessThan(TIME_LIMIT);
  });
});
