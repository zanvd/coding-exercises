<?php

declare(strict_types=1);

namespace Exercises\A06;

/** A6 — Merge intervals: reference solution. */
final class A06
{
    /**
     * Returns merged intervals sorted by start, leaving the input untouched.
     *
     * Sort by start, then sweep while extending the last merged interval:
     * O(n log n) time, O(n) space.
     *
     * @param list<array{int, int}> $intervals
     * @return list<array{int, int}>
     */
    public static function mergeIntervals(array $intervals): array
    {
        usort($intervals, static fn(array $a, array $b): int => $a[0] <=> $b[0]); // sorts the local copy
        $merged = [];
        foreach ($intervals as [$start, $end]) {
            $last = count($merged) - 1;
            if ($last >= 0 && $start <= $merged[$last][1]) {
                $merged[$last][1] = max($merged[$last][1], $end);
            } else {
                $merged[] = [$start, $end];
            }
        }
        return $merged;
    }
}
