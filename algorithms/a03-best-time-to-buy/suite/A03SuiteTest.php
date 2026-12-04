<?php

declare(strict_types=1);

namespace Exercises\A03;

require_once __DIR__ . '/A03.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;
use Random\Engine\Mt19937;
use Random\Randomizer;

/** Suite tests for A3 — Best time to buy (algorithms/a03-best-time-to-buy). */
final class A03SuiteTest extends TestCase
{
    // Higher than Python's 1 s, since a PHP function call costs more. An O(n²) solution still takes minutes.
    private const float TIME_LIMIT = 2.0;

    /** @param list<int> $prices */
    private static function bruteForce(array $prices): int
    {
        $best = 0;
        $n = count($prices);
        for ($i = 0; $i < $n; $i++) {
            for ($j = $i + 1; $j < $n; $j++) {
                $best = max($best, $prices[$j] - $prices[$i]);
            }
        }
        return $best;
    }

    /** @return iterable<array{list<int>, int}> */
    public static function edgeCases(): iterable
    {
        yield [[5], 0];
        yield [[5, 5, 5], 0];
        yield [[0, 0], 0];
        yield [[1, 2], 1];
        yield [[2, 1], 0];
        // The global minimum comes after the global maximum.
        yield [[2, 10, 1, 3], 8];
        yield [[3, 8, 1, 2], 5];
        // One trade only: summing every rise is wrong.
        yield [[1, 5, 3, 6], 5];
        yield [[1, 2, 1, 2, 1, 2], 1];
        // The best trade starts at a later, lower minimum.
        yield [[4, 6, 1, 9], 8];
        yield [[10 ** 12, 1, 10 ** 12], 10 ** 12 - 1];
    }

    /** @param list<int> $prices */
    #[DataProvider('edgeCases')]
    public function testEdgeCases(array $prices, int $expected): void
    {
        self::assertSame($expected, A03::maxProfit($prices));
    }

    public function testDoesNotMutateInput(): void
    {
        $prices = [7, 1, 5, 3, 6, 4];
        A03::maxProfit($prices);
        self::assertSame([7, 1, 5, 3, 6, 4], $prices, 'input was mutated');
    }

    public function testRandomListsMatchBruteForce(): void
    {
        $rng = new Randomizer(new Mt19937(3));
        for ($round = 0; $round < 300; $round++) {
            $prices = [];
            for ($k = $rng->getInt(0, 25); $k > 0; $k--) {
                $prices[] = $rng->getInt(0, 50);
            }
            self::assertSame(self::bruteForce($prices), A03::maxProfit($prices), implode(',', $prices));
        }
    }

    public function testLargeInputIsFast(): void
    {
        $n = 1_000_000;
        $prices = [];
        for ($i = 0; $i < $n; $i++) {
            $prices[] = ($i * 7919) % 100_003;
        }
        $expected = 100_002; // day 0 costs 0 and a later day reaches 100_002
        $started = hrtime(true);
        $result = A03::maxProfit($prices);
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertSame($expected, $result);
        self::assertLessThan(self::TIME_LIMIT, $elapsed, sprintf('took %.3fs - aim for one O(n) pass', $elapsed));
    }
}
