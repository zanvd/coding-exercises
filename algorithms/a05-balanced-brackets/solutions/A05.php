<?php

declare(strict_types=1);

namespace Exercises\A05;

/** A5 — Balanced brackets: reference solution. */
final class A05
{
    /**
     * Returns true if the brackets in $s are balanced and properly nested.
     *
     * One left-to-right scan with a stack of the closers still expected: O(n) time, O(n) space.
     */
    public static function isBalanced(string $s): bool
    {
        $expected = [];
        for ($i = 0, $n = strlen($s); $i < $n; $i++) {
            $char = $s[$i];
            switch ($char) {
                case '(':
                    $expected[] = ')';
                    break;
                case '[':
                    $expected[] = ']';
                    break;
                case '{':
                    $expected[] = '}';
                    break;
                case ')':
                case ']':
                case '}':
                    if (array_pop($expected) !== $char) {
                        return false;
                    }
                    break;
            }
        }
        return $expected === [];
    }
}
