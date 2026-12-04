<?php

declare(strict_types=1);

namespace Exercises\C03;

require_once __DIR__ . '/C03.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;

/** Tests for C3 — Calculator (challenges/c03-calculator). */
final class C03Test extends TestCase
{
    public function testTokenize(): void
    {
        self::assertSame(['3.5', '*', '(', '2', '-', '-', '1', ')'], C03::tokenize('3.5*(2 - -1)'));
        self::assertSame(['2', '**', '3'], C03::tokenize('2**3'));
        self::assertSame(['2', '*', '*', '3'], C03::tokenize('2 * * 3'));
        $this->expectException(CalcError::class);
        C03::tokenize('2 + x');
    }

    /** @return iterable<array{string, int|float}> */
    public static function valid(): iterable
    {
        // What Python gives, type included: 6 / 3 is 2.0, but 2 * 3 is 6.
        yield ['1 + 2 * 3', 7];
        yield ['(1 + 2) * 3', 9];
        yield ['10 / 4', 2.5];
        yield ['2 ** 3 ** 2', 512];
        yield ['-2 ** 2', -4];
        yield ['(-2) ** 2', 4];
        yield ['2 * -3', -6];
        yield ['--3', 3];
        yield ['1 - 2 - 3', -4];
        yield ['100 / 10 / 5', 2.0];
        yield ['3.5 * (2 - -1)', 10.5];
        yield ['  42 ', 42];
        yield ['2 ** -1', 0.5];
        yield ['((((7))))', 7];
        yield ['8 / (3 - 1) ** 2 + 0.25', 2.25];
    }

    #[DataProvider('valid')]
    public function testMatchesPython(string $expr, int|float $expected): void
    {
        self::assertSame($expected, C03::evaluate($expr)); // assertSame also compares the type
    }

    /** @return iterable<array{string}> */
    public static function invalid(): iterable
    {
        $exprs = ['', '   ', '1 +', '(1 + 2', '1 + 2)', '2 * * 3', '1 2', '3..2', '()', 'abc', '1 / 0', '1 / (2 - 2)'];
        foreach ($exprs as $expr) {
            yield [$expr];
        }
    }

    #[DataProvider('invalid')]
    public function testRejectsBadInput(string $expr): void
    {
        $this->expectException(CalcError::class);
        C03::evaluate($expr);
    }

    public function testNoEvalUsed(): void
    {
        $tokens = \PhpToken::tokenize(file_get_contents(__DIR__ . '/C03.php'));
        foreach ($tokens as $token) {
            self::assertFalse($token->is(T_EVAL), 'uses eval');
        }
    }
}
