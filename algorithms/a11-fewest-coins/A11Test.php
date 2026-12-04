<?php

declare(strict_types=1);

namespace Exercises\A11;

require_once __DIR__ . '/A11.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;

/** Tests for A11 — Fewest coins (algorithms/a11-fewest-coins). */
final class A11Test extends TestCase
{
    // Higher than Python's 1 s, since a PHP function call costs more.
    private const float TIME_LIMIT = 2.0;

    /** @return iterable<array{list<int>, int, int}> */
    public static function cases(): iterable
    {
        yield [[1, 2, 5], 11, 3];
        yield [[2], 3, -1];
        yield [[1], 0, 0];
        yield [[1, 3, 4], 6, 2];
        yield [[3, 7], 11, -1];
        yield [[186, 419, 83, 408], 6249, 20];
    }

    /** @param list<int> $coins */
    #[DataProvider('cases')]
    public function testCoinChange(array $coins, int $amount, int $expected): void
    {
        self::assertSame($expected, A11::coinChange($coins, $amount));
    }

    public function testCoinChangeLargeAmountIsFast(): void
    {
        $started = hrtime(true);
        $result = A11::coinChange([1, 5, 10, 25], 10_000);
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertSame(400, $result);
        self::assertLessThan(self::TIME_LIMIT, $elapsed, sprintf('took %.3fs - aim for O(amount x coins)', $elapsed));
    }
}
