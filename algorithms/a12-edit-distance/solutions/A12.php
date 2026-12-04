<?php

declare(strict_types=1);

namespace Exercises\A12;

/** A12 — Edit distance: reference solution. */
final class A12
{
    /**
     * Returns the Levenshtein distance between $a and $b, comparing bytes.
     *
     * One-row dynamic programming over the longer string: O(n × m) time, O(min(n, m)) space.
     */
    public static function editDistance(string $a, string $b): int
    {
        if (strlen($a) < strlen($b)) {
            [$a, $b] = [$b, $a];
        }

        // $b is the shorter string, so every row has strlen($b) + 1 entries.
        $m = strlen($b);
        $prev = range(0, $m);
        for ($i = 1, $n = strlen($a); $i <= $n; $i++) {
            $cur = [$i];
            for ($j = 1; $j <= $m; $j++) {
                $cur[$j] = $a[$i - 1] === $b[$j - 1]
                    ? $prev[$j - 1]
                    : 1 + min($prev[$j - 1], $prev[$j], $cur[$j - 1]);
            }
            $prev = $cur;
        }
        return $prev[$m];
    }
}
