<?php

declare(strict_types=1);

namespace Exercises\C03;

require_once __DIR__ . '/C03.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;
use Random\Engine\Mt19937;
use Random\Randomizer;

/** Suite tests for C3 — Calculator (challenges/c03-calculator). */
final class C03SuiteTest extends TestCase
{
    /** @return iterable<array{string, list<string>}> */
    public static function tokenizeCases(): iterable
    {
        yield ['', []];
        yield ["  \t ", []];
        yield ['12+3', ['12', '+', '3']];
        yield ['.5*5.', ['.5', '*', '5.']];
        yield ['2***3', ['2', '**', '*', '3']];
        yield ['((1))', ['(', '(', '1', ')', ')']];
        yield ['10/-2', ['10', '/', '-', '2']];
    }

    /** @param list<string> $tokens */
    #[DataProvider('tokenizeCases')]
    public function testTokenizeEdgeCases(string $expr, array $tokens): void
    {
        self::assertSame($tokens, C03::tokenize($expr));
    }

    /** @return iterable<array{string}> */
    public static function tokenizeRejects(): iterable
    {
        foreach (['3..2', '1.2.3', '.', '1 . 2', '1e5', '5 % 2', '1_000', '2 ^ 3', 'a', '١', '٣.٥', '²'] as $expr) {
            yield [$expr];
        }
    }

    #[DataProvider('tokenizeRejects')]
    public function testTokenizeRejects(string $expr): void
    {
        $this->expectException(CalcError::class);
        C03::tokenize($expr);
    }

    /** @return iterable<array{string, int|float}> */
    public static function valid(): iterable
    {
        // Types: / always gives a float, everything else keeps ints exact.
        yield ['6 / 3', 2.0];
        yield ['1.5 + 1.5', 3.0];
        yield ['2 ** 62', 2 ** 62];
        yield ['3037000499 * 3037000499', 9_223_372_030_926_249_001];
        yield ['9223372036854775807', PHP_INT_MAX];
        yield ['-9223372036854775807 - 1', PHP_INT_MIN];
        yield ['2.0 ** 100', 1.2676506002282294e30];
        yield ['2 ** 0.5', 2 ** 0.5];
        yield ['0 ** 0', 1];
        // Unary operators and their precedence around **.
        yield ['+-+3', -3];
        yield ['-(-(3))', 3];
        yield ['- 2 ** -2', -0.25];
        yield ['2 ** -2 ** 2', 0.0625];
        yield ['-2 ** 2 ** 0', -2];
        yield ['2 ** -(1 + 1)', 0.25];
        yield ['-(2) ** 2', -4];
        yield ['+2 ** 2', 4];
        // Precedence and associativity.
        yield ['2 * 3 + 4 * 5', 26];
        yield ['2 + 3 * 4 ** 2 / 8 - 1', 7.0];
        yield ['(2 + 3) * (4 - 1) / 5', 3.0];
        yield ['10 - 2 - 3 - 4', 1];
        yield ['64 / 4 / 2 / 2', 4.0];
        yield ['2 * 3 / 4 * 5', 7.5];
        yield ['1 - - 1', 2];
        yield ['7 - -7', 14];
        // Floats, including the dotted forms Python accepts.
        yield ['0.1 + 0.2', 0.1 + 0.2];
        yield ['.5 * 2', 1.0];
        yield ['5. + 1', 6.0];
        yield ['3.0 * 2', 6.0];
        yield [str_repeat('(', 50) . '1' . str_repeat(')', 50), 1];
    }

    #[DataProvider('valid')]
    public function testMatchesPython(string $expr, int|float $expected): void
    {
        self::assertSame($expected, C03::evaluate($expr));
    }

    public function testLongFlatExpression(): void
    {
        self::assertSame(5001, C03::evaluate(str_repeat('1 + ', 5000) . '1'));
        self::assertSame(5000, C03::evaluate('10000 - ' . implode(' - ', array_fill(0, 5000, '1'))));
    }

    /** @return iterable<array{string}> */
    public static function invalid(): iterable
    {
        $exprs = [
            '+', '-', '*1', '1 *', '**2', '(', ')', ')(', '((1)', '(1))', '(1)(2)', '2(3)', '(2)3', '2 ** ** 3',
            '2 *** 3', '2 // 3', '1 + * 2', '1 / 0.0', '5 / (3 - 3.0)', '0 ** -1', '0.0 ** -2', '1 . 2', '١ + 1',
        ];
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

    /** @return iterable<array{string}> */
    public static function outOfRange(): iterable
    {
        // Python's ints have no limit, PHP's have 64 bits. A result that doesn't fit throws instead of
        // silently turning into a float.
        yield ['2 ** 63'];
        yield ['2 ** 100'];
        yield ['123456789123456789 * 987654321987654321'];
        yield ['10 ** 20 + 1'];
        yield ['9223372036854775807 + 1'];
        yield ['-9223372036854775807 - 2'];
        yield ['9223372036854775808'];
        yield ['-(-9223372036854775807 - 1)'];
        // Float overflow throws, as in Python.
        yield ['2.0 ** 10000'];
        // Python gives a complex number here.
        yield ['(0 - 8) ** 0.5'];
    }

    #[DataProvider('outOfRange')]
    public function testResultsOutOfRangeThrow(string $expr): void
    {
        $this->expectException(CalcError::class);
        C03::evaluate($expr);
    }

    public function testRandomExpressionsMatchAnOracle(): void
    {
        $rng = new Randomizer(new Mt19937(3));
        $tokens = ['0', '1', '2', '3', '0.5', '3.5', '.5', '.', '+', '-', '*', '/', '**', '(', ')'];
        for ($checked = 0; $checked < 10_000;) {
            $parts = [];
            for ($n = $rng->getInt(1, 9); $n > 0; $n--) {
                $parts[] = $tokens[$rng->getInt(0, count($tokens) - 1)];
            }
            if (count(array_keys($parts, '**', true)) > 2) { // keep powers small
                continue;
            }
            $expr = implode(' ', $parts);
            $expected = self::oracle($parts);
            if ($expected === null) {
                try {
                    $result = C03::evaluate($expr);
                    self::fail("'$expr' gave $result instead of throwing CalcError");
                } catch (CalcError) {
                }
            } else {
                self::assertSame($expected, C03::evaluate($expr), $expr);
            }
            $checked++;
        }
    }

    public function testDoesNotUsePhpsCompiler(): void
    {
        $forbidden = [T_EVAL, T_INCLUDE, T_INCLUDE_ONCE, T_REQUIRE, T_REQUIRE_ONCE];
        foreach (\PhpToken::tokenize(file_get_contents(__DIR__ . '/C03.php')) as $token) {
            self::assertFalse($token->is($forbidden), "uses {$token->text}");
        }
    }

    /**
     * What Python makes of the space-separated tokens, or null where it raises or gives something other than an
     * int or a float. PHP's own evaluator agrees with Python's grammar and types for these tokens, except that
     * "." is string concatenation and / keeps an exact int quotient an int. Multiplying by 1.0 just before each
     * / turns its left operand into a float, as * and / group left to right, and leaves the syntax as valid or
     * invalid as it was. The ints stay small, so they don't overflow.
     *
     * @param list<string> $parts
     */
    private static function oracle(array $parts): int|float|null
    {
        if (in_array('.', $parts, true)) {
            return null;
        }
        $code = implode(' ', array_map(static fn(string $part): string => $part === '/' ? '* 1.0 /' : $part, $parts));
        try {
            // A zero base with a negative exponent is deprecated in PHP and gives INF, which is rejected below.
            $result = @eval("return $code;");
        } catch (\Throwable) { // ParseError, DivisionByZeroError, or Error from "(1) (2)"
            return null;
        }
        if (!is_int($result) && !is_float($result)) {
            return null;
        }
        // INF is Python's ZeroDivisionError, and NAN its complex result of a negative base to a fractional power.
        return is_float($result) && !is_finite($result) ? null : $result;
    }
}
