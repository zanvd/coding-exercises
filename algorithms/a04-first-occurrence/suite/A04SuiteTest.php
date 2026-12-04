<?php

declare(strict_types=1);

namespace Exercises\A04;

require_once __DIR__ . '/A04.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;
use Random\Engine\Mt19937;
use Random\Randomizer;

/** Suite tests for A4 — First occurrence (algorithms/a04-first-occurrence). */
final class A04SuiteTest extends TestCase
{
    // Higher than Python's 1 s, since a PHP function call costs more. A linear scan still takes minutes.
    private const float TIME_LIMIT = 2.0;

    /** @return iterable<array{list<int>, int, int}> */
    public static function edgeCases(): iterable
    {
        yield [[4], 4, 0];
        yield [[4], 3, -1];
        yield [[4], 5, -1];
        yield [[1, 2, 3, 4, 5], 1, 0];
        yield [[1, 2, 3, 4, 5], 5, 4];
        yield [[1, 3, 5], 4, -1];
        yield [[1, 3, 5], 6, -1];
        yield [[1, 2, 2, 2, 2, 2, 2], 2, 1];
        yield [[2, 2, 2, 2, 2, 2, 3], 2, 0];
        yield [[1, 1, 2, 2, 3, 3], 3, 4];
        yield [[-5, -3, -3, 0, 0, 0, 7], -3, 1];
        yield [[-5, -3, -3, 0, 0, 0, 7], 0, 3];
    }

    /** @param list<int> $nums */
    #[DataProvider('edgeCases')]
    public function testEdgeCases(array $nums, int $target, int $expected): void
    {
        self::assertSame($expected, A04::firstOccurrence($nums, $target));
    }

    public function testDoesNotMutateInput(): void
    {
        $nums = [1, 2, 2, 2, 3];
        A04::firstOccurrence($nums, 2);
        self::assertSame([1, 2, 2, 2, 3], $nums, 'input was mutated');
    }

    public function testRandomListsMatchLinearScan(): void
    {
        $rng = new Randomizer(new Mt19937(4));
        for ($round = 0; $round < 500; $round++) {
            $nums = [];
            for ($k = $rng->getInt(0, 20); $k > 0; $k--) {
                $nums[] = $rng->getInt(-5, 5);
            }
            sort($nums);
            for ($target = -7; $target <= 7; $target++) {
                $found = array_search($target, $nums, true);
                $expected = $found === false ? -1 : $found;
                self::assertSame(
                    $expected,
                    A04::firstOccurrence($nums, $target),
                    sprintf('[%s], %d', implode(',', $nums), $target),
                );
            }
        }
    }

    public function testNoLibrarySearch(): void
    {
        $file = (new \ReflectionClass(A04::class))->getFileName();
        self::assertIsString($file);
        $banned = ['array_search', 'in_array', 'array_find', 'array_find_key', 'array_keys', 'array_flip'];
        $names = [\T_STRING, \T_NAME_QUALIFIED, \T_NAME_FULLY_QUALIFIED];
        foreach (token_get_all((string) file_get_contents($file)) as $token) {
            if (is_array($token) && in_array($token[0], $names, true)) {
                $name = strtolower(ltrim($token[1], '\\'));
                self::assertNotContains($name, $banned, "don't use $name");
            }
        }
    }

    public function testLongRunOfDuplicatesIsFast(): void
    {
        // A search that finds any copy and then walks left is O(n) here.
        $same = array_fill(0, 2_000_000, 7);
        $started = hrtime(true);
        for ($k = 0; $k < 1000; $k++) {
            self::assertSame(0, A04::firstOccurrence($same, 7));
        }
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertLessThan(self::TIME_LIMIT, $elapsed, sprintf('took %.3fs - aim for O(log n)', $elapsed));
    }

    public function testAbsentTargetIsFast(): void
    {
        $evens = range(0, 3_999_998, 2);
        $started = hrtime(true);
        for ($target = 1; $target <= 2000; $target += 2) {
            self::assertSame(-1, A04::firstOccurrence($evens, $target));
        }
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertLessThan(self::TIME_LIMIT, $elapsed, sprintf('took %.3fs - aim for O(log n)', $elapsed));
    }
}
