<?php

declare(strict_types=1);

namespace Exercises\A01;

/** A1 — Clean palindrome: reference solution. */
final class A01
{
    /**
     * Returns true if $s, a UTF-8 string, is a palindrome ignoring case and non-alphanumerics.
     *
     * Two byte offsets move inward one character at a time, skipping ignored characters, so no
     * cleaned copy is built: O(n) time, O(1) extra space.
     */
    public static function isPalindrome(string $s): bool
    {
        $left = 0;
        $right = strlen($s); // the bytes from $left up to $right are the part not checked yet
        while ($left < $right) {
            $l = self::firstChar($s, $left);
            if (!self::isAlnum($l)) {
                $left += strlen($l);
                continue;
            }
            $r = self::lastChar($s, $right);
            if (!self::isAlnum($r)) {
                $right -= strlen($r);
                continue;
            }
            if (mb_convert_case($l, MB_CASE_FOLD) !== mb_convert_case($r, MB_CASE_FOLD)) {
                return false;
            }
            $left += strlen($l);
            $right -= strlen($r);
        }
        return true;
    }

    /** Returns the character that starts at byte offset $start. Its first byte gives its length. */
    private static function firstChar(string $s, int $start): string
    {
        $lead = ord($s[$start]);
        $length = match (true) {
            $lead < 0x80 => 1,
            $lead < 0xE0 => 2,
            $lead < 0xF0 => 3,
            default => 4,
        };
        return substr($s, $start, $length);
    }

    /** Returns the character that ends just before byte offset $end, stepping back over continuation bytes. */
    private static function lastChar(string $s, int $end): string
    {
        $start = $end - 1;
        while ((ord($s[$start]) & 0xC0) === 0x80) {
            $start--;
        }
        return substr($s, $start, $end - $start);
    }

    private static function isAlnum(string $char): bool
    {
        return preg_match('/[\p{L}\p{N}]/u', $char) === 1;
    }
}
