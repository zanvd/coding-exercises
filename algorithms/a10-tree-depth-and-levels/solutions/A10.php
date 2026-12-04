<?php

declare(strict_types=1);

namespace Exercises\A10;

/** A10 — Tree depth & levels: reference solution. */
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

    /**
     * Returns the number of nodes on the longest root-to-leaf path.
     *
     * Recursive post-order: O(n) time, O(height) stack space.
     */
    public static function maxDepth(?TreeNode $root): int
    {
        if ($root === null) {
            return 0;
        }
        return 1 + max(self::maxDepth($root->left), self::maxDepth($root->right));
    }

    /**
     * Returns node values grouped by depth, left to right.
     *
     * Breadth-first search, one round per level: O(n) time, O(width) space.
     *
     * @return list<list<int>>
     */
    public static function levelOrder(?TreeNode $root): array
    {
        if ($root === null) {
            return [];
        }

        $levels = [];
        $current = [$root];
        while ($current !== []) {
            $levels[] = array_map(fn(TreeNode $node): int => $node->val, $current);
            $next = [];
            foreach ($current as $node) {
                if ($node->left !== null) {
                    $next[] = $node->left;
                }
                if ($node->right !== null) {
                    $next[] = $node->right;
                }
            }
            $current = $next;
        }
        return $levels;
    }
}
