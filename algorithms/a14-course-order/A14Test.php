<?php

declare(strict_types=1);

namespace Exercises\A14;

require_once __DIR__ . '/A14.php';

use PHPUnit\Framework\TestCase;

/** Tests for A14 — Course order (algorithms/a14-course-order). */
final class A14Test extends TestCase
{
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

    public function testSimpleChain(): void
    {
        self::assertSame([0, 1], A14::courseOrder(2, [[1, 0]]));
    }

    public function testDiamondReturnsAValidOrder(): void
    {
        $prereqs = [[1, 0], [2, 0], [3, 1], [3, 2]];
        self::assertTrue(self::isValidOrder(4, $prereqs, A14::courseOrder(4, $prereqs)));
    }

    public function testTwoCourseCycleReturnsEmpty(): void
    {
        self::assertSame([], A14::courseOrder(2, [[1, 0], [0, 1]]));
    }

    public function testNoPrerequisites(): void
    {
        $order = A14::courseOrder(3, []);
        sort($order);
        self::assertSame([0, 1, 2], $order);
    }

    public function testSelfLoopReturnsEmpty(): void
    {
        self::assertSame([], A14::courseOrder(1, [[0, 0]]));
    }

    public function testThreeCourseCycleReturnsEmpty(): void
    {
        self::assertSame([], A14::courseOrder(3, [[1, 0], [2, 1], [1, 2]]));
    }

    public function testLongChain(): void
    {
        $n = 100_000;
        $chain = [];
        for ($i = 1; $i < $n; $i++) {
            $chain[] = [$i, $i - 1];
        }
        self::assertTrue(self::isValidOrder($n, $chain, A14::courseOrder($n, $chain)));
    }
}
