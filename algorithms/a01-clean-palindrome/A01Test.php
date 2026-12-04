<?php

declare(strict_types=1);

namespace Exercises\A01;

require_once __DIR__ . '/A01.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;

/** Tests for A1 — Clean palindrome (algorithms/a01-clean-palindrome). */
final class A01Test extends TestCase
{
    /** @return iterable<array{string, bool}> */
    public static function cases(): iterable
    {
        yield ['A man, a plan, a canal: Panama', true];
        yield ['race a car', false];
        yield ['', true];
        yield ['.,!', true];
        yield ["No 'x' in Nixon", true];
        yield ['0P', false];
    }

    #[DataProvider('cases')]
    public function testIsPalindrome(string $s, bool $expected): void
    {
        self::assertSame($expected, A01::isPalindrome($s));
    }
}
