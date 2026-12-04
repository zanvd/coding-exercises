<?php

declare(strict_types=1);

namespace Exercises\A09;

require_once __DIR__ . '/A09.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;

/** Tests for A9 — Count islands (algorithms/a09-count-islands). */
final class A09Test extends TestCase
{
    /** @return iterable<array{list<string>, int}> */
    public static function cases(): iterable
    {
        yield [['11000', '11000', '00100', '00011'], 3];
        yield [['11110', '11010', '11000', '00000'], 1];
        yield [[], 0];
        yield [['1'], 1];
        yield [['101', '010', '101'], 5];
        yield [array_fill(0, 300, str_repeat('1', 300)), 1];
    }

    /** @param list<string> $grid */
    #[DataProvider('cases')]
    public function testNumIslands(array $grid, int $expected): void
    {
        self::assertSame($expected, A09::numIslands($grid));
    }
}
