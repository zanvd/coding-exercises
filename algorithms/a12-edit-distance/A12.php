<?php

declare(strict_types=1);

namespace Exercises\A12;

/**
 * A12 — Edit distance.
 *
 * Return the minimum number of single-character inserts, deletes and substitutions that
 * turn a into b.
 */
final class A12
{
    /** Returns the Levenshtein distance between $a and $b. Strings are compared byte by byte, so assume ASCII. */
    public static function editDistance(string $a, string $b): int
    {
        throw new \LogicException('implement editDistance');
    }
}
