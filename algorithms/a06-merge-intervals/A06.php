<?php

declare(strict_types=1);

namespace Exercises\A06;

/**
 * A6 — Merge intervals.
 *
 * Merge every overlapping or touching interval and return the result sorted by start. The
 * input may be unsorted and must not be mutated.
 */
final class A06
{
    /**
     * Returns the merged intervals, sorted by start, without mutating the input.
     *
     * @param list<array{int, int}> $intervals each interval is [start, end] with start <= end
     * @return list<array{int, int}>
     */
    public static function mergeIntervals(array $intervals): array
    {
        throw new \LogicException('implement mergeIntervals');
    }
}
