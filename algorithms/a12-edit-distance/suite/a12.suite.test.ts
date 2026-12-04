import { GCProfiler, type GCProfilerResult, getHeapSpaceStatistics, type HeapSpaceStatistics } from "node:v8";

import { expect, test } from "vitest";

import { editDistance } from "./a12.ts";

const TIME_LIMIT = 2.0;

// V8 allocates every object over about 128 KiB in these spaces.
const LARGE_OBJECT_SPACES = ["new_large_object_space", "large_object_space"];

/** Returns the distance with a full table, the textbook way. */
function fullTable(a: string, b: string): number {
  const table = Array.from({ length: a.length + 1 }, () => new Array<number>(b.length + 1).fill(0));
  for (let i = 0; i <= a.length; i++) {
    for (let j = 0; j <= b.length; j++) {
      if (i === 0 || j === 0) {
        table[i][j] = i + j;
      } else if (a[i - 1] === b[j - 1]) {
        table[i][j] = table[i - 1][j - 1];
      } else {
        table[i][j] = 1 + Math.min(table[i - 1][j - 1], table[i - 1][j], table[i][j - 1]);
      }
    }
  }
  return table[a.length][b.length];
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

test.each([
  ["", "", 0],
  ["abc", "", 3],
  ["a", "b", 1],
  ["a", "A", 1],
  // A swap of neighbours costs two edits, not one.
  ["ab", "ba", 2],
  ["abc", "abcdef", 3],
  ["xyzabc", "abc", 3],
  ["abc", "axc", 1],
  ["sunday", "saturday", 3],
  ["flaw", "lawn", 2],
  // Characters outside the BMP are two UTF-16 code units, a surrogate pair, and still one character.
  ["𝔸", "", 1],
  ["𝔸", "𝔹", 1],
  ["a𝔸b", "ab", 1],
  ["𝔸𝔹", "𝔹𝔸", 2],
])("edge case editDistance(%j, %j) is %i", (a, b, expected) => {
  expect(editDistance(a, b)).toBe(expected);
});

test("random pairs match the full table", () => {
  const random = seededRandom(12);
  const randomString = () => Array.from({ length: Math.floor(random() * 11) }, () => "abc"[Math.floor(random() * 3)]).join("");
  for (let n = 0; n < 300; n++) {
    const a = randomString();
    const b = randomString();
    const expected = fullTable(a, b);
    expect(editDistance(a, b), `${a} -> ${b}`).toBe(expected);
    expect(editDistance(b, a), `${b} -> ${a}`).toBe(expected);
  }
});

test.each([
  ["long-short", true],
  ["short-long", false],
])("memory grows with the shorter string (%s)", (_name, longFirst) => {
  const long = "x".repeat(50_000);
  const short = "abcde";
  const [a, b] = longFirst ? [long, short] : [short, long];
  expect(editDistance(a, b)).toBe(50_000); // warm up anything lazily allocated
  // A row or table over the long string is a backing store of hundreds of KiB, which V8 allocates in its
  // large-object spaces. A row over the short string never gets there. A garbage collection during the call may
  // free large objects, so what each one freed there is added back.
  const profiler = new GCProfiler();
  profiler.start();
  const before = largeObjectBytes();
  const result = editDistance(a, b);
  const after = largeObjectBytes();
  const freed = profiler.stop().statistics.reduce((sum, gc) => sum + largeObjectBytesFreed(gc), 0);
  const allocated = after - before + freed;
  expect(result).toBe(50_000);
  expect(
    allocated,
    `allocated ${allocated} bytes of large objects - keep one row over the shorter string`,
  ).toBe(0);
});

test("longer strings are fast", () => {
  const started = performance.now();
  const result = editDistance("ab".repeat(500), "ba".repeat(500));
  const elapsed = (performance.now() - started) / 1000;
  expect(result).toBe(2);
  expect(elapsed, `took ${elapsed.toFixed(3)}s - use O(min(n, m)) memory and a tight loop`).toBeLessThan(TIME_LIMIT);
});

/** Returns the bytes used in the large-object spaces now. */
function largeObjectBytes(): number {
  return getHeapSpaceStatistics()
    .filter((space) => LARGE_OBJECT_SPACES.includes(space.space_name))
    .reduce((sum, space) => sum + space.space_used_size, 0);
}

/** Returns the bytes a garbage collection freed in the large-object spaces. */
function largeObjectBytesFreed(gc: GCProfilerResult["statistics"][number]): number {
  const used = (spaces: HeapSpaceStatistics[]) =>
    spaces
      .filter((space) => LARGE_OBJECT_SPACES.includes(space.spaceName))
      .reduce((sum, space) => sum + space.spaceUsedSize, 0);
  return used(gc.beforeGC.heapSpaceStatistics) - used(gc.afterGC.heapSpaceStatistics);
}
