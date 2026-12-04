---
id: a10
title: Tree depth & levels
tier: 2
skills: [trees, recursion, breadth-first-search]
time: "O(n)"
space: "O(n)"
---

# A10 — Tree depth & levels

**Tier:** 2 — Intermediate
**Skills:** trees, recursion, breadth-first search
**Target:** O(n) time, O(n) space

## Task

The tree node type and a helper that builds a tree from a level-order list are given;
they are not part of the exercise. Implement max depth (number of nodes on the longest
root-to-leaf path) and level order (values grouped by depth, left to right).

## Contract

| Language | File | Public API |
| --- | --- | --- |
| Python | `a10.py` | `max_depth(root: TreeNode \| None) -> int`, `level_order(root: TreeNode \| None) -> list[list[int]]` |
| Go | `a10.go` | `func MaxDepth(root *TreeNode) int`, `func LevelOrder(root *TreeNode) [][]int` |
| PHP | `A10.php` | `A10::maxDepth(?TreeNode $root): int`, `A10::levelOrder(?TreeNode $root): array` |
| TypeScript | `a10.ts` | `maxDepth(root: TreeNode \| null): number`, `levelOrder(root: TreeNode \| null): number[][]` |

The module also provides, already written:

- A tree node with a value and left and right children. In Python it is the dataclass
  `TreeNode(val, left=None, right=None)`; in Go `TreeNode{Val, Left, Right}` with pointer
  children; in PHP and TypeScript a `TreeNode` class with `val`, `left` and `right`.
- A helper that builds a tree from a level-order list where a null value marks a missing
  child: `build_tree(values)` in Python, `BuildTree(values []any)` in Go (`nil` marks a
  missing child, every other element is an `int`), `A10::buildTree(array $values)` in PHP
  and `buildTree(values)` in TypeScript.

Do not modify the node type or the build helper; the tests use the helper to construct
their inputs.

## Rules and edge cases

- Max depth counts nodes, not edges: a single-node tree has depth 1.
- An empty tree (no root) has depth 0.
- Level order returns one inner list per level, left to right, omitting nothing in
  between; an empty tree returns an empty list.
- Levels with a single node still get their own list.
- A tree may be skewed (only left or only right children); the level count can equal the
  node count.
- Trees are at most 500 levels deep, so a recursive max depth stays within the default
  recursion limit (Python's is about 1,000).

## Examples

For the tree built from the level-order list `[3, 9, 20, null, null, 15, 7]`:

| Call | Result |
| --- | --- |
| max depth | `3` |
| level order | `[[3], [9, 20], [15, 7]]` |
| max depth of an empty tree | `0` |
| level order of an empty tree | `[]` |

For `[1, 2, null, 3, null, 4]` (a skewed chain): depth `4`,
levels `[[1], [2], [3], [4]]`.

For `[1, 2, 3, 4, 5, 6, 7]`:
levels `[[1], [2, 3], [4, 5, 6, 7]]`.

The examples come from the course's assertion block and are illustrative, not the full
test set. The hidden suite in `suite/` checks more.

## Complexity

Target: `O(n)` time per function. Write one sentence explaining why your solution meets
it.
