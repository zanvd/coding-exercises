<?php

declare(strict_types=1);

namespace Exercises\A11;

require_once __DIR__ . '/A11.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;
use Random\Engine\Mt19937;
use Random\Randomizer;

/** Suite tests for A11 — Fewest coins (algorithms/a11-fewest-coins). */
final class A11SuiteTest extends TestCase
{
    // Higher than Python's 1 s, since a PHP function call costs more.
    private const float TIME_LIMIT = 2.0;

    /**
     * Breadth-first search over remaining amounts: the first hit uses fewest coins.
     *
     * @param list<int> $coins
     */
    private static function bruteForce(array $coins, int $amount): int
    {
        $frontier = [$amount => true];
        $seen = $frontier;
        $steps = 0;
        while ($frontier !== []) {
            if (isset($frontier[0])) {
                return $steps;
            }
            $next = [];
            foreach (array_keys($frontier) as $left) {
                foreach ($coins as $coin) {
                    if ($left - $coin >= 0 && !isset($seen[$left - $coin])) {
                        $next[$left - $coin] = true;
                    }
                }
            }
            $seen += $next;
            $frontier = $next;
            $steps++;
        }
        return -1;
    }

    /** @return iterable<array{list<int>, int, int}> */
    public static function edgeCases(): iterable
    {
        yield [[], 0, 0];
        yield [[], 5, -1];
        yield [[7], 14, 2];
        yield [[7], 3, -1];
        yield [[10, 1], 3, 3];
        // Greedy picks too many coins, or gets stuck.
        yield [[1, 5, 6, 9], 11, 2];
        yield [[2, 5], 6, 3];
        yield [[3, 5], 9, 3];
        yield [[3, 7, 405, 436], 8839, 25];
        // Order and duplicates in the coin list don't matter.
        yield [[5, 1, 5, 2], 11, 3];
        yield [[25, 10, 1], 30, 3];
    }

    /** @param list<int> $coins */
    #[DataProvider('edgeCases')]
    public function testEdgeCases(array $coins, int $amount, int $expected): void
    {
        self::assertSame($expected, A11::coinChange($coins, $amount));
    }

    public function testDoesNotMutateInput(): void
    {
        $coins = [5, 2, 1];
        A11::coinChange($coins, 11);
        self::assertSame([5, 2, 1], $coins, 'input was mutated');
    }

    public function testRandomCasesMatchBruteForce(): void
    {
        $rng = new Randomizer(new Mt19937(11));
        for ($i = 0; $i < 200; $i++) {
            $coins = array_slice($rng->shuffleArray(range(1, 29)), 0, $rng->getInt(1, 4));
            $amount = $rng->getInt(0, 120);
            self::assertSame(
                self::bruteForce($coins, $amount),
                A11::coinChange($coins, $amount),
                sprintf('coins=[%s], amount=%d', implode(', ', $coins), $amount),
            );
        }
    }

    public function testLargerAmountIsFast(): void
    {
        $started = hrtime(true);
        $result = A11::coinChange([1, 5, 10, 25, 50, 100], 100_000);
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertSame(1000, $result);
        self::assertLessThan(self::TIME_LIMIT, $elapsed, sprintf('took %.3fs - aim for O(amount x coins)', $elapsed));
    }

    public function testUnreachableLargeAmountIsFast(): void
    {
        $started = hrtime(true);
        $result = A11::coinChange([4, 6, 10], 99_999); // all even, odd amount
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertSame(-1, $result);
        self::assertLessThan(self::TIME_LIMIT, $elapsed, sprintf('took %.3fs - aim for O(amount x coins)', $elapsed));
    }
}
