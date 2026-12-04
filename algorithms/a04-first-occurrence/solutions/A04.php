<?php

declare(strict_types=1);

namespace Exercises\A04;

/** A4 — First occurrence: reference solution. */
final class A04
{
    /**
     * Returns the index of the first $target in the sorted array, or -1.
     *
     * Hand-rolled lower-bound binary search: O(log n) time, O(1) space.
     *
     * @param list<int> $nums
     */
    public static function firstOccurrence(array $nums, int $target): int
    {
        $lo = 0;
        $hi = count($nums);
        while ($lo < $hi) {
            $mid = intdiv($lo + $hi, 2);
            if ($nums[$mid] < $target) {
                $lo = $mid + 1;
            } else {
                $hi = $mid;
            }
        }
        if ($lo < count($nums) && $nums[$lo] === $target) {
            return $lo;
        }
        return -1;
    }
}
