<?php

declare(strict_types=1);

namespace Exercises\A14;

/**
 * A14 — Course order.
 *
 * Return a valid order for courses 0..n-1 given [course, prereq] pairs, or [] if the
 * prerequisites contain a cycle.
 */
final class A14
{
    /**
     * Returns any valid topological order, or [] when no order exists.
     *
     * @param list<array{int, int}> $prereqs [course, prereq] pairs: prereq must come before course
     * @return list<int>
     */
    public static function courseOrder(int $n, array $prereqs): array
    {
        throw new \LogicException('implement courseOrder');
    }
}
