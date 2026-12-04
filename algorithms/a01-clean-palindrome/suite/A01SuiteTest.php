<?php

declare(strict_types=1);

namespace Exercises\A01;

require_once __DIR__ . '/A01.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;

/** Suite tests for A1 — Clean palindrome (algorithms/a01-clean-palindrome). */
final class A01SuiteTest extends TestCase
{
    // Higher than Python's 1 s, since a PHP function call costs more. An O(n²) solution still takes minutes.
    private const float TIME_LIMIT = 2.0;

    /** @return iterable<array{string, bool}> */
    public static function edgeCases(): iterable
    {
        yield ['a', true];
        yield ['ab', false];
        yield ['Aa', true];
        yield ['AbBa', true];
        // Digits count as alphanumeric, so they can't be skipped.
        yield ['a1', false];
        yield ['1a2', false];
        yield ['12321', true];
        yield ['1b1', true];
        // Lopsided punctuation: the offsets skip different amounts on each side.
        yield ['a.', true];
        yield ['.a', true];
        yield ['!!a!!!', true];
        yield [',,a,b,,,a', true];
        yield [',,a,b,,,c', false];
        yield ['Was it a car or a cat I saw?', true];
        yield ['ab-ba!', true];
        yield ['ab-ca', false];
        // Only non-alphanumerics: the skip loops must stay in bounds.
        yield ['!', true];
        yield ["  \t\n ", true];
        yield ['_-_', true];
        // Multi-byte characters count as one character each, not as their bytes.
        yield ['é', true];
        yield ['éa', false];
        yield ['aé', false];
        yield ['Ésé', true];
        yield ['日本日', true];
        yield ['日本', false];
    }

    #[DataProvider('edgeCases')]
    public function testEdgeCases(string $s, bool $expected): void
    {
        self::assertSame($expected, A01::isPalindrome($s));
    }

    public function testMismatchInTheMiddle(): void
    {
        $s = str_repeat('a', 500) . 'bc' . str_repeat('a', 500);
        self::assertFalse(A01::isPalindrome($s));
    }

    public function testNoCleanedCopyIsBuilt(): void
    {
        $s = str_repeat('Ab, c!', 50_000) . str_repeat('c, bA', 50_000);
        self::assertTrue(A01::isPalindrome($s)); // warm up anything lazily allocated
        memory_reset_peak_usage();
        $before = memory_get_usage();
        $result = A01::isPalindrome($s);
        $peak = memory_get_peak_usage() - $before;
        self::assertTrue($result);
        self::assertLessThan(64 * 1024, $peak, sprintf(
            'peak allocation was %d bytes for a %d-byte input - compare in place instead of building a cleaned or '
            . 'reversed copy',
            $peak,
            strlen($s),
        ));
    }

    public function testLargeInputIsFast(): void
    {
        $half = str_repeat('Ab, c! 1', 125_000);
        $s = $half . strrev($half);
        $started = hrtime(true);
        $result = A01::isPalindrome($s);
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertTrue($result);
        self::assertLessThan(self::TIME_LIMIT, $elapsed, sprintf('took %.3fs - aim for O(n)', $elapsed));
    }
}
