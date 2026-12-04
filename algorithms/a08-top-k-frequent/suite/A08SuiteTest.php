<?php

declare(strict_types=1);

namespace Exercises\A08;

require_once __DIR__ . '/A08.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;
use Random\Engine\Mt19937;
use Random\Randomizer;

/** Suite tests for A8 — Top-k frequent (algorithms/a08-top-k-frequent). */
final class A08SuiteTest extends TestCase
{
    // Higher than Python's 1 s, since a PHP function call costs more.
    private const float TIME_LIMIT = 2.0;

    /**
     * @param list<int> $nums
     * @return list<int>
     */
    private static function bruteForce(array $nums, int $k): array
    {
        $counts = array_count_values($nums);
        $values = array_keys($counts);
        usort($values, fn(int $a, int $b): int => [$counts[$b], $a] <=> [$counts[$a], $b]);
        return array_slice($values, 0, $k);
    }

    /** @return iterable<array{list<int>, int, list<int>}> */
    public static function edgeCases(): iterable
    {
        // All tied: the smallest values win.
        yield [[4, 3, 2, 1], 2, [1, 2]];
        // Ties are broken by value, not by first appearance.
        yield [[5, 3, 5, 3], 2, [3, 5]];
        yield [[9, 9, 1, 1, 5], 1, [1]];
        // Numeric order, not string order.
        yield [[10, 9, 10, 9], 2, [9, 10]];
        yield [[-1, 2, -1, 2, 3], 2, [-1, 2]];
        yield [[-5, 3, 3, -5, 0], 3, [-5, 3, 0]];
        // Count first, then value.
        yield [[1, 2, 2, 3, 3, 3], 3, [3, 2, 1]];
        yield [[0, 0, 0], 1, [0]];
    }

    /**
     * @param list<int> $nums
     * @param list<int> $expected
     */
    #[DataProvider('edgeCases')]
    public function testEdgeCases(array $nums, int $k, array $expected): void
    {
        self::assertSame($expected, A08::topKFrequent($nums, $k));
    }

    public function testDoesNotMutateInput(): void
    {
        // PHP arrays are values, so the callee can only change its own copy and this holds trivially. It stays as a
        // cheap snapshot check anyway.
        $nums = [3, 1, 2, 2, 3, 1];
        $before = $nums;
        A08::topKFrequent($nums, 2);
        self::assertSame($before, $nums, 'input was mutated');
    }

    public function testRandomListsMatchBruteForce(): void
    {
        $rng = new Randomizer(new Mt19937(8));
        for ($i = 0; $i < 300; $i++) {
            $nums = [];
            for ($n = $rng->getInt(1, 30); $n > 0; $n--) {
                $nums[] = $rng->getInt(-6, 6);
            }
            $k = $rng->getInt(1, count(array_unique($nums)));
            self::assertSame(
                self::bruteForce($nums, $k),
                A08::topKFrequent($nums, $k),
                sprintf('nums=[%s], k=%d', implode(', ', $nums), $k),
            );
        }
    }

    public function testManyDistinctValuesIsFast(): void
    {
        // Counting each distinct value with a scan of the list is O(n * distinct).
        $rng = new Randomizer(new Mt19937(80));
        $nums = [];
        for ($i = 0; $i < 200_000; $i++) {
            $nums[] = $rng->getInt(0, 49_999);
        }
        $expected = self::bruteForce($nums, 10);
        $started = hrtime(true);
        $result = A08::topKFrequent($nums, 10);
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertSame($expected, $result);
        self::assertLessThan(self::TIME_LIMIT, $elapsed, sprintf('took %.3fs - count in one pass', $elapsed));
    }
}
