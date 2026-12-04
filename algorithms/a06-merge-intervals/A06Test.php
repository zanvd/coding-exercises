<?php

declare(strict_types=1);

namespace Exercises\A06;

require_once __DIR__ . '/A06.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;

/** Tests for A6 — Merge intervals (algorithms/a06-merge-intervals). */
final class A06Test extends TestCase
{
    /** @return iterable<array{list<array{int, int}>, list<array{int, int}>}> */
    public static function cases(): iterable
    {
        yield [[[1, 3], [2, 6], [8, 10], [15, 18]], [[1, 6], [8, 10], [15, 18]]];
        yield [[[1, 4], [4, 5]], [[1, 5]]];
        yield [[[5, 6], [1, 2]], [[1, 2], [5, 6]]];
        yield [[], []];
        yield [[[1, 10], [2, 3], [4, 5]], [[1, 10]]];
    }

    /**
     * @param list<array{int, int}> $intervals
     * @param list<array{int, int}> $expected
     */
    #[DataProvider('cases')]
    public function testMergeIntervals(array $intervals, array $expected): void
    {
        self::assertSame($expected, A06::mergeIntervals($intervals));
    }

    public function testMergeIntervalsDoesNotMutateInput(): void
    {
        $data = [[2, 3], [1, 2]];
        A06::mergeIntervals($data);
        self::assertSame([[2, 3], [1, 2]], $data, 'input was mutated');
    }
}
