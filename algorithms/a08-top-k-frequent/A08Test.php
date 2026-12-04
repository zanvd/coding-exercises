<?php

declare(strict_types=1);

namespace Exercises\A08;

require_once __DIR__ . '/A08.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;

/** Tests for A8 — Top-k frequent (algorithms/a08-top-k-frequent). */
final class A08Test extends TestCase
{
    /** @return iterable<array{list<int>, int, list<int>}> */
    public static function cases(): iterable
    {
        yield [[1, 1, 1, 2, 2, 3], 2, [1, 2]];
        yield [[4, 4, 5, 5, 6], 2, [4, 5]];
        yield [[7], 1, [7]];
        yield [[3, 1, 2, 2, 3, 1], 3, [1, 2, 3]];
        yield [[5, 5, 4, 4, 4, 6], 1, [4]];
    }

    /**
     * @param list<int> $nums
     * @param list<int> $expected
     */
    #[DataProvider('cases')]
    public function testTopKFrequent(array $nums, int $k, array $expected): void
    {
        self::assertSame($expected, A08::topKFrequent($nums, $k));
    }
}
