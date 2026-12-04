<?php

declare(strict_types=1);

namespace Exercises\A06;

require_once __DIR__ . '/A06.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;
use Random\Engine\Mt19937;
use Random\Randomizer;

/** Suite tests for A6 — Merge intervals (algorithms/a06-merge-intervals). */
final class A06SuiteTest extends TestCase
{
    // Higher than Python's 1 s, since a PHP function call costs more. An O(n²) solution still takes minutes.
    private const float TIME_LIMIT = 2.0;

    /**
     * @param list<array{int, int}> $intervals
     * @return list<array{int, int}>
     */
    private static function bruteForce(array $intervals): array
    {
        $covered = [];
        foreach ($intervals as [$start, $end]) {
            // Doubled coordinates keep touching intervals connected and gaps apart.
            for ($point = 2 * $start; $point <= 2 * $end; $point++) {
                $covered[$point] = true;
            }
        }
        $points = array_keys($covered);
        sort($points);
        $merged = [];
        foreach ($points as $point) {
            $last = count($merged) - 1;
            if ($last >= 0 && $point === $merged[$last][1] + 1) {
                $merged[$last][1] = $point;
            } else {
                $merged[] = [$point, $point];
            }
        }
        return array_map(static fn(array $m): array => [intdiv($m[0], 2), intdiv($m[1], 2)], $merged);
    }

    /** @return iterable<array{list<array{int, int}>, list<array{int, int}>}> */
    public static function edgeCases(): iterable
    {
        yield [[[3, 7]], [[3, 7]]];
        yield [[[3, 3]], [[3, 3]]];
        yield [[[1, 1], [1, 1]], [[1, 1]]];
        // Adjacent integers are not touching.
        yield [[[1, 2], [3, 4]], [[1, 2], [3, 4]]];
        // Merges only show up after sorting.
        yield [[[6, 8], [1, 3], [2, 6]], [[1, 8]]];
        yield [[[4, 5], [1, 4], [0, 0]], [[0, 0], [1, 5]]];
        // The merged end is the max, not the last end seen.
        yield [[[1, 10], [2, 3], [4, 12]], [[1, 12]]];
        yield [[[1, 4], [1, 2]], [[1, 4]]];
        yield [[[1, 2], [1, 4]], [[1, 4]]];
        yield [[[-5, -1], [-2, 3]], [[-5, 3]]];
        yield [[[0, 0], [0, 5], [5, 5]], [[0, 5]]];
    }

    /**
     * @param list<array{int, int}> $intervals
     * @param list<array{int, int}> $expected
     */
    #[DataProvider('edgeCases')]
    public function testEdgeCases(array $intervals, array $expected): void
    {
        self::assertSame($expected, A06::mergeIntervals($intervals));
    }

    public function testDoesNotMutateInputOrInnerLists(): void
    {
        // PHP arrays are values, so the callee can only change its own copy and this holds trivially. It stays as a
        // cheap snapshot check anyway. Python's "inner lists were replaced" identity check has no PHP counterpart,
        // since nested arrays have no identity: comparing the whole nested structure is the closest check.
        $data = [[8, 10], [1, 3], [2, 6], [15, 18]];
        $before = $data;
        A06::mergeIntervals($data);
        self::assertSame($before, $data, 'input was mutated');
    }

    public function testResultDoesNotAliasInput(): void
    {
        // Trivially true in PHP (the result is a separate value), so the `is not` identity check is dropped and only
        // the change-the-result-then-compare-the-input check remains.
        $data = [[5, 6], [1, 2]];
        $result = A06::mergeIntervals($data);
        $result[0][1] = 99;
        self::assertSame([[5, 6], [1, 2]], $data, 'changing the result changed the input');
    }

    public function testRandomListsMatchBruteForce(): void
    {
        $rng = new Randomizer(new Mt19937(6));
        for ($round = 0; $round < 300; $round++) {
            $intervals = [];
            for ($k = $rng->getInt(0, 12); $k > 0; $k--) {
                $start = $rng->getInt(-10, 30);
                $intervals[] = [$start, $start + $rng->getInt(0, 6)];
            }
            self::assertSame(self::bruteForce($intervals), A06::mergeIntervals($intervals), json_encode($intervals));
        }
    }

    public function testLargeInputIsFast(): void
    {
        $rng = new Randomizer(new Mt19937(60));
        // Disjoint pairs [4i, 4i + 1] in random order: nothing merges.
        $intervals = [];
        for ($i = 0; $i < 100_000; $i++) {
            $intervals[] = [4 * $i, 4 * $i + 1];
        }
        $intervals = $rng->shuffleArray($intervals);
        $started = hrtime(true);
        $result = A06::mergeIntervals($intervals);
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertCount(100_000, $result);
        self::assertSame([399_996, 399_997], $result[99_999]);
        self::assertLessThan(self::TIME_LIMIT, $elapsed, sprintf('took %.3fs - aim for O(n log n)', $elapsed));
    }
}
