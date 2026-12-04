<?php

declare(strict_types=1);

namespace Exercises\A07;

/** A7 — Longest unique run: reference solution. */
final class A07
{
    /**
     * Returns the length of the longest substring of $s, a UTF-8 string, without repeated characters.
     *
     * Sliding window with last-seen positions: O(n) time, O(alphabet) space.
     */
    public static function longestUniqueSubstring(string $s): int
    {
        /** @var array<string, int> $lastSeen */
        $lastSeen = [];
        $left = 0;
        $best = 0;
        foreach (mb_str_split($s) as $right => $char) {
            if (isset($lastSeen[$char]) && $lastSeen[$char] >= $left) {
                $left = $lastSeen[$char] + 1;
            }
            $lastSeen[$char] = $right;
            $best = max($best, $right - $left + 1);
        }
        return $best;
    }
}
