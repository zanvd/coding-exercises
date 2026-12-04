<?php

declare(strict_types=1);

namespace Exercises\A07;

require_once __DIR__ . '/A07.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;
use Random\Engine\Mt19937;
use Random\Randomizer;

/** Suite tests for A7 — Longest unique run (algorithms/a07-longest-unique-run). */
final class A07SuiteTest extends TestCase
{
    // Higher than Python's 1 s, since a PHP function call costs more.
    private const float TIME_LIMIT = 2.0;

    private static function bruteForce(string $s): int
    {
        $chars = mb_str_split($s);
        $best = 0;
        for ($i = 0; $i < count($chars); $i++) {
            for ($j = $i; $j < count($chars); $j++) {
                $window = array_slice($chars, $i, $j - $i + 1);
                if (count(array_unique($window)) === count($window)) {
                    $best = max($best, count($window));
                }
            }
        }
        return $best;
    }

    /** @return iterable<array{string, int}> */
    public static function edgeCases(): iterable
    {
        yield ['a', 1];
        yield ['abcdef', 6];
        yield ['aab', 2];
        yield ['cdd', 2];
        yield ['abcb', 3];
        yield ['anviaj', 5];
        // The left edge must never move backwards.
        yield ['tmmzuxt', 5];
        yield ['abcbda', 4];
        // Every character counts, including spaces and case.
        yield ['a b c', 3];
        yield ['aA', 2];
        yield ['  ', 1];
        // Multi-byte characters count as one character each, not as their bytes.
        yield ['😀😀a😀', 2];
        // Digits are characters like any other, whatever PHP does with numeric strings as array keys.
        yield ['0120', 3];
    }

    #[DataProvider('edgeCases')]
    public function testEdgeCases(string $s, int $expected): void
    {
        self::assertSame($expected, A07::longestUniqueSubstring($s));
    }

    public function testRandomStringsMatchBruteForce(): void
    {
        $rng = new Randomizer(new Mt19937(7));
        for ($i = 0; $i < 500; $i++) {
            $s = '';
            for ($n = $rng->getInt(0, 20); $n > 0; $n--) {
                $s .= 'abcde'[$rng->getInt(0, 4)];
            }
            self::assertSame(self::bruteForce($s), A07::longestUniqueSubstring($s), $s);
        }
    }

    public function testWideWindowIsFast(): void
    {
        // Scanning the current window for each new character is O(n * window), even with a fast built-in search.
        // The code points skip the surrogate range, which isn't valid in UTF-8.
        $s = implode('', array_map(fn(int $i): string => mb_chr($i < 0xD800 ? $i : $i + 0x800), range(0, 299_999)));
        $s .= $s;
        $started = hrtime(true);
        $result = A07::longestUniqueSubstring($s);
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertSame(300_000, $result);
        self::assertLessThan(self::TIME_LIMIT, $elapsed, sprintf('took %.3fs - aim for O(n)', $elapsed));
    }
}
