<?php

declare(strict_types=1);

namespace Exercises\A05;

require_once __DIR__ . '/A05.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;

/** Suite tests for A5 — Balanced brackets (algorithms/a05-balanced-brackets). */
final class A05SuiteTest extends TestCase
{
    // Higher than Python's 1 s, since a PHP function call costs more. An O(n²) solution still takes minutes.
    private const float TIME_LIMIT = 2.0;

    /** @return iterable<array{string, bool}> */
    public static function edgeCases(): iterable
    {
        // Closers with an empty stack.
        yield [')', false];
        yield [']', false];
        yield ['a)b', false];
        yield ['())', false];
        // Counting alone is not enough: order matters.
        yield [')(', false];
        yield ['())(', false];
        yield ['][', false];
        // Mismatched types.
        yield ['(]', false];
        yield ['{)', false];
        yield ['[}', false];
        yield ['[(])', false];
        // Unclosed openers after a balanced prefix.
        yield ['()(', false];
        yield ['{[]', false];
        yield ['(((())', false];
        // Nested and sequential.
        yield ['{[()()]}', true];
        yield ['()[]{}', true];
        yield ['((()))', true];
        // No brackets at all, and characters that look like brackets but aren't.
        yield ['hello world', true];
        yield ['<(>)', true];
        yield ['<<', true];
        yield ["if (a < b) { x[i] = '>'; }", true];
        // Multi-byte characters are ignored like any other character.
        yield ['(é[日]本)', true];
        yield ['(é]', false];
    }

    #[DataProvider('edgeCases')]
    public function testEdgeCases(string $s, bool $expected): void
    {
        self::assertSame($expected, A05::isBalanced($s));
    }

    public function testDeepNesting(): void
    {
        $depth = 100_000;
        self::assertTrue(A05::isBalanced(str_repeat('([{', $depth) . str_repeat('}])', $depth)));
        self::assertFalse(A05::isBalanced(
            str_repeat('([{', $depth) . str_repeat('}])', $depth - 1) . '})]',
        ));
    }

    public function testLargeInputIsFast(): void
    {
        // Repeatedly deleting "()" pairs from the string is O(n^2) on deep nesting.
        $depth = 250_000;
        $s = str_repeat('(', $depth) . '[x]' . str_repeat(')', $depth);
        $started = hrtime(true);
        $result = A05::isBalanced($s);
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertTrue($result);
        self::assertLessThan(self::TIME_LIMIT, $elapsed, sprintf('took %.3fs - aim for one O(n) pass', $elapsed));
    }
}
