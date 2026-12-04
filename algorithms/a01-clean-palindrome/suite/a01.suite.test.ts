import { GCProfiler, type GCProfilerResult, getHeapSpaceStatistics, type HeapSpaceStatistics } from "node:v8";

import { expect, test } from "vitest";

import { isPalindrome } from "./a01.ts";

const TIME_LIMIT = 1.0;

// V8 allocates every object over about 128 KiB in these spaces.
const LARGE_OBJECT_SPACES = ["new_large_object_space", "large_object_space"];

test.each([
  ["a", true],
  ["ab", false],
  ["Aa", true],
  ["AbBa", true],
  // Digits count as alphanumeric, so they can't be skipped.
  ["a1", false],
  ["1a2", false],
  ["12321", true],
  ["1b1", true],
  // Lopsided punctuation: the indices skip different amounts on each side.
  ["a.", true],
  [".a", true],
  ["!!a!!!", true],
  [",,a,b,,,a", true],
  [",,a,b,,,c", false],
  ["Was it a car or a cat I saw?", true],
  ["ab-ba!", true],
  ["ab-ca", false],
  // Only non-alphanumerics: the skip loops must stay in bounds.
  ["!", true],
  ["  \t\n ", true],
  ["_-_", true],
  // Non-ASCII characters count as one character each.
  ["é", true],
  ["éa", false],
  ["aé", false],
  ["Ésé", true],
  ["日本日", true],
  ["日本", false],
  // Characters outside the BMP are two UTF-16 code units, a surrogate pair, and still one character.
  ["𝔸", true],
  ["𝔸b", false],
  ["b𝔸", false],
  ["𝔸b𝔸", true],
  ["𝔸𝔹", false],
])("edge case isPalindrome(%j) is %s", (s, expected) => {
  expect(isPalindrome(s)).toBe(expected);
});

test("mismatch in the middle", () => {
  const s = "a".repeat(500) + "bc" + "a".repeat(500);
  expect(isPalindrome(s)).toBe(false);
});

test("no cleaned copy is built", () => {
  const s = "Ab, c!".repeat(50_000) + "c, bA".repeat(50_000);
  expect(isPalindrome(s)).toBe(true); // warm up anything lazily allocated
  // Short-lived per-character strings, such as those from toLowerCase(), are allocated in any JavaScript solution,
  // so the total allocation can't tell a cleaned copy apart. A cleaned or reversed copy of this input is one string
  // or array backing store of hundreds of KiB, which V8 allocates in its large-object spaces, and a single
  // character never goes there. A garbage collection during the call may free large objects, so what each one
  // freed there is added back.
  const profiler = new GCProfiler();
  profiler.start();
  const before = largeObjectBytes();
  const result = isPalindrome(s);
  const after = largeObjectBytes();
  const freed = profiler.stop().statistics.reduce((sum, gc) => sum + largeObjectBytesFreed(gc), 0);
  const allocated = after - before + freed;
  expect(result).toBe(true);
  expect(
    allocated,
    `allocated ${allocated} bytes of large objects for a ${s.length}-character input - compare in place instead ` +
      "of building a cleaned or reversed copy",
  ).toBe(0);
});

test("large input is fast", () => {
  const half = "Ab, c! 1".repeat(125_000);
  const s = half + [...half].reverse().join("");
  const started = performance.now();
  const result = isPalindrome(s);
  const elapsed = (performance.now() - started) / 1000;
  expect(result).toBe(true);
  expect(elapsed, `took ${elapsed.toFixed(3)}s - aim for O(n)`).toBeLessThan(TIME_LIMIT);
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
