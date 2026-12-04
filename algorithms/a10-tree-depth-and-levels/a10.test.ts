import { expect, test } from "vitest";

import { buildTree, levelOrder, maxDepth } from "./a10.ts";

test("maxDepth", () => {
  const t1 = buildTree([3, 9, 20, null, null, 15, 7]);
  expect(maxDepth(t1)).toBe(3);
  expect(maxDepth(null)).toBe(0);
  const t2 = buildTree([1, 2, null, 3, null, 4]);
  expect(maxDepth(t2)).toBe(4);
});

test("levelOrder", () => {
  const t1 = buildTree([3, 9, 20, null, null, 15, 7]);
  expect(levelOrder(t1)).toEqual([[3], [9, 20], [15, 7]]);
  expect(levelOrder(null)).toEqual([]);
  const t2 = buildTree([1, 2, null, 3, null, 4]);
  expect(levelOrder(t2)).toEqual([[1], [2], [3], [4]]);
});

test("levelOrder of a complete tree", () => {
  const t3 = buildTree([1, 2, 3, 4, 5, 6, 7]);
  expect(levelOrder(t3)).toEqual([[1], [2, 3], [4, 5, 6, 7]]);
});
