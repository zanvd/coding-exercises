<?php

declare(strict_types=1);

namespace Exercises\A10;

require_once __DIR__ . '/A10.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;

/** Suite tests for A10 — Tree depth & levels (algorithms/a10-tree-depth-and-levels). */
final class A10SuiteTest extends TestCase
{
    /** @return iterable<array{list<int|null>, int, list<list<int>>}> */
    public static function shapes(): iterable
    {
        yield [[42], 1, [[42]]];
        // Right-skewed chain.
        yield [[1, null, 2, null, 3], 3, [[1], [2], [3]]];
        // The deeper side is on the right.
        yield [[1, 2, 3, null, null, 4, null, 5], 4, [[1], [2, 3], [4], [5]]];
        // Gaps inside a level are skipped, not filled.
        yield [[1, 2, 3, 4, null, null, 5], 3, [[1], [2, 3], [4, 5]]];
        yield [[1, 2, 3, null, 4, 5], 3, [[1], [2, 3], [4, 5]]];
        // Zero, negative and repeated values are ordinary values.
        yield [[0, -1, 0, 0], 3, [[0], [-1, 0], [0]]];
        yield [[7, 7, 7, 7, 7, 7, 7], 3, [[7], [7, 7], [7, 7, 7, 7]]];
    }

    /**
     * @param list<int|null> $values
     * @param list<list<int>> $levels
     */
    #[DataProvider('shapes')]
    public function testShapes(array $values, int $depth, array $levels): void
    {
        $root = A10::buildTree($values);
        self::assertSame($depth, A10::maxDepth($root));
        self::assertSame($levels, A10::levelOrder($root));
    }

    public function testDoesNotModifyTheTree(): void
    {
        $values = [3, 9, 20, null, null, 15, 7];
        $root = A10::buildTree($values);
        A10::maxDepth($root);
        A10::levelOrder($root);
        self::assertEquals(A10::buildTree($values), $root, 'the tree was modified');
    }

    public function testCallsDoNotShareState(): void
    {
        $first = A10::levelOrder(A10::buildTree([1, 2]));
        $second = A10::levelOrder(A10::buildTree([3]));
        self::assertSame([[1], [2]], $first);
        self::assertSame([[3]], $second);
        self::assertSame([], A10::levelOrder(null));
    }

    public function testCompleteTree(): void
    {
        $height = 12;
        $root = A10::buildTree(range(0, 2 ** $height - 2));
        self::assertSame($height, A10::maxDepth($root));
        $levels = A10::levelOrder($root);
        self::assertSame(array_map(fn(int $i): int => 2 ** $i, range(0, $height - 1)), array_map(count(...), $levels));
        self::assertSame(range(2 ** ($height - 1) - 1, 2 ** $height - 2), $levels[$height - 1]);
    }

    public function testLongSkewedChain(): void
    {
        $depth = 500;
        $values = [0];
        for ($i = 1; $i < $depth; $i++) {
            array_push($values, $i, null);
        }
        $root = A10::buildTree($values);
        self::assertSame($depth, A10::maxDepth($root));
        self::assertSame(array_map(fn(int $i): array => [$i], range(0, $depth - 1)), A10::levelOrder($root));
    }
}
