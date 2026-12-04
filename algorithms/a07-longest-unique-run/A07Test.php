<?php

declare(strict_types=1);

namespace Exercises\A07;

require_once __DIR__ . '/A07.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;

/** Tests for A7 — Longest unique run (algorithms/a07-longest-unique-run). */
final class A07Test extends TestCase
{
    // Higher than Python's 1 s, since a PHP function call costs more.
    private const float TIME_LIMIT = 2.0;

    /** @return iterable<array{string, int}> */
    public static function cases(): iterable
    {
        yield ['abcabcbb', 3];
        yield ['bbbbb', 1];
        yield ['pwwkew', 3];
        yield ['', 0];
        yield ['abba', 2];
        yield ['dvdf', 3];
    }

    #[DataProvider('cases')]
    public function testLongestUniqueSubstring(string $s, int $expected): void
    {
        self::assertSame($expected, A07::longestUniqueSubstring($s));
    }

    public function testLargeInputIsFast(): void
    {
        $s = implode('', array_map(mb_chr(...), range(0, 19_999)));
        $s .= $s;
        $started = hrtime(true);
        $result = A07::longestUniqueSubstring($s);
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertSame(20_000, $result);
        self::assertLessThan(self::TIME_LIMIT, $elapsed, sprintf('took %.3fs - aim for O(n)', $elapsed));
    }
}
