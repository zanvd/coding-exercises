"""A10 — Tree depth & levels.

TreeNode and build_tree are given and complete. Implement max_depth and level_order.
"""

from collections import deque
from dataclasses import dataclass


@dataclass
class TreeNode:
    val: int
    left: "TreeNode | None" = None
    right: "TreeNode | None" = None


def build_tree(values):
    """Build a tree from a level-order list, where None marks a missing child."""
    if not values or values[0] is None:
        return None
    root = TreeNode(values[0])
    queue = deque([root])
    i = 1
    while queue and i < len(values):
        node = queue.popleft()
        if i < len(values) and values[i] is not None:
            node.left = TreeNode(values[i])
            queue.append(node.left)
        i += 1
        if i < len(values) and values[i] is not None:
            node.right = TreeNode(values[i])
            queue.append(node.right)
        i += 1
    return root


# ---- your code ----
def max_depth(root: TreeNode | None) -> int:
    """Return the number of nodes on the longest root-to-leaf path."""
    raise NotImplementedError("implement max_depth")


def level_order(root: TreeNode | None) -> list[list[int]]:
    """Return node values grouped by depth, left to right."""
    raise NotImplementedError("implement level_order")
