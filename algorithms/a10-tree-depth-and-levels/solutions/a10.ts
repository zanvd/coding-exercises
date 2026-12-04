/** A10 — Tree depth & levels: reference solution. */

export class TreeNode {
  val: number;
  left: TreeNode | null;
  right: TreeNode | null;

  constructor(val: number, left: TreeNode | null = null, right: TreeNode | null = null) {
    this.val = val;
    this.left = left;
    this.right = right;
  }
}

/** Builds a tree from a level-order array, where null marks a missing child. */
export function buildTree(values: (number | null)[]): TreeNode | null {
  if (values.length === 0 || values[0] === null) {
    return null;
  }
  const root = new TreeNode(values[0]);
  const queue = [root];
  let head = 0;
  let i = 1;
  while (head < queue.length && i < values.length) {
    const node = queue[head++];
    const left = values[i++];
    if (left !== null) {
      node.left = new TreeNode(left);
      queue.push(node.left);
    }
    const right = values[i++] ?? null; // undefined past the end
    if (right !== null) {
      node.right = new TreeNode(right);
      queue.push(node.right);
    }
  }
  return root;
}

/**
 * Returns the number of nodes on the longest root-to-leaf path.
 *
 * Recursive post-order: O(n) time, O(height) stack space.
 */
export function maxDepth(root: TreeNode | null): number {
  if (root === null) {
    return 0;
  }
  return 1 + Math.max(maxDepth(root.left), maxDepth(root.right));
}

/**
 * Returns node values grouped by depth, left to right.
 *
 * Breadth-first search, one pass over the queue per level: O(n) time, O(width) space.
 */
export function levelOrder(root: TreeNode | null): number[][] {
  if (root === null) {
    return [];
  }

  const levels: number[][] = [];
  let level: TreeNode[] = [root];
  while (level.length > 0) {
    levels.push(level.map((node) => node.val));
    const next: TreeNode[] = [];
    for (const node of level) {
      if (node.left !== null) {
        next.push(node.left);
      }
      if (node.right !== null) {
        next.push(node.right);
      }
    }
    level = next;
  }
  return levels;
}
