<?php

declare(strict_types=1);

namespace Exercises\A02;

require_once __DIR__ . '/A02.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;

/** Tests for A2 — Two sum (algorithms/a02-two-sum). */
final class A02Test extends TestCase
{
    private const float TIME_LIMIT = 2.0;

    /** @return iterable<array{list<int>, int, array{int, int}}> */
    public static function cases(): iterable
    {
        yield [[2, 7, 11, 15], 9, [0, 1]];
        yield [[3, 2, 4], 6, [1, 2]];
        yield [[3, 3], 6, [0, 1]];
        yield [[-1, -2, -3, -4, -5], -8, [2, 4]];
    }

    /**
     * @param list<int> $nums
     * @param array{int, int} $expected
     */
    #[DataProvider('cases')]
    public function testTwoSum(array $nums, int $target, array $expected): void
    {
        self::assertSame($expected, A02::twoSum($nums, $target));
    }

    public function testLargeInputIsFast(): void
    {
        $nums = range(0, 99_999);
        $started = hrtime(true);
        $result = A02::twoSum($nums, 199_997);
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertSame([99_998, 99_999], $result);
        self::assertLessThan(self::TIME_LIMIT, $elapsed, sprintf('took %.3fs - aim for O(n)', $elapsed));
    }
}
