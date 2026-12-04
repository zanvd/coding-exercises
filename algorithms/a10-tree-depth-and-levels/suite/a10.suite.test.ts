import { expect, test } from "vitest";

import { buildTree, levelOrder, maxDepth } from "./a10.ts";

test.each([
  [[42], 1, [[42]]],
  // Right-skewed chain.
  [[1, null, 2, null, 3], 3, [[1], [2], [3]]],
  // The deeper side is on the right.
  [[1, 2, 3, null, null, 4, null, 5], 4, [[1], [2, 3], [4], [5]]],
  // Gaps inside a level are skipped, not filled.
  [[1, 2, 3, 4, null, null, 5], 3, [[1], [2, 3], [4, 5]]],
  [[1, 2, 3, null, 4, 5], 3, [[1], [2, 3], [4, 5]]],
  // Zero, negative and repeated values are ordinary values.
  [[0, -1, 0, 0], 3, [[0], [-1, 0], [0]]],
  [[7, 7, 7, 7, 7, 7, 7], 3, [[7], [7, 7], [7, 7, 7, 7]]],
])("shape %j has depth %d", (values, depth, levels) => {
  const root = buildTree(values);
  expect(maxDepth(root)).toBe(depth);
  expect(levelOrder(root)).toEqual(levels);
});

test("does not modify the tree", () => {
  const values = [3, 9, 20, null, null, 15, 7];
  const root = buildTree(values);
  maxDepth(root);
  levelOrder(root);
  expect(root, "the tree was modified").toEqual(buildTree(values));
});

test("calls do not share state", () => {
  const first = levelOrder(buildTree([1, 2]));
  const second = levelOrder(buildTree([3]));
  expect(first).toEqual([[1], [2]]);
  expect(second).toEqual([[3]]);
  expect(levelOrder(null)).toEqual([]);
});

test("complete tree", () => {
  const height = 12;
  const root = buildTree(Array.from({ length: 2 ** height - 1 }, (_, i) => i));
  expect(maxDepth(root)).toBe(height);
  const levels = levelOrder(root);
  expect(levels.map((level) => level.length)).toEqual(Array.from({ length: height }, (_, i) => 2 ** i));
  const first = 2 ** (height - 1) - 1;
  expect(levels[height - 1]).toEqual(Array.from({ length: 2 ** (height - 1) }, (_, i) => first + i));
});

test("long skewed chain", () => {
  const depth = 500;
  const values: (number | null)[] = [0];
  for (let i = 1; i < depth; i++) {
    values.push(i, null);
  }
  const root = buildTree(values);
  expect(maxDepth(root)).toBe(depth);
  expect(levelOrder(root)).toEqual(Array.from({ length: depth }, (_, i) => [i]));
});
