<?php

declare(strict_types=1);

namespace Exercises\A05;

require_once __DIR__ . '/A05.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;

/** Tests for A5 — Balanced brackets (algorithms/a05-balanced-brackets). */
final class A05Test extends TestCase
{
    /** @return iterable<array{string, bool}> */
    public static function cases(): iterable
    {
        yield ['([]{})', true];
        yield ['([)]', false];
        yield ['((', false];
        yield ['', true];
        yield ['}', false];
        yield ["print(x[0] + {'a': 1}['a'])", true];
    }

    #[DataProvider('cases')]
    public function testIsBalanced(string $s, bool $expected): void
    {
        self::assertSame($expected, A05::isBalanced($s));
    }
}
