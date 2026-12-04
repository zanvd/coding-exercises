<?php

declare(strict_types=1);

namespace Exercises\A02;

/** A2 — Two sum: reference solution. */
final class A02
{
    /**
     * Returns indices [i, j], i < j, of the pair summing to $target.
     *
     * One pass with a value-to-index array: O(n) time, O(n) space.
     *
     * @param list<int> $nums
     * @return array{int, int}
     */
    public static function twoSum(array $nums, int $target): array
    {
        $seen = [];
        foreach ($nums as $index => $value) {
            $complement = $target - $value;
            if (isset($seen[$complement])) {
                return [$seen[$complement], $index];
            }
            $seen[$value] = $index;
        }
        throw new \InvalidArgumentException('no valid pair');
    }
}
