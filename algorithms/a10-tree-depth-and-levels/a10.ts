/**
 * A10 — Tree depth & levels.
 *
 * TreeNode and buildTree are given and complete. Implement maxDepth and levelOrder.
 */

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

// ---- your code ----

/** Returns the number of nodes on the longest root-to-leaf path. */
export function maxDepth(root: TreeNode | null): number {
  throw new Error("implement maxDepth");
}

/** Returns node values grouped by depth, left to right. */
export function levelOrder(root: TreeNode | null): number[][] {
  throw new Error("implement levelOrder");
}
