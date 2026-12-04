<?php

declare(strict_types=1);

namespace Exercises\A12;

require_once __DIR__ . '/A12.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;

/** Tests for A12 — Edit distance (algorithms/a12-edit-distance). */
final class A12Test extends TestCase
{
    private const float TIME_LIMIT = 2.0;

    /** @return iterable<array{string, string, int}> */
    public static function cases(): iterable
    {
        yield ['horse', 'ros', 3];
        yield ['intention', 'execution', 5];
        yield ['', 'abc', 3];
        yield ['same', 'same', 0];
        yield ['kitten', 'sitting', 3];
    }

    #[DataProvider('cases')]
    public function testEditDistance(string $a, string $b, int $expected): void
    {
        self::assertSame($expected, A12::editDistance($a, $b));
    }

    public function testLargeInputIsFast(): void
    {
        $started = hrtime(true);
        $result = A12::editDistance(str_repeat('a', 500), str_repeat('b', 500));
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertSame(500, $result);
        self::assertLessThan(
            self::TIME_LIMIT,
            $elapsed,
            sprintf('took %.3fs - use O(min(n, m)) memory and a tight loop', $elapsed),
        );
    }
}
