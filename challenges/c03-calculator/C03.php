<?php

declare(strict_types=1);

namespace Exercises\C03;

/** Thrown for every malformed expression, every division by zero and every result out of range. */
final class CalcError extends \RuntimeException
{
}

/**
 * C3 — Calculator.
 *
 * Tokenize arithmetic expressions and evaluate them with Python's precedence and result types,
 * without using PHP's own parser. The tests reject eval and include here, so implement the
 * parser by hand.
 */
final class C03
{
    /**
     * Splits $expr into number and operator tokens, throwing CalcError on bad input.
     *
     * @return list<string>
     */
    public static function tokenize(string $expr): array
    {
        throw new \LogicException('implement tokenize');
    }

    /** Evaluates $expr, throwing CalcError on errors. */
    public static function evaluate(string $expr): int|float
    {
        throw new \LogicException('implement evaluate');
    }
}
