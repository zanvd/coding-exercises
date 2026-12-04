<?php

declare(strict_types=1);

namespace Exercises\A11;

/** A11 — Fewest coins: reference solution. */
final class A11
{
    /**
     * Returns the minimum number of coins summing to $amount, or -1.
     *
     * Bottom-up DP over amounts: O(amount × coins) time, O(amount) space.
     *
     * @param list<int> $coins
     */
    public static function coinChange(array $coins, int $amount): int
    {
        // No amount needs more than $amount coins, so $amount + 1 stands for "unreachable" and keeps the table ints.
        $unreachable = $amount + 1;
        $fewest = array_fill(0, $amount + 1, $unreachable);
        $fewest[0] = 0;
        for ($current = 1; $current <= $amount; $current++) {
            foreach ($coins as $coin) {
                if ($coin <= $current && $fewest[$current - $coin] + 1 < $fewest[$current]) {
                    $fewest[$current] = $fewest[$current - $coin] + 1;
                }
            }
        }
        return $fewest[$amount] === $unreachable ? -1 : $fewest[$amount];
    }
}
