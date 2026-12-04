<?php

declare(strict_types=1);

namespace Exercises\A10;

/**
 * A10 — Tree depth & levels.
 *
 * TreeNode and A10::buildTree are given and complete. Implement A10::maxDepth and A10::levelOrder.
 */
final class TreeNode
{
    public function __construct(
        public int $val,
        public ?TreeNode $left = null,
        public ?TreeNode $right = null,
    ) {}
}

final class A10
{
    /**
     * Builds a tree from a level-order list, where null marks a missing child.
     *
     * @param list<int|null> $values
     */
    public static function buildTree(array $values): ?TreeNode
    {
        if ($values === [] || $values[0] === null) {
            return null;
        }
        $root = new TreeNode($values[0]);
        $queue = [$root];
        $i = 1;
        for ($head = 0; $head < count($queue) && $i < count($values); $head++) {
            $node = $queue[$head];
            if ($i < count($values) && $values[$i] !== null) {
                $node->left = new TreeNode($values[$i]);
                $queue[] = $node->left;
            }
            $i++;
            if ($i < count($values) && $values[$i] !== null) {
                $node->right = new TreeNode($values[$i]);
                $queue[] = $node->right;
            }
            $i++;
        }
        return $root;
    }

    // ---- your code ----

    /** Returns the number of nodes on the longest root-to-leaf path. */
    public static function maxDepth(?TreeNode $root): int
    {
        throw new \LogicException('implement maxDepth');
    }

    /**
     * Returns node values grouped by depth, left to right.
     *
     * @return list<list<int>>
     */
    public static function levelOrder(?TreeNode $root): array
    {
        throw new \LogicException('implement levelOrder');
    }
}
