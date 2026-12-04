<?php

declare(strict_types=1);

namespace Exercises\A02;

require_once __DIR__ . '/A02.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;
use Random\Engine\Mt19937;
use Random\Randomizer;

/** Suite tests for A2 — Two sum (algorithms/a02-two-sum). */
final class A02SuiteTest extends TestCase
{
    // Higher than Python's 1 s, since a PHP function call costs more. An O(n²) solution still takes minutes.
    private const float TIME_LIMIT = 2.0;

    /** @return iterable<array{list<int>, int, array{int, int}}> */
    public static function edgeCases(): iterable
    {
        // Half of the target appears once: it must not be paired with itself.
        yield [[4, 3, 5], 8, [1, 2]];
        yield [[1, 4, 6, 4], 8, [1, 3]];
        // The pair is far apart, not adjacent.
        yield [[1, 5, 9, 3], 4, [0, 3]];
        yield [[0, 4, 3, 0], 0, [0, 3]];
        yield [[-3, 4, 3, 90], 0, [0, 2]];
        yield [[5, -10, 7, 20], 10, [1, 3]];
        yield [[10 ** 12, 7, -(10 ** 12) + 1], 1, [0, 2]];
    }

    /**
     * @param list<int> $nums
     * @param array{int, int} $expected
     */
    #[DataProvider('edgeCases')]
    public function testEdgeCases(array $nums, int $target, array $expected): void
    {
        self::assertSame($expected, A02::twoSum($nums, $target));
    }

    public function testReturnsAListOfTwoIndices(): void
    {
        $result = A02::twoSum([2, 7, 11, 15], 9);
        // PHP has no tuple type: a two-element list of ints is the closest thing.
        self::assertTrue(array_is_list($result));
        self::assertCount(2, $result);
        self::assertContainsOnlyInt($result);
    }

    public function testDoesNotMutateInput(): void
    {
        $nums = [15, 11, 7, 2];
        A02::twoSum($nums, 9);
        self::assertSame([15, 11, 7, 2], $nums, 'input was mutated');
    }

    public function testRandomListsMatchBruteForce(): void
    {
        $rng = new Randomizer(new Mt19937(2));
        $pool = range(-400, 396, 4);
        for ($round = 0; $round < 300; $round++) {
            $n = $rng->getInt(2, 30);
            // Multiples of 4 plus two values that are 1 mod 4: only those two sum to
            // 2 mod 4, so the answer is unique.
            $nums = array_slice($rng->shuffleArray($pool), 0, $n);
            $picked = $rng->pickArrayKeys(range(0, $n - 1), 2);
            sort($picked);
            [$i, $j] = $picked;
            $nums[$i] = -399 + 4 * $rng->getInt(0, 199);
            $nums[$j] = -399 + 4 * $rng->getInt(0, 199);
            self::assertSame([$i, $j], A02::twoSum($nums, $nums[$i] + $nums[$j]));
        }
    }

    public function testPairInTheMiddleIsFast(): void
    {
        $n = 100_000;
        $nums = [];
        for ($k = 0; $k < $n; $k++) {
            $nums[] = 2 * $k;
        }
        $i = intdiv($n, 3);
        $j = intdiv(2 * $n, 3);
        $nums[$i] = 10 ** 9 + 1; // the only odd values
        $nums[$j] = 10 ** 9 + 3;
        $started = hrtime(true);
        $result = A02::twoSum($nums, 2 * 10 ** 9 + 4);
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertSame([$i, $j], $result);
        self::assertLessThan(self::TIME_LIMIT, $elapsed, sprintf('took %.3fs - aim for O(n)', $elapsed));
    }
}
