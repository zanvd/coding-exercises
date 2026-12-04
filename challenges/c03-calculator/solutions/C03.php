<?php

declare(strict_types=1);

namespace Exercises\C03;

/** Thrown for every malformed expression, every division by zero and every result out of range. */
final class CalcError extends \RuntimeException
{
}

/** C3 — Calculator: reference solution. */
final class C03
{
    private const string DIGITS = '0123456789.';
    private const string WHITESPACE = " \t\n\r\v\f";

    /**
     * Splits $expr into number and operator tokens, throwing CalcError on bad input.
     *
     * @return list<string>
     */
    public static function tokenize(string $expr): array
    {
        $tokens = [];
        $index = 0;
        $length = strlen($expr);
        while ($index < $length) {
            $index += strspn($expr, self::WHITESPACE, $index);
            if ($index === $length) {
                break;
            }

            $numberLength = strspn($expr, self::DIGITS, $index);
            if ($numberLength > 0) {
                $number = substr($expr, $index, $numberLength);
                if ($number === '.' || substr_count($number, '.') > 1) {
                    throw new CalcError("invalid number '$number'");
                }
                $tokens[] = $number;
                $index += $numberLength;
            } elseif (substr_compare($expr, '**', $index, 2) === 0) {
                $tokens[] = '**';
                $index += 2;
            } elseif (str_contains('+-*/()', $expr[$index])) {
                $tokens[] = $expr[$index];
                $index++;
            } else {
                throw new CalcError("unexpected character at position $index");
            }
        }
        return $tokens;
    }

    /** Evaluates $expr with Python's precedence and result types, throwing CalcError on errors. */
    public static function evaluate(string $expr): int|float
    {
        return new Parser(self::tokenize($expr))->parse();
    }
}

/**
 * Recursive descent over the tokens, one method per precedence level:
 *
 *     expression = term (("+" | "-") term)*
 *     term       = unary (("*" | "/") unary)*
 *     unary      = ("+" | "-") unary | power
 *     power      = primary ("**" unary)?
 *     primary    = NUMBER | "(" expression ")"
 */
final class Parser
{
    private int $position = 0;

    /** @param list<string> $tokens */
    public function __construct(private readonly array $tokens)
    {
    }

    public function parse(): int|float
    {
        if ($this->tokens === []) {
            throw new CalcError('empty expression');
        }
        $value = $this->expression();
        if ($this->peek() !== null) {
            throw new CalcError("unexpected token '{$this->peek()}'");
        }
        return $value;
    }

    private function expression(): int|float
    {
        $value = $this->term();
        while (in_array($this->peek(), ['+', '-'], true)) {
            $operator = $this->advance();
            $value = self::apply($operator, $value, $this->term());
        }
        return $value;
    }

    private function term(): int|float
    {
        $value = $this->unary();
        while (in_array($this->peek(), ['*', '/'], true)) {
            $operator = $this->advance();
            $value = self::apply($operator, $value, $this->unary());
        }
        return $value;
    }

    private function unary(): int|float
    {
        $token = $this->peek();
        if ($token === '+' || $token === '-') {
            $this->advance();
            $value = $this->unary();
            return $token === '-' ? self::checked(-$value, is_int($value)) : $value;
        }
        return $this->power();
    }

    private function power(): int|float
    {
        $value = $this->primary();
        if ($this->peek() === '**') {
            $this->advance();
            $value = self::apply('**', $value, $this->unary());
        }
        return $value;
    }

    private function primary(): int|float
    {
        $token = $this->advance();
        if ($token === null) {
            throw new CalcError('unexpected end of expression');
        }
        if ($token === '(') {
            $value = $this->expression();
            if ($this->advance() !== ')') {
                throw new CalcError('missing closing parenthesis');
            }
            return $value;
        }
        if (in_array($token, ['+', '-', '*', '/', '**', ')'], true)) {
            throw new CalcError("unexpected operator '$token'");
        }
        // The tokenizer only lets through well-formed numbers, which PHP reads as numeric strings.
        // One without a dot that doesn't fit in an int comes back as a float.
        return self::checked(+$token, !str_contains($token, '.'));
    }

    /**
     * Applies a binary operator, keeping Python's result types: / always gives a float, and the other
     * operators keep two ints an int, except ** with a negative exponent.
     */
    private static function apply(string $operator, int|float $left, int|float $right): int|float
    {
        $zero = $right === 0 || $right === 0.0;
        if (($operator === '/' && $zero) || ($operator === '**' && ($left === 0 || $left === 0.0) && $right < 0)) {
            throw new CalcError('division by zero');
        }

        $result = match ($operator) {
            '+' => $left + $right,
            '-' => $left - $right,
            '*' => $left * $right,
            '/' => fdiv($left, $right),
            '**' => $left ** $right,
        };
        $intOperands = is_int($left) && is_int($right);
        return self::checked($result, $intOperands && $operator !== '/' && !($operator === '**' && $right < 0));
    }

    /**
     * Returns $result if it is a real, finite number, and an int when $wantInt. PHP turns an int result that
     * doesn't fit in 64 bits into a float, which would silently lose precision.
     */
    private static function checked(int|float $result, bool $wantInt): int|float
    {
        if ($wantInt && is_float($result)) {
            throw new CalcError('integer overflow');
        }
        if (is_float($result) && !is_finite($result)) {
            throw new CalcError(is_nan($result) ? 'result is not a real number' : 'result too large');
        }
        return $result;
    }

    private function peek(): ?string
    {
        return $this->tokens[$this->position] ?? null;
    }

    private function advance(): ?string
    {
        return $this->tokens[$this->position++] ?? null;
    }
}
