<?php

declare(strict_types=1);

namespace Exercises\A04;

require_once __DIR__ . '/A04.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;

/** Tests for A4 — First occurrence (algorithms/a04-first-occurrence). */
final class A04Test extends TestCase
{
    // Higher than Python's 1 s, since a PHP function call costs more. A linear scan still takes minutes.
    private const float TIME_LIMIT = 2.0;

    /** @return iterable<array{list<int>, int, int}> */
    public static function cases(): iterable
    {
        yield [[1, 2, 2, 2, 3], 2, 1];
        yield [[1, 2, 3], 4, -1];
        yield [[], 1, -1];
        yield [[5, 5, 5], 5, 0];
        yield [[1, 3, 5, 7], 0, -1];
    }

    /** @param list<int> $nums */
    #[DataProvider('cases')]
    public function testFirstOccurrence(array $nums, int $target, int $expected): void
    {
        self::assertSame($expected, A04::firstOccurrence($nums, $target));
    }

    public function testLargeInputIsFast(): void
    {
        $big = array_merge(array_fill(0, 1_000_000, 0), array_fill(0, 1_000_000, 1));
        $started = hrtime(true);
        for ($k = 0; $k < 1000; $k++) {
            self::assertSame(1_000_000, A04::firstOccurrence($big, 1));
        }
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertLessThan(self::TIME_LIMIT, $elapsed, sprintf('took %.3fs - aim for O(log n)', $elapsed));
    }
}
