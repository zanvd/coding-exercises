<?php

declare(strict_types=1);

namespace Exercises\A03;

require_once __DIR__ . '/A03.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;

/** Tests for A3 — Best time to buy (algorithms/a03-best-time-to-buy). */
final class A03Test extends TestCase
{
    /** @return iterable<array{list<int>, int}> */
    public static function cases(): iterable
    {
        yield [[7, 1, 5, 3, 6, 4], 5];
        yield [[7, 6, 4, 3, 1], 0];
        yield [[], 0];
        yield [[2, 4, 1], 2];
        yield [[3, 2, 6, 5, 0, 3], 4];
    }

    /** @param list<int> $prices */
    #[DataProvider('cases')]
    public function testMaxProfit(array $prices, int $expected): void
    {
        self::assertSame($expected, A03::maxProfit($prices));
    }
}
