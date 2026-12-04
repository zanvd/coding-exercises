<?php

declare(strict_types=1);

namespace Exercises\A14;

require_once __DIR__ . '/A14.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;
use Random\Engine\Mt19937;
use Random\Randomizer;

/** Suite tests for A14 — Course order (algorithms/a14-course-order). */
final class A14SuiteTest extends TestCase
{
    private const float TIME_LIMIT = 1.0;

    /**
     * @param list<array{int, int}> $prereqs
     * @param list<int> $order
     */
    private static function isValidOrder(int $n, array $prereqs, array $order): bool
    {
        $position = array_flip($order);
        if (count($order) !== $n || count($position) !== $n) {
            return false;
        }
        for ($course = 0; $course < $n; $course++) {
            if (!isset($position[$course])) {
                return false;
            }
        }
        foreach ($prereqs as [$course, $prereq]) {
            if ($position[$prereq] >= $position[$course]) {
                return false;
            }
        }
        return true;
    }

    /**
     * Edges that all point forward along a hidden random order of the courses.
     *
     * @return list<array{int, int}>
     */
    private static function randomDag(Randomizer $rng, int $n, int $edges): array
    {
        $hidden = $rng->shuffleArray(range(0, $n - 1));
        $prereqs = [];
        for ($i = 0; $i < $edges; $i++) {
            $a = $rng->getInt(0, $n - 1);
            $b = $rng->getInt(0, $n - 2);
            if ($b >= $a) {
                $b++;
            }
            $prereqs[] = [$hidden[max($a, $b)], $hidden[min($a, $b)]];
        }
        return $prereqs;
    }

    /** @return iterable<array{int, list<array{int, int}>}> */
    public static function validOrders(): iterable
    {
        // Repeated pairs must not count twice.
        yield [2, [[1, 0], [1, 0]]];
        yield [3, [[2, 0], [2, 1], [2, 0]]];
        // Courses with no prerequisites and no dependants still appear.
        yield [5, [[1, 0]]];
        // Separate components.
        yield [6, [[1, 0], [3, 2], [5, 4]]];
        // Numbered against the dependency direction.
        yield [4, [[0, 1], [1, 2], [2, 3]]];
        // Fan-in and fan-out.
        yield [6, [[5, 0], [5, 1], [5, 2], [5, 3], [5, 4]]];
        yield [6, [[1, 0], [2, 0], [3, 0], [4, 0], [5, 0]]];
    }

    /** @param list<array{int, int}> $prereqs */
    #[DataProvider('validOrders')]
    public function testValidOrders(int $n, array $prereqs): void
    {
        self::assertTrue(self::isValidOrder($n, $prereqs, A14::courseOrder($n, $prereqs)));
    }

    /** @return iterable<array{int, list<array{int, int}>}> */
    public static function cycles(): iterable
    {
        // The cycle is in a component that doesn't contain course 0.
        yield [4, [[1, 0], [3, 2], [2, 3]]];
        // The cycle is downstream of a valid chain.
        yield [4, [[1, 0], [2, 1], [3, 2], [1, 3]]];
        // A self-loop among ordinary prerequisites.
        yield [3, [[1, 0], [2, 2]]];
        yield [5, [[0, 1], [1, 2], [2, 3], [3, 4], [4, 0]]];
    }

    /** @param list<array{int, int}> $prereqs */
    #[DataProvider('cycles')]
    public function testCyclesReturnEmpty(int $n, array $prereqs): void
    {
        self::assertSame([], A14::courseOrder($n, $prereqs));
    }

    public function testNoCourses(): void
    {
        self::assertSame([], A14::courseOrder(0, []));
    }

    public function testDoesNotMutateInput(): void
    {
        // PHP arrays are values, so the callee can only change its own copy and this holds trivially. It stays as a
        // cheap snapshot check anyway.
        $prereqs = [[3, 1], [1, 0], [3, 2], [2, 0]];
        $before = $prereqs;
        A14::courseOrder(4, $prereqs);
        self::assertSame($before, $prereqs, 'input was mutated');
    }

    public function testRandomGraphs(): void
    {
        $rng = new Randomizer(new Mt19937(14));
        for ($round = 0; $round < 200; $round++) {
            $n = $rng->getInt(2, 12);
            $prereqs = self::randomDag($rng, $n, $rng->getInt(0, 20));
            $message = $n . ' ' . json_encode($prereqs);
            self::assertTrue(self::isValidOrder($n, $prereqs, A14::courseOrder($n, $prereqs)), $message);
            if ($prereqs !== []) {
                // Adding any existing edge in reverse closes a cycle.
                [$course, $prereq] = $prereqs[$rng->getInt(0, count($prereqs) - 1)];
                $cyclic = [...$prereqs, [$prereq, $course]];
                self::assertSame([], A14::courseOrder($n, $cyclic), $message);
            }
        }
    }

    public function testLongChainNumberedBackwards(): void
    {
        $n = 100_000;
        $chain = [];
        for ($i = 0; $i < $n - 1; $i++) {
            $chain[] = [$i, $i + 1];
        }
        self::assertSame(range($n - 1, 0), A14::courseOrder($n, $chain));
    }

    public function testLongCycle(): void
    {
        $n = 100_000;
        $cycle = [[0, $n - 1]];
        for ($i = 1; $i < $n; $i++) {
            $cycle[] = [$i, $i - 1];
        }
        self::assertSame([], A14::courseOrder($n, $cycle));
    }

    public function testDenseGraphIsFast(): void
    {
        $rng = new Randomizer(new Mt19937(140));
        $n = 20_000;
        $prereqs = self::randomDag($rng, $n, 200_000);
        $started = hrtime(true);
        $order = A14::courseOrder($n, $prereqs);
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertTrue(self::isValidOrder($n, $prereqs, $order));
        self::assertLessThan(self::TIME_LIMIT, $elapsed, sprintf('took %.3fs - aim for O(V + E)', $elapsed));
    }
}
