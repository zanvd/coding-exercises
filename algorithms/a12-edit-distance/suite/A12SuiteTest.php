<?php

declare(strict_types=1);

namespace Exercises\A12;

require_once __DIR__ . '/A12.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;
use Random\Engine\Mt19937;
use Random\Randomizer;

/** Suite tests for A12 — Edit distance (algorithms/a12-edit-distance). */
final class A12SuiteTest extends TestCase
{
    private const float TIME_LIMIT = 2.0;

    private static function fullTable(string $a, string $b): int
    {
        $n = strlen($a);
        $m = strlen($b);
        $table = [];
        for ($i = 0; $i <= $n; $i++) {
            for ($j = 0; $j <= $m; $j++) {
                if ($i === 0 || $j === 0) {
                    $table[$i][$j] = $i + $j;
                } elseif ($a[$i - 1] === $b[$j - 1]) {
                    $table[$i][$j] = $table[$i - 1][$j - 1];
                } else {
                    $table[$i][$j] = 1 + min($table[$i - 1][$j - 1], $table[$i - 1][$j], $table[$i][$j - 1]);
                }
            }
        }
        return $table[$n][$m];
    }

    private static function randomString(Randomizer $rng): string
    {
        $s = '';
        for ($i = $rng->getInt(0, 10); $i > 0; $i--) {
            $s .= 'abc'[$rng->getInt(0, 2)];
        }
        return $s;
    }

    /** @return iterable<array{string, string, int}> */
    public static function edgeCases(): iterable
    {
        yield ['', '', 0];
        yield ['abc', '', 3];
        yield ['a', 'b', 1];
        yield ['a', 'A', 1];
        // A swap of neighbours costs two edits, not one.
        yield ['ab', 'ba', 2];
        yield ['abc', 'abcdef', 3];
        yield ['xyzabc', 'abc', 3];
        yield ['abc', 'axc', 1];
        yield ['sunday', 'saturday', 3];
        yield ['flaw', 'lawn', 2];
    }

    #[DataProvider('edgeCases')]
    public function testEdgeCases(string $a, string $b, int $expected): void
    {
        self::assertSame($expected, A12::editDistance($a, $b));
    }

    public function testRandomPairsMatchFullTable(): void
    {
        $rng = new Randomizer(new Mt19937(12));
        for ($i = 0; $i < 300; $i++) {
            $a = self::randomString($rng);
            $b = self::randomString($rng);
            $expected = self::fullTable($a, $b);
            self::assertSame($expected, A12::editDistance($a, $b), "$a -> $b");
            self::assertSame($expected, A12::editDistance($b, $a), "$b -> $a");
        }
    }

    /** @return iterable<string, array{bool}> */
    public static function orders(): iterable
    {
        yield 'long-short' => [true];
        yield 'short-long' => [false];
    }

    #[DataProvider('orders')]
    public function testMemoryGrowsWithTheShorterString(bool $longFirst): void
    {
        $long = str_repeat('x', 50_000);
        $short = 'abcde';
        [$a, $b] = $longFirst ? [$long, $short] : [$short, $long];
        self::assertSame(50_000, A12::editDistance($a, $b)); // warm up anything lazily allocated
        memory_reset_peak_usage();
        $before = memory_get_usage();
        $result = A12::editDistance($a, $b);
        $peak = memory_get_peak_usage() - $before;
        self::assertSame(50_000, $result);
        self::assertLessThan(64 * 1024, $peak, sprintf(
            'peak allocation was %d bytes - keep one row over the shorter string',
            $peak,
        ));
    }

    public function testLongerStringsAreFast(): void
    {
        $started = hrtime(true);
        $result = A12::editDistance(str_repeat('ab', 500), str_repeat('ba', 500));
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertSame(2, $result);
        self::assertLessThan(
            self::TIME_LIMIT,
            $elapsed,
            sprintf('took %.3fs - use O(min(n, m)) memory and a tight loop', $elapsed),
        );
    }
}
