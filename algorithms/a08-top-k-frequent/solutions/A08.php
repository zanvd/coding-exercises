<?php

declare(strict_types=1);

namespace Exercises\A08;

/** A8 — Top-k frequent: reference solution. */
final class A08
{
    /**
     * Returns the $k most frequent values, ties broken by smaller value.
     *
     * Count, then select $k with a bounded heap: O(n log k) time, O(n) space.
     *
     * @param list<int> $nums
     * @return list<int>
     */
    public static function topKFrequent(array $nums, int $k): array
    {
        // The heap's top is the worst value kept so far: the lowest count, then the largest value.
        $worstFirst = new \SplPriorityQueue();
        foreach (array_count_values($nums) as $value => $count) {
            $worstFirst->insert($value, [-$count, $value]);
            if (count($worstFirst) > $k) {
                $worstFirst->extract();
            }
        }

        $result = array_fill(0, $k, 0);
        for ($i = $k - 1; $i >= 0; $i--) {
            $result[$i] = $worstFirst->extract();
        }
        return $result;
    }
}
