<?php

declare(strict_types=1);

namespace Exercises\A10;

require_once __DIR__ . '/A10.php';

use PHPUnit\Framework\TestCase;

/** Tests for A10 — Tree depth & levels (algorithms/a10-tree-depth-and-levels). */
final class A10Test extends TestCase
{
    public function testMaxDepth(): void
    {
        $t1 = A10::buildTree([3, 9, 20, null, null, 15, 7]);
        self::assertSame(3, A10::maxDepth($t1));
        self::assertSame(0, A10::maxDepth(null));
        $t2 = A10::buildTree([1, 2, null, 3, null, 4]);
        self::assertSame(4, A10::maxDepth($t2));
    }

    public function testLevelOrder(): void
    {
        $t1 = A10::buildTree([3, 9, 20, null, null, 15, 7]);
        self::assertSame([[3], [9, 20], [15, 7]], A10::levelOrder($t1));
        self::assertSame([], A10::levelOrder(null));
        $t2 = A10::buildTree([1, 2, null, 3, null, 4]);
        self::assertSame([[1], [2], [3], [4]], A10::levelOrder($t2));
    }

    public function testLevelOrderCompleteTree(): void
    {
        $t3 = A10::buildTree([1, 2, 3, 4, 5, 6, 7]);
        self::assertSame([[1], [2, 3], [4, 5, 6, 7]], A10::levelOrder($t3));
    }
}
